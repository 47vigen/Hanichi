package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// sendBuffer is how many frames a socket may lag behind before it is dropped.
const sendBuffer = 64

// Hub routes events to the WebSocket connections of this process.
type Hub struct {
	// Unread returns the badge counts for a user. Required for hello and unread frames.
	Unread func(ctx context.Context, userID uuid.UUID) (api.UnreadCounts, error)
	// LoadMessage loads a chat message that was too large for a NOTIFY payload.
	LoadMessage func(ctx context.Context, id uuid.UUID) (api.ChatMessage, error)
	// OriginPatterns are extra allowed WebSocket Origin hosts (the request host is always allowed).
	OriginPatterns []string

	log       *slog.Logger
	listening chan struct{}
	listenOne sync.Once
	mu        sync.RWMutex
	conns     map[uuid.UUID]map[*client]struct{}
}

func NewHub(log *slog.Logger) *Hub {
	if log == nil {
		log = slog.Default()
	}
	return &Hub{log: log, listening: make(chan struct{}), conns: make(map[uuid.UUID]map[*client]struct{})}
}

// client is one open socket. Frames go through a bounded channel; a client that cannot keep up is closed.
type client struct {
	userID uuid.UUID
	send   chan []byte
	once   sync.Once
	closed chan struct{}
}

func newClient(userID uuid.UUID) *client {
	return &client{userID: userID, send: make(chan []byte, sendBuffer), closed: make(chan struct{})}
}

func (c *client) close() { c.once.Do(func() { close(c.closed) }) }

// enqueue never blocks: a full buffer closes the socket so one slow reader cannot stall the hub.
func (c *client) enqueue(frame []byte) {
	select {
	case <-c.closed:
	case c.send <- frame:
	default:
		c.close()
	}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set := h.conns[c.userID]
	if set == nil {
		set = make(map[*client]struct{})
		h.conns[c.userID] = set
	}
	set[c] = struct{}{}
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set := h.conns[c.userID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.conns, c.userID)
		}
	}
}

// WaitListening blocks until the LISTEN subscription is active (first connection only) or ctx ends.
func (h *Hub) WaitListening(ctx context.Context) error {
	select {
	case <-h.listening:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ConnectionCount reports the open sockets of a user on this process.
func (h *Hub) ConnectionCount(userID uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[userID])
}

func (h *Hub) clientsOf(userID uuid.UUID) []*client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	set := h.conns[userID]
	out := make([]*client, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	return out
}

// Deliver writes ev to every local socket of the given users. Chat messages are rendered per
// recipient (the `mine` flag). Message, notification and read events are followed by an `unread`
// frame carrying fresh counts.
func (h *Hub) Deliver(ctx context.Context, userIDs []uuid.UUID, ev Event) {
	for _, userID := range userIDs {
		clients := h.clientsOf(userID)
		if len(clients) == 0 {
			continue
		}
		personal := ev
		if ev.Message != nil {
			msg := *ev.Message
			msg.Mine = msg.Sender.UserId == userID
			personal.Message = &msg
		}
		wantsUnread := false
		switch ev.Type {
		case TypeUnread:
			wantsUnread = ev.Unread == nil
		case TypeMessage:
			wantsUnread = ev.Message != nil && ev.Message.Sender.UserId != userID
		case TypeNotification, TypeConversationRead, TypeMessageDeleted:
			wantsUnread = true
		}
		if !(ev.Type == TypeUnread && ev.Unread == nil) {
			frame, err := json.Marshal(personal)
			if err != nil {
				h.log.Error("realtime: marshal event", "err", err)
				continue
			}
			for _, c := range clients {
				c.enqueue(frame)
			}
		}
		if wantsUnread {
			go h.sendUnread(ctx, userID)
		}
	}
}

func (h *Hub) sendUnread(ctx context.Context, userID uuid.UUID) {
	if h.Unread == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	counts, err := h.Unread(ctx, userID)
	if err != nil {
		h.log.Warn("realtime: unread counts", "err", err)
		return
	}
	frame, err := json.Marshal(Event{Type: TypeUnread, Unread: &counts})
	if err != nil {
		return
	}
	for _, c := range h.clientsOf(userID) {
		c.enqueue(frame)
	}
}

// RefreshAll sends fresh unread counts to every connected user; used after the listener reconnects,
// because events published while it was down are lost.
func (h *Hub) RefreshAll(ctx context.Context) {
	h.mu.RLock()
	ids := make([]uuid.UUID, 0, len(h.conns))
	for id := range h.conns {
		ids = append(ids, id)
	}
	h.mu.RUnlock()
	for _, id := range ids {
		go h.sendUnread(ctx, id)
	}
}

// handleNotification decodes one NOTIFY payload and delivers it.
func (h *Hub) handleNotification(ctx context.Context, payload string) {
	var env envelope
	if err := json.Unmarshal([]byte(payload), &env); err != nil {
		h.log.Warn("realtime: bad payload", "err", err)
		return
	}
	if env.LoadMessage != nil {
		if h.LoadMessage == nil {
			return
		}
		loaded, err := h.LoadMessage(ctx, *env.LoadMessage)
		if err != nil {
			h.log.Warn("realtime: load message", "err", err)
			return
		}
		env.Event.Message = &loaded
	}
	h.Deliver(ctx, env.UserIDs, env.Event)
}
