package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type env struct {
	pool   *pgxpool.Pool
	hub    *Hub
	server *httptest.Server
	tokens map[string]string
	users  map[string]uuid.UUID
}

func newEnv(t *testing.T) (*env, context.Context) {
	t.Helper()
	pool := dbtest.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	svc, err := auth.NewService(sqlc.New(pool), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{pool: pool, hub: NewHub(slog.New(slog.DiscardHandler)), tokens: map[string]string{}, users: map[string]uuid.UUID{}}
	e.hub.Unread = func(context.Context, uuid.UUID) (api.UnreadCounts, error) {
		return api.UnreadCounts{Notifications: 3, Chat: 2}, nil
	}
	for _, name := range []string{"alice", "bob"} {
		u, token, err := svc.Register(ctx, name+"@example.com", name, "password-123")
		if err != nil {
			t.Fatal(err)
		}
		e.tokens[name], e.users[name] = token, u.ID
	}
	r := chi.NewRouter()
	r.With(auth.Middleware(svc)).Get("/api/ws", e.hub.Handler())
	e.server = httptest.NewServer(r)
	t.Cleanup(e.server.Close)
	go e.hub.Listen(ctx, pool)
	if err := e.hub.WaitListening(ctx); err != nil {
		t.Fatal(err)
	}
	e.hub.LoadMessage = func(_ context.Context, id uuid.UUID) (api.ChatMessage, error) {
		return api.ChatMessage{Id: id, Text: "loaded", Sender: api.TeamMemberRef{UserId: e.users["bob"]}}, nil
	}
	return e, ctx
}

func (e *env) dial(t *testing.T, ctx context.Context, user string) *websocket.Conn {
	t.Helper()
	header := http.Header{}
	if token := e.tokens[user]; token != "" {
		header.Set("Cookie", auth.CookieName+"="+token)
	}
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(e.server.URL, "http")+"/api/ws", &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.CloseNow() })
	return c
}

func read(t *testing.T, ctx context.Context, c *websocket.Conn) Event {
	t.Helper()
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, data, err := c.Read(rctx)
	if err != nil {
		t.Fatalf("read frame: %v", err)
	}
	var ev Event
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestHandshakeRequiresSessionAndSameOrigin(t *testing.T) {
	e, ctx := newEnv(t)
	url := "ws" + strings.TrimPrefix(e.server.URL, "http") + "/api/ws"

	_, resp, err := websocket.Dial(ctx, url, nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous dial: resp=%v err=%v", resp, err)
	}

	header := http.Header{"Cookie": {auth.CookieName + "=" + e.tokens["alice"]}, "Origin": {"https://evil.example"}}
	_, resp, err = websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign origin: resp=%v err=%v", resp, err)
	}

	header.Set("Origin", e.server.URL) // same host as the request
	c, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		t.Fatalf("same origin refused: %v", err)
	}
	defer c.CloseNow()
	if hello := read(t, ctx, c); hello.Type != TypeHello || hello.Unread == nil || hello.Unread.Chat != 2 {
		t.Fatalf("hello = %+v", hello)
	}

	// A configured public origin is accepted even when the Host header differs.
	e.hub.OriginPatterns = []string{"app.example.test"}
	header.Set("Origin", "https://app.example.test")
	c2, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		t.Fatalf("public origin refused: %v", err)
	}
	_ = c2.CloseNow()
}

func TestTwoConnectionsOfOneUserBothReceiveEvents(t *testing.T) {
	e, ctx := newEnv(t)
	a1, a2, b := e.dial(t, ctx, "alice"), e.dial(t, ctx, "alice"), e.dial(t, ctx, "bob")
	for _, c := range []*websocket.Conn{a1, a2, b} {
		if hello := read(t, ctx, c); hello.Type != TypeHello {
			t.Fatalf("hello = %+v", hello)
		}
	}
	if n := e.hub.ConnectionCount(e.users["alice"]); n != 2 {
		t.Fatalf("alice connections = %d", n)
	}

	clientID := "tmp-1"
	msg := api.ChatMessage{Id: uuid.New(), Text: "سلام", Sender: api.TeamMemberRef{UserId: e.users["bob"], DisplayName: "bob"}}
	e.hub.Deliver(ctx, []uuid.UUID{e.users["alice"], e.users["bob"]}, Event{Type: TypeMessage, Message: &msg, ClientID: &clientID})

	for _, c := range []*websocket.Conn{a1, a2} {
		ev := read(t, ctx, c)
		if ev.Type != TypeMessage || ev.Message == nil || ev.Message.Mine || ev.Message.Text != "سلام" || ev.ClientID == nil || *ev.ClientID != clientID {
			t.Fatalf("alice frame = %+v", ev)
		}
		if next := read(t, ctx, c); next.Type != TypeUnread || next.Unread == nil || next.Unread.Notifications != 3 {
			t.Fatalf("alice unread frame = %+v", next)
		}
	}
	if ev := read(t, ctx, b); ev.Type != TypeMessage || !ev.Message.Mine {
		t.Fatalf("sender frame = %+v", ev) // the sender's own echo is marked mine, and gets no unread frame
	}

	// Closing one socket leaves the other working.
	_ = a1.Close(websocket.StatusNormalClosure, "")
	deadline := time.Now().Add(3 * time.Second)
	for e.hub.ConnectionCount(e.users["alice"]) != 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := e.hub.ConnectionCount(e.users["alice"]); n != 1 {
		t.Fatalf("alice connections after close = %d", n)
	}
}

