package realtime

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Listen subscribes to the hanichi_rt channel and feeds every event to the hub until ctx ends.
// It keeps one dedicated connection and reconnects with backoff when it drops.
func (h *Hub) Listen(ctx context.Context, pool *pgxpool.Pool) {
	backoff := time.Second
	first := true
	for ctx.Err() == nil {
		started, err := h.listenOnce(ctx, pool, &first)
		if ctx.Err() != nil {
			return
		}
		if started {
			backoff = time.Second
		}
		h.log.Warn("realtime: listener stopped, reconnecting", "err", err, "in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (h *Hub) listenOnce(ctx context.Context, pool *pgxpool.Pool, first *bool) (bool, error) {
	pc, err := pool.Acquire(ctx)
	if err != nil {
		return false, err
	}
	// The connection leaves the pool for good: a LISTEN must not be handed to other queries.
	conn := pc.Hijack()
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = conn.Close(closeCtx)
	}()
	if _, err := conn.Exec(ctx, "LISTEN "+Channel); err != nil {
		return false, err
	}
	h.listenOne.Do(func() { close(h.listening) })
	if !*first {
		h.RefreshAll(ctx)
	}
	*first = false
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return true, err
		}
		h.handleNotification(ctx, n.Payload)
	}
}
