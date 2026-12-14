package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

const (
	pingEvery    = 30 * time.Second
	writeTimeout = 10 * time.Second
	readLimit    = 4 << 10
)

// Handler serves GET /api/ws. It must run behind auth.Middleware; without a session it answers 401.
// Browsers must send an Origin equal to the request host or matching Hub.OriginPatterns.
func (h *Hub) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.CurrentUser(r.Context())
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(api.Error{Code: "unauthorized", Message: "ابتدا وارد شوید."})
			return
		}
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: h.OriginPatterns})
		if err != nil {
			// Accept has already answered (403 for a foreign Origin).
			return
		}
		ws.SetReadLimit(readLimit)
		c := newClient(user.ID)
		h.add(c)
		defer h.remove(c)
		defer c.close()

		ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
		defer cancel()
		go func() {
			select {
			case <-c.closed:
				cancel()
			case <-ctx.Done():
			}
		}()

		hello := Event{Type: TypeHello}
		if h.Unread != nil {
			if counts, err := h.Unread(ctx, user.ID); err == nil {
				hello.Unread = &counts
			}
		}
		if frame, err := json.Marshal(hello); err == nil {
			c.enqueue(frame)
		}

		done := make(chan struct{})
		go func() {
			defer close(done)
			h.writeLoop(ctx, ws, c)
			cancel()
		}()
		h.readLoop(ctx, ws, c)
		cancel()
		<-done
		_ = ws.CloseNow()
	}
}

func (h *Hub) writeLoop(ctx context.Context, ws *websocket.Conn, c *client) {
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case frame := <-c.send:
			wctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := ws.Write(wctx, websocket.MessageText, frame)
			cancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			pctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := ws.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

// readLoop answers {"type":"ping"} with {"type":"pong"} and ignores every other client frame.
func (h *Hub) readLoop(ctx context.Context, ws *websocket.Conn, c *client) {
	pong, _ := json.Marshal(Event{Type: TypePong})
	for {
		_, data, err := ws.Read(ctx)
		if err != nil {
			return
		}
		var in struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(data, &in) == nil && in.Type == "ping" {
			c.enqueue(pong)
		}
	}
}