func TestPingPong(t *testing.T) {
	e, ctx := newEnv(t)
	c := e.dial(t, ctx, "alice")
	read(t, ctx, c) // hello
	if err := c.Write(ctx, websocket.MessageText, []byte(`{"type":"ping"}`)); err != nil {
		t.Fatal(err)
	}
	if ev := read(t, ctx, c); ev.Type != TypePong {
		t.Fatalf("frame = %+v", ev)
	}
}

func TestSlowClientIsDropped(t *testing.T) {
	c := newClient(uuid.New())
	for i := 0; i < sendBuffer+5; i++ {
		c.enqueue([]byte("x"))
	}
	select {
	case <-c.closed:
	default:
		t.Fatal("a client with a full buffer must be closed")
	}
}

func TestPublishReachesHubThroughPostgres(t *testing.T) {
	e, ctx := newEnv(t)
	c := e.dial(t, ctx, "alice")
	read(t, ctx, c) // hello

	// Any process holding a database connection can publish; here a transaction does, and the
	// event must only appear once it commits.
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	n := api.Notification{Id: uuid.New(), Kind: api.NotificationKindAnnouncement, Title: "اعلان", CreatedAt: time.Now()}
	if err := Publish(ctx, tx, []uuid.UUID{e.users["alice"]}, Event{Type: TypeNotification, Notification: &n}); err != nil {
		t.Fatal(err)
	}
	quiet, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	if _, _, err := c.Read(quiet); err == nil {
		t.Fatal("event delivered before commit")
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// The socket may have been closed by the read timeout above; reconnect to check delivery.
	c = e.dial(t, ctx, "alice")
	read(t, ctx, c) // hello
	if err := Publish(ctx, e.pool, []uuid.UUID{e.users["alice"]}, Event{Type: TypeNotification, Notification: &n}); err != nil {
		t.Fatal(err)
	}
	ev := read(t, ctx, c)
	if ev.Type != TypeNotification || ev.Notification == nil || ev.Notification.Id != n.Id {
		t.Fatalf("frame = %+v", ev)
	}
	if next := read(t, ctx, c); next.Type != TypeUnread {
		t.Fatalf("follow-up frame = %+v", next)
	}
}

func TestOversizedMessageIsLoadedByReceiver(t *testing.T) {
	e, ctx := newEnv(t)
	c := e.dial(t, ctx, "alice")
	read(t, ctx, c) // hello

	msg := api.ChatMessage{Id: uuid.New(), Text: strings.Repeat("😀", 2000), Sender: api.TeamMemberRef{UserId: e.users["bob"]}}
	if err := Publish(ctx, e.pool, []uuid.UUID{e.users["alice"]}, Event{Type: TypeMessage, Message: &msg}); err != nil {
		t.Fatal(err)
	}
	ev := read(t, ctx, c)
	if ev.Type != TypeMessage || ev.Message == nil || ev.Message.Id != msg.Id || ev.Message.Text != "loaded" {
		t.Fatalf("frame = %+v", ev)
	}
}

func TestPublishChunksLargeAudiences(t *testing.T) {
	e, ctx := newEnv(t)
	c := e.dial(t, ctx, "bob")
	read(t, ctx, c) // hello
	ids := make([]uuid.UUID, 300)
	for i := range ids {
		ids[i] = uuid.New()
	}
	ids[299] = e.users["bob"]
	if err := Publish(ctx, e.pool, ids, Event{Type: TypeConversationRead}); err != nil {
		t.Fatal(err)
	}
	if ev := read(t, ctx, c); ev.Type != TypeConversationRead {
		t.Fatalf("frame = %+v", ev)
	}
}
