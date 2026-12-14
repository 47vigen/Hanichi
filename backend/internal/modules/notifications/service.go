package notifications

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/chat"
	"github.com/mahtifarahani/hanichi/backend/internal/realtime"
	"github.com/mahtifarahani/hanichi/backend/internal/userref"
)

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type notificationError struct {
	status        int
	code, message string
}

func (e *notificationError) Error() string { return e.message }

var (
	errCursor = &notificationError{400, "invalid_cursor", "نشانگر صفحه معتبر نیست."}
	errLimit  = &notificationError{400, "invalid_limit", "تعداد اعلان‌ها در هر صفحه باید بین ۱ تا ۵۰ باشد."}
	errRead   = &notificationError{400, "invalid_request", "فهرست شناسه‌ها یا all لازم است."}
)

// Counts returns the header badges: unread notifications and unread chat messages.
func Counts(ctx context.Context, db DB, userID uuid.UUID) (api.UnreadCounts, error) {
	var out api.UnreadCounts
	if err := db.QueryRow(ctx, "SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL", userID).
		Scan(&out.Notifications); err != nil {
		return out, err
	}
	var err error
	out.Chat, err = chat.UnreadCount(ctx, db, userID)
	return out, err
}

func (s *Service) Counts(ctx context.Context, userID uuid.UUID) (api.UnreadCounts, error) {
	return Counts(ctx, s.pool, userID)
}

func encodeCursor(t time.Time, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(t.UTC().Format(time.RFC3339Nano) + "|" + id.String()))
}

func decodeCursor(s string) (time.Time, uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(s)
	if err != nil || len(raw) > 100 {
		return time.Time{}, uuid.Nil, errCursor
	}
	ts, idText, ok := strings.Cut(string(raw), "|")
	if !ok {
		return time.Time{}, uuid.Nil, errCursor
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, uuid.Nil, errCursor
	}
	id, err := uuid.Parse(idText)
	if err != nil {
		return time.Time{}, uuid.Nil, errCursor
	}
	return t, id, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, in api.ListNotificationsParams) (api.NotificationPage, error) {
	limit := 20
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > 50 {
			return api.NotificationPage{}, errLimit
		}
		limit = *in.Limit
	}
	var (
		cursorAt *time.Time
		cursorID *uuid.UUID
	)
	if in.Cursor != nil && *in.Cursor != "" {
		t, id, err := decodeCursor(*in.Cursor)
		if err != nil {
			return api.NotificationPage{}, err
		}
		cursorAt, cursorID = &t, &id
	}
	unreadOnly := in.UnreadOnly != nil && *in.UnreadOnly

	page := api.NotificationPage{Items: []api.Notification{}}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT n.id, n.kind, n.title, n.body, n.link, n.read_at IS NOT NULL, n.created_at, `+userref.Columns+`
			FROM notifications n LEFT JOIN users u ON u.id = n.actor_id
			WHERE n.user_id = $1 AND (NOT $2 OR n.read_at IS NULL)
			  AND ($3::timestamptz IS NULL OR (n.created_at, n.id) < ($3, $4::uuid))
			ORDER BY n.created_at DESC, n.id DESC LIMIT $5`,
			userID, unreadOnly, cursorAt, cursorID, limit+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var (
				n    api.Notification
				kind string
				ref  userref.NullableRow
			)
			if err := rows.Scan(append([]any{&n.Id, &kind, &n.Title, &n.Body, &n.Link, &n.Read, &n.CreatedAt}, ref.Dest()...)...); err != nil {
				return err
			}
			n.Kind, n.Actor = api.NotificationKind(kind), ref.Ref()
			page.Items = append(page.Items, n)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		if len(page.Items) > limit {
			page.Items = page.Items[:limit]
			last := page.Items[limit-1]
			next := encodeCursor(last.CreatedAt, last.Id)
			page.NextCursor = &next
		}
		return tx.QueryRow(ctx, "SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL", userID).Scan(&page.UnreadCount)
	})
	return page, err
}

func (s *Service) MarkRead(ctx context.Context, userID uuid.UUID, in api.NotificationsReadInput) error {
	all := in.All != nil && *in.All
	var ids []uuid.UUID
	if in.Ids != nil {
		ids = *in.Ids
	}
	if !all && len(ids) == 0 {
		return errRead
	}
	if len(ids) > 200 {
		return errRead
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE notifications SET read_at = clock_timestamp()
			WHERE user_id = $1 AND read_at IS NULL AND ($2 OR id = ANY($3))`, userID, all, ids); err != nil {
			return err
		}
		return realtime.Publish(ctx, tx, []uuid.UUID{userID}, realtime.Event{Type: realtime.TypeUnread})
	})
}

func asError(err error) (*notificationError, bool) {
	var e *notificationError
	return e, errors.As(err, &e)
}

// StatusOf returns the HTTP status and error code of a notifications error, or 0 for any other error.
func StatusOf(err error) (int, string) {
	if e, ok := asError(err); ok {
		return e.status, e.code
	}
	return 0, ""
}
