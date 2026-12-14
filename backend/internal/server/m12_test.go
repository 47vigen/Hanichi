package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/realtime"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func readEvent(t *testing.T, ctx context.Context, c *websocket.Conn) realtime.Event {
	t.Helper()
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, data, err := c.Read(rctx)
	if err != nil {
		t.Fatalf("read frame: %v", err)
	}
	var ev realtime.Event
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestChatAndNotificationsOverHTTPAndWebSocket(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("t", 32))),
		SessionTTL:  time.Hour, UploadDir: t.TempDir(),
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	srv.StartRealtime(ctx)
	if err := srv.Hub.WaitListening(ctx); err != nil {
		t.Fatal(err)
	}
	http1 := httptest.NewServer(srv.Handler)
	defer http1.Close()

	anon, alice, bob := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("alice@example.com")
	bob.register("bob@example.com")
	var aliceID, bobID string
	for email, dst := range map[string]*string{"alice@example.com": &aliceID, "bob@example.com": &bobID} {
		if err := pool.QueryRow(ctx, "SELECT id::text FROM users WHERE email = $1", email).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}

	check := func(c *client, method, path string, body any, status int, code string, out any) {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status || (code != "" && got["code"] != code) {
			t.Fatalf("%s %s: got %d %s, want %d %s", method, path, rec.Code, rec.Body, status, code)
		}
		if out != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Everything requires a session; the socket answers 401 without one.
	for _, r := range [][2]string{
		{"GET", "/api/chat/conversations"}, {"GET", "/api/chat/contacts"}, {"GET", "/api/notifications"},
		{"GET", "/api/notifications/unread-count"}, {"GET", "/api/ws"},
		{"GET", "/api/steps/0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11/comments"},
	} {
		if rec, _ := anon.do(r[0], r[1], "", nil); rec.Code != 401 {
			t.Errorf("%s %s signed out = %d", r[0], r[1], rec.Code)
		}
	}

	var team api.Team
	check(alice, "POST", "/api/teams", api.TeamCreate{Name: "گروه گفتگو"}, 201, "", &team)
	invite := api.TeamInvite{}
	check(alice, "POST", "/api/teams/"+team.Id.String()+"/invites", api.TeamInviteCreate{Role: api.Member}, 201, "", &invite)
	token := (*invite.Url)[strings.LastIndex(*invite.Url, "/")+1:]
	check(bob, "POST", "/api/invites/"+token+"/accept", nil, 200, "", nil)

	// Alice gets notified that Bob used her invite, live and in the inbox.
	var inbox api.NotificationPage
	check(alice, "GET", "/api/notifications", nil, 200, "", &inbox)
	if len(inbox.Items) != 1 || inbox.Items[0].Kind != api.NotificationKindInviteAccepted || inbox.UnreadCount != 1 {
		t.Fatalf("inbox = %+v", inbox)
	}

	dial := func(c *client) *websocket.Conn {
		t.Helper()
		ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(http1.URL, "http")+"/api/ws",
			&websocket.DialOptions{HTTPHeader: http.Header{"Cookie": {c.cookie.String()}}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ws.CloseNow() })
		return ws
	}
	aliceWS, bobWS := dial(alice), dial(bob)
	if hello := readEvent(t, ctx, aliceWS); hello.Type != realtime.TypeHello || hello.Unread == nil || hello.Unread.Notifications != 1 {
		t.Fatalf("alice hello = %+v", hello)
	}
	readEvent(t, ctx, bobWS) // hello

	var contacts []api.TeamMemberRef
	check(bob, "GET", "/api/chat/contacts", nil, 200, "", &contacts)
	if len(contacts) != 1 || contacts[0].UserId.String() != aliceID {
		t.Fatalf("contacts = %+v", contacts)
	}
	var conversations []api.Conversation
	check(alice, "GET", "/api/chat/conversations", nil, 200, "", &conversations)
	if len(conversations) != 1 || conversations[0].Kind != api.Group || conversations[0].Title != team.Name {
		t.Fatalf("conversations = %+v", conversations)
	}
	groupID := conversations[0].Id.String()

	cid := "tmp-42"
	var sent api.ChatMessage
	check(bob, "POST", "/api/chat/conversations/"+groupID+"/messages", api.ChatMessageInput{Text: " سلام به همه ", ClientId: &cid}, 201, "", &sent)
	if sent.Text != "سلام به همه" || !sent.Mine {
		t.Fatalf("sent = %+v", sent)
	}
	// Alice's socket: the message (mine=false) and fresh unread counts.
	ev := readEvent(t, ctx, aliceWS)
	if ev.Type != realtime.TypeMessage || ev.Message == nil || ev.Message.Id != sent.Id || ev.Message.Mine ||
		ev.ClientID == nil || *ev.ClientID != cid {
		t.Fatalf("alice message frame = %+v", ev)
	}
	if ev = readEvent(t, ctx, aliceWS); ev.Type != realtime.TypeUnread || ev.Unread == nil || ev.Unread.Chat != 1 {
		t.Fatalf("alice unread frame = %+v", ev)
	}
	// Bob's own socket gets the echo with his clientId, marked mine.
	if ev = readEvent(t, ctx, bobWS); ev.Type != realtime.TypeMessage || !ev.Message.Mine || ev.ClientID == nil || *ev.ClientID != cid {
		t.Fatalf("bob echo = %+v", ev)
	}

	var counts api.UnreadCounts
	check(alice, "GET", "/api/notifications/unread-count", nil, 200, "", &counts)
	if counts.Chat != 1 || counts.Notifications != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	check(alice, "POST", "/api/chat/conversations/"+groupID+"/read", nil, 204, "", nil)
	if ev = readEvent(t, ctx, aliceWS); ev.Type != realtime.TypeConversationRead || ev.ConversationID == nil || ev.ConversationID.String() != groupID {
		t.Fatalf("read frame = %+v", ev)
	}
	if ev = readEvent(t, ctx, aliceWS); ev.Type != realtime.TypeUnread || ev.Unread == nil || ev.Unread.Chat != 0 {
		t.Fatalf("unread after read = %+v", ev)
	}

	// Alice (owner) may delete Bob's message; everyone hears about it.
	check(alice, "DELETE", "/api/chat/messages/"+sent.Id.String(), nil, 204, "", nil)
	if ev = readEvent(t, ctx, bobWS); ev.Type != realtime.TypeMessageDeleted || ev.MessageID == nil || *ev.MessageID != sent.Id {
		t.Fatalf("bob delete frame = %+v", ev)
	}
	if ev = readEvent(t, ctx, aliceWS); ev.Type != realtime.TypeMessageDeleted {
		t.Fatalf("alice delete frame = %+v", ev)
	}
	if ev = readEvent(t, ctx, aliceWS); ev.Type != realtime.TypeUnread {
		t.Fatalf("alice unread frame after delete = %+v", ev)
	}
	var page api.ChatMessagePage
	check(bob, "GET", "/api/chat/conversations/"+groupID+"/messages", nil, 200, "", &page)
	if len(page.Items) != 0 {
		t.Fatalf("deleted message still listed: %+v", page)
	}

	// Direct chat needs a shared group; a stranger gets 403 no_shared_group.
	stranger := newClient(t, srv.Handler)
	stranger.register("stranger@example.com")
	check(stranger, "POST", "/api/chat/direct", map[string]string{"userId": aliceID}, 403, "no_shared_group", nil)
	check(alice, "POST", "/api/chat/direct", map[string]string{"userId": aliceID}, 400, "", nil)
	var direct api.Conversation
	check(alice, "POST", "/api/chat/direct", map[string]string{"userId": bobID}, 200, "", &direct)
	check(stranger, "GET", "/api/chat/conversations/"+direct.Id.String(), nil, 404, "", nil)
	check(stranger, "POST", "/api/chat/conversations/"+direct.Id.String()+"/messages", api.ChatMessageInput{Text: "x"}, 404, "", nil)

	// Mark notifications read pushes fresh counts to the socket.
	check(alice, "POST", "/api/notifications/read", api.NotificationsReadInput{}, 400, "", nil)
	all := true
	check(alice, "POST", "/api/notifications/read", api.NotificationsReadInput{All: &all}, 204, "", nil)
	if ev = readEvent(t, ctx, aliceWS); ev.Type != realtime.TypeUnread || ev.Unread == nil || ev.Unread.Notifications != 0 {
		t.Fatalf("unread after mark read = %+v", ev)
	}

	// A new notification is pushed live.
	check(stranger, "POST", "/api/groups/"+team.Id.String()+"/join-requests", map[string]string{}, 201, "", nil)
	ev = readEvent(t, ctx, aliceWS)
	if ev.Type != realtime.TypeNotification || ev.Notification == nil || ev.Notification.Kind != api.NotificationKindJoinRequest ||
		ev.Notification.Link == nil || *ev.Notification.Link != "/teams/"+team.Id.String() {
		t.Fatalf("notification frame = %+v", ev)
	}
}
