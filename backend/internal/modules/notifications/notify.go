// Package notifications stores in-app notifications and pushes them over the realtime hub.
package notifications

import (
	"context"
	"math/rand/v2"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/realtime"
	"github.com/mahtifarahani/hanichi/backend/internal/userref"
)

// keepPerUser is how many notifications a user keeps; older ones are pruned.
const keepPerUser = 500

// DB is satisfied by pgx.Tx and *pgxpool.Pool, so other modules can notify inside their transaction.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func clip(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// Notify records a notification for userID and, once the surrounding transaction commits,
// pushes it (and fresh unread counts) to the user's open sockets. body and link may be empty.
// actorID is the user who caused it (uuid.Nil for none). A user never notifies themselves.
func Notify(ctx context.Context, db DB, userID uuid.UUID, kind api.NotificationKind, title, body, link string, actorID uuid.UUID) error {
	if userID == actorID {
		return nil
	}
	_, err := insert(ctx, db, userID, kind, title, body, link, actorID)
	return err
}

// NotifyOnce skips the notification when the user already has an unread one of the same kind and
// link created within window; it keeps bursts of similar events (plan edits) down to one entry.
func NotifyOnce(ctx context.Context, db DB, window time.Duration, userID uuid.UUID, kind api.NotificationKind, title, body, link string, actorID uuid.UUID) error {
	if userID == actorID {
		return nil
	}
	var exists bool
	err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications
		WHERE user_id = $1 AND kind = $2 AND link = $3 AND read_at IS NULL AND created_at > clock_timestamp() - $4::interval)`,
		userID, string(kind), link, window.String()).Scan(&exists)
	if err != nil || exists {
		return err
	}
	return Notify(ctx, db, userID, kind, title, body, link, actorID)
}

// NotifyTeamManagers notifies the owners and managers of a team, except except.
func NotifyTeamManagers(ctx context.Context, db DB, teamID, except uuid.UUID, kind api.NotificationKind, title, body, link string, actorID uuid.UUID, ownersOnly bool) error {
	roles := []string{"owner"}
	if !ownersOnly {
		roles = append(roles, "manager")
	}
	rows, err := db.Query(ctx, "SELECT user_id FROM team_members WHERE team_id = $1 AND role = ANY($2) AND user_id <> $3 ORDER BY user_id",
		teamID, roles, except)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := Notify(ctx, db, id, kind, title, body, link, actorID); err != nil {
			return err
		}
	}
	return nil
}

func insert(ctx context.Context, db DB, userID uuid.UUID, kind api.NotificationKind, title, body, link string, actorID uuid.UUID) (api.Notification, error) {
	title = clip(title, 200)
	if title == "" {
		title = "اعلان"
	}
	actor := pgtype.UUID{}
	if actorID != uuid.Nil {
		actor = pgtype.UUID{Bytes: actorID, Valid: true}
	}
	var (
		n      = api.Notification{Kind: kind, Title: title}
		bodyV  *string
		linkV  *string
		ref    userref.NullableRow
		dest   = []any{&n.Id, &n.CreatedAt, &bodyV, &linkV}
		params = []any{userID, string(kind), title, clip(body, 500), clip(link, 300), actor}
	)
	dest = append(dest, ref.Dest()...)
	err := db.QueryRow(ctx, `
		WITH n AS (
		  INSERT INTO notifications (user_id, kind, title, body, link, actor_id)
		  VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6) RETURNING *)
		SELECT n.id, n.created_at, n.body, n.link, `+userref.Columns+`
		FROM n LEFT JOIN users u ON u.id = n.actor_id`, params...).Scan(dest...)
	if err != nil {
		return api.Notification{}, err
	}
	n.Body, n.Link, n.Actor = bodyV, linkV, ref.Ref()
	if rand.IntN(10) == 0 {
		if _, err := db.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1 AND id IN (
			SELECT id FROM notifications WHERE user_id = $1 ORDER BY created_at DESC, id DESC OFFSET $2)`,
			userID, keepPerUser); err != nil {
			return api.Notification{}, err
		}
	}
	err = realtime.Publish(ctx, db, []uuid.UUID{userID}, realtime.Event{Type: realtime.TypeNotification, Notification: &n})
	return n, err
}
