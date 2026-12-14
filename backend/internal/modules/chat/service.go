// Package chat implements text chat: one conversation per group plus direct conversations
// between users who share a group. Live delivery goes through the realtime package.
package chat

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/realtime"
	"github.com/mahtifarahani/hanichi/backend/internal/userref"
)

const (
	maxText         = 2000
	messagesPerMin  = 30
	defaultPageSize = 30
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type chatError struct {
	status        int
	code, message string
}

func (e *chatError) Error() string { return e.message }

var (
	errNoConversation = &chatError{404, "conversation_not_found", "گفتگو پیدا نشد."}
	errNoMessage      = &chatError{404, "message_not_found", "پیام پیدا نشد."}
	errNoUser         = &chatError{404, "user_not_found", "کاربر پیدا نشد."}
	errForbidden      = &chatError{403, "forbidden", "برای این کار دسترسی کافی ندارید."}
	errNoSharedGroup  = &chatError{403, "no_shared_group", "برای گفتگوی مستقیم باید دست‌کم در یک گروه مشترک باشید."}
	errSelf           = &chatError{400, "invalid_user", "نمی‌توانید با خودتان گفتگو کنید."}
	errText           = &chatError{400, "invalid_message", "پیام باید بین ۱ تا ۲۰۰۰ نویسه باشد."}
	errClientID       = &chatError{400, "invalid_client_id", "شناسه‌ی کلاینت باید حداکثر ۶۴ نویسه باشد."}
	errRate           = &chatError{429, "quota_exceeded", "در هر دقیقه حداکثر ۳۰ پیام می‌توانید بفرستید."}
)

// Querier is satisfied by pgx.Tx and *pgxpool.Pool.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// UnreadCount counts messages from other people the user has not read, over every conversation they can see.
func UnreadCount(ctx context.Context, db Querier, userID uuid.UUID) (int, error) {
	var n int
	err := db.QueryRow(ctx, `
		SELECT count(*)
		FROM conversations c
		LEFT JOIN team_members tm ON tm.team_id = c.team_id AND tm.user_id = $1
		LEFT JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = $1
		LEFT JOIN chat_reads r ON r.conversation_id = c.id AND r.user_id = $1
		JOIN chat_messages m ON m.conversation_id = c.id
		WHERE (tm.user_id IS NOT NULL OR cm.user_id IS NOT NULL)
		  AND m.deleted_at IS NULL AND m.sender_id <> $1
		  AND (r.last_read_at IS NULL OR m.created_at > r.last_read_at)`, userID).Scan(&n)
	return n, err
}

type conversation struct {
	id      uuid.UUID
	kind    string
	teamID  *uuid.UUID
	role    string // my role in the group; empty for direct chats
	members []uuid.UUID
}

func (c conversation) isManager() bool { return c.role == "owner" || c.role == "manager" }

// access loads a conversation the user may see, or errNoConversation. Group access follows
// current team membership, so leaving a group ends access immediately.
func access(ctx context.Context, db interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, userID, convID uuid.UUID) (conversation, error) {
	c := conversation{id: convID}
	var isDirectMember bool
	err := db.QueryRow(ctx, `
		SELECT c.kind, c.team_id, COALESCE(tm.role, ''),
		       EXISTS (SELECT 1 FROM conversation_members cm WHERE cm.conversation_id = c.id AND cm.user_id = $2)
		FROM conversations c
		LEFT JOIN team_members tm ON tm.team_id = c.team_id AND tm.user_id = $2
		WHERE c.id = $1`, convID, userID).Scan(&c.kind, &c.teamID, &c.role, &isDirectMember)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, errNoConversation
	}
	if err != nil {
		return c, err
	}
	if (c.kind == "group" && c.role == "") || (c.kind == "direct" && !isDirectMember) {
		return c, errNoConversation
	}
	return c, nil
}

type rowQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func participants(ctx context.Context, db rowQuerier, c conversation) ([]uuid.UUID, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if c.kind == "group" {
		rows, err = db.Query(ctx, "SELECT user_id FROM team_members WHERE team_id = $1", c.teamID)
	} else {
		rows, err = db.Query(ctx, "SELECT user_id FROM conversation_members WHERE conversation_id = $1", c.id)
	}
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func sharesGroup(ctx context.Context, db Querier, a, b uuid.UUID) (bool, error) {
	var ok bool
	err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM team_members x JOIN team_members y ON y.team_id = x.team_id
		WHERE x.user_id = $1 AND y.user_id = $2)`, a, b).Scan(&ok)
	return ok, err
}

// ---------------------------------------------------------------- conversations

const conversationSelect = `
	SELECT c.id, c.kind, c.team_id, t.name,
	       COALESCE(lm.created_at, tm.joined_at, c.created_at),
	       (SELECT count(*) FROM chat_messages m2
	         WHERE m2.conversation_id = c.id AND m2.deleted_at IS NULL AND m2.sender_id <> $1
	           AND (r.last_read_at IS NULL OR m2.created_at > r.last_read_at)),
	       lm.id, lm.text, lm.created_at,
	       ` + "su.id, su.name, su.avatar_key, CASE WHEN su.profile_shared THEN su.handle::text END" + `,
	       ` + "pu.id, pu.name, pu.avatar_key, CASE WHEN pu.profile_shared THEN pu.handle::text END" + `
	FROM conversations c
	LEFT JOIN teams t ON t.id = c.team_id
	LEFT JOIN team_members tm ON tm.team_id = c.team_id AND tm.user_id = $1
	LEFT JOIN conversation_members me ON me.conversation_id = c.id AND me.user_id = $1
	LEFT JOIN conversation_members pm ON pm.conversation_id = c.id AND pm.user_id <> $1
	LEFT JOIN users pu ON pu.id = pm.user_id
	LEFT JOIN chat_reads r ON r.conversation_id = c.id AND r.user_id = $1
	LEFT JOIN LATERAL (
	    SELECT m.id, m.sender_id, m.text, m.created_at FROM chat_messages m
	    WHERE m.conversation_id = c.id AND m.deleted_at IS NULL
	    ORDER BY m.created_at DESC, m.id DESC LIMIT 1) lm ON true
	LEFT JOIN users su ON su.id = lm.sender_id
	WHERE ((c.kind = 'group' AND tm.user_id IS NOT NULL) OR (c.kind = 'direct' AND me.user_id IS NOT NULL))
	  AND (($2::uuid IS NULL AND (c.kind = 'group' OR lm.id IS NOT NULL)) OR c.id = $2)
	ORDER BY 5 DESC, c.id`

func loadConversations(ctx context.Context, db interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, userID uuid.UUID, only *uuid.UUID) ([]api.Conversation, error) {
	rows, err := db.Query(ctx, conversationSelect, userID, only)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.Conversation{}
	for rows.Next() {
		var (
			c       api.Conversation
			kind    string
			teamTtl *string
			lmID    *uuid.UUID
			lmText  *string
			lmAt    *time.Time
			sender  userref.NullableRow
			peer    userref.NullableRow
		)
		dest := []any{&c.Id, &kind, &c.TeamId, &teamTtl, &c.UpdatedAt, &c.UnreadCount, &lmID, &lmText, &lmAt}
		dest = append(dest, sender.Dest()...)
		dest = append(dest, peer.Dest()...)
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		c.Kind = api.ConversationKind(kind)
		if kind == "group" && teamTtl != nil {
			c.Title = *teamTtl
		}
		if kind == "direct" {
			c.Peer = peer.Ref()
			if c.Peer != nil {
				c.Title = c.Peer.DisplayName
			}
		}
		if lmID != nil && lmText != nil && lmAt != nil && sender.Ref() != nil {
			c.LastMessage = &api.ChatMessage{Id: *lmID, ConversationId: c.Id, Sender: *sender.Ref(), Text: *lmText,
				Mine: sender.ID != nil && *sender.ID == userID, CreatedAt: *lmAt}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Service) ListConversations(ctx context.Context, userID uuid.UUID) ([]api.Conversation, error) {
	// A group conversation exists for every group I belong to, even before the first message.
	if _, err := s.pool.Exec(ctx, `INSERT INTO conversations (kind, team_id)
		SELECT 'group', team_id FROM team_members WHERE user_id = $1 ON CONFLICT (team_id) DO NOTHING`, userID); err != nil {
		return nil, err
	}
	return loadConversations(ctx, s.pool, userID, nil)
}

func (s *Service) GetConversation(ctx context.Context, userID, convID uuid.UUID) (api.Conversation, error) {
	c, err := access(ctx, s.pool, userID, convID)
	if err != nil {
		return api.Conversation{}, err
	}
	list, err := loadConversations(ctx, s.pool, userID, &c.id)
	if err != nil || len(list) == 0 {
		return api.Conversation{}, errors.Join(err, errNoConversation)
	}
	return list[0], nil
}

func (s *Service) Contacts(ctx context.Context, userID uuid.UUID) ([]api.TeamMemberRef, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT `+userref.Columns+`
		FROM team_members me
		JOIN team_members o ON o.team_id = me.team_id AND o.user_id <> me.user_id
		JOIN users u ON u.id = o.user_id
		WHERE me.user_id = $1
		ORDER BY u.name, u.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []api.TeamMemberRef{}
	for rows.Next() {
		var r userref.Row
		if err := rows.Scan(r.Dest()...); err != nil {
			return nil, err
		}
		out = append(out, r.Ref())
	}
	return out, rows.Err()
}

func directKey(a, b uuid.UUID) string {
	if strings.Compare(a.String(), b.String()) > 0 {
		a, b = b, a
	}
	return a.String() + ":" + b.String()
}

func (s *Service) OpenDirect(ctx context.Context, userID, otherID uuid.UUID) (api.Conversation, error) {
	if userID == otherID {
		return api.Conversation{}, errSelf
	}
	var convID uuid.UUID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)", otherID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return errNoUser
		}
		shared, err := sharesGroup(ctx, tx, userID, otherID)
		if err != nil {
			return err
		}
		if !shared {
			return errNoSharedGroup
		}
		if err := tx.QueryRow(ctx, `INSERT INTO conversations (kind, direct_key) VALUES ('direct', $1)
			ON CONFLICT (direct_key) DO UPDATE SET direct_key = EXCLUDED.direct_key RETURNING id`,
			directKey(userID, otherID)).Scan(&convID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO conversation_members (conversation_id, user_id)
			VALUES ($1, $2), ($1, $3) ON CONFLICT DO NOTHING`, convID, userID, otherID)
		return err
	})
	if err != nil {
		return api.Conversation{}, err
	}
	list, err := loadConversations(ctx, s.pool, userID, &convID)
	if err != nil || len(list) == 0 {
		return api.Conversation{}, errors.Join(err, errNoConversation)
	}
	return list[0], nil
}

// ---------------------------------------------------------------- messages

func (s *Service) Messages(ctx context.Context, userID, convID uuid.UUID, before *uuid.UUID, limit *int) (api.ChatMessagePage, error) {
	if _, err := access(ctx, s.pool, userID, convID); err != nil {
		return api.ChatMessagePage{}, err
	}
	size := defaultPageSize
	if limit != nil {
		size = max(1, min(*limit, 100))
	}
	rows, err := s.pool.Query(ctx, `
		SELECT m.id, m.text, m.created_at, `+userref.Columns+`
		FROM chat_messages m JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = $1 AND m.deleted_at IS NULL
		  AND ($2::uuid IS NULL OR (m.created_at, m.id) < (SELECT b.created_at, b.id FROM chat_messages b WHERE b.id = $2 AND b.conversation_id = $1))
		ORDER BY m.created_at DESC, m.id DESC LIMIT $3`, convID, before, size+1)
	if err != nil {
		return api.ChatMessagePage{}, err
	}
	defer rows.Close()
	page := api.ChatMessagePage{Items: []api.ChatMessage{}}
	for rows.Next() {
		m := api.ChatMessage{ConversationId: convID}
		var sender userref.Row
		if err := rows.Scan(append([]any{&m.Id, &m.Text, &m.CreatedAt}, sender.Dest()...)...); err != nil {
			return page, err
		}
		m.Sender, m.Mine = sender.Ref(), sender.ID == userID
		page.Items = append(page.Items, m)
	}
	if err := rows.Err(); err != nil {
		return page, err
	}
	if len(page.Items) > size {
		page.Items = page.Items[:size]
		next := page.Items[size-1].Id
		page.NextBefore = &next
	}
	return page, nil
}

func cleanText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxText || strings.ContainsRune(text, 0) {
		return "", errText
	}
	return text, nil
}

func (s *Service) Send(ctx context.Context, userID, convID uuid.UUID, in api.ChatMessageInput) (api.ChatMessage, error) {
	text, err := cleanText(in.Text)
	if err != nil {
		return api.ChatMessage{}, err
	}
	if in.ClientId != nil && utf8.RuneCountInString(*in.ClientId) > 64 {
		return api.ChatMessage{}, errClientID
	}
	var out api.ChatMessage
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		c, err := access(ctx, tx, userID, convID)
		if err != nil {
			return err
		}
		if c.kind == "direct" {
			var other uuid.UUID
			if err := tx.QueryRow(ctx, "SELECT user_id FROM conversation_members WHERE conversation_id = $1 AND user_id <> $2", convID, userID).Scan(&other); err != nil {
				return err
			}
			shared, err := sharesGroup(ctx, tx, userID, other)
			if err != nil {
				return err
			}
			if !shared {
				return errNoSharedGroup
			}
		}
		// Serialize the per-user rate limit across requests.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('chat_rate:' || $1::text, 0))", userID); err != nil {
			return err
		}
		var recent int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM chat_messages WHERE sender_id = $1 AND created_at > clock_timestamp() - interval '1 minute'`,
			userID).Scan(&recent); err != nil {
			return err
		}
		if recent >= messagesPerMin {
			return errRate
		}
		var sender userref.Row
		err = tx.QueryRow(ctx, `
			WITH m AS (INSERT INTO chat_messages (conversation_id, sender_id, text, client_id) VALUES ($1, $2, $3, $4) RETURNING *),
			     c AS (UPDATE conversations SET updated_at = clock_timestamp() WHERE id = $1)
			SELECT m.id, m.created_at, `+userref.Columns+` FROM m JOIN users u ON u.id = m.sender_id`,
			convID, userID, text, in.ClientId).Scan(append([]any{&out.Id, &out.CreatedAt}, sender.Dest()...)...)
		if err != nil {
			return err
		}
		out.ConversationId, out.Sender, out.Text, out.Mine = convID, sender.Ref(), text, true
		ids, err := participants(ctx, tx, c)
		if err != nil {
			return err
		}
		return realtime.Publish(ctx, tx, ids, realtime.Event{Type: realtime.TypeMessage, Message: &out, ClientID: in.ClientId})
	})
	return out, err
}

func (s *Service) MarkRead(ctx context.Context, userID, convID uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := access(ctx, tx, userID, convID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO chat_reads (conversation_id, user_id, last_read_at) VALUES ($1, $2, clock_timestamp())
			ON CONFLICT (conversation_id, user_id) DO UPDATE SET last_read_at = EXCLUDED.last_read_at`, convID, userID); err != nil {
			return err
		}
		return realtime.Publish(ctx, tx, []uuid.UUID{userID}, realtime.Event{Type: realtime.TypeConversationRead, ConversationID: &convID})
	})
}

func (s *Service) DeleteMessage(ctx context.Context, userID, messageID uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var (
			convID, senderID uuid.UUID
			deleted          *time.Time
		)
		err := tx.QueryRow(ctx, "SELECT conversation_id, sender_id, deleted_at FROM chat_messages WHERE id = $1 FOR UPDATE", messageID).
			Scan(&convID, &senderID, &deleted)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && deleted != nil) {
			return errNoMessage
		}
		if err != nil {
			return err
		}
		c, err := access(ctx, tx, userID, convID)
		if err != nil {
			return errNoMessage
		}
		if senderID != userID && !(c.kind == "group" && c.isManager()) {
			return errForbidden
		}
		if _, err := tx.Exec(ctx, "UPDATE chat_messages SET deleted_at = clock_timestamp() WHERE id = $1", messageID); err != nil {
			return err
		}
		ids, err := participants(ctx, tx, c)
		if err != nil {
			return err
		}
		return realtime.Publish(ctx, tx, ids, realtime.Event{Type: realtime.TypeMessageDeleted, ConversationID: &convID, MessageID: &messageID})
	})
}

// LoadMessage loads one message for the realtime hub (payloads over the NOTIFY size limit).
// The `mine` flag is set per recipient by the hub.
func LoadMessage(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (api.ChatMessage, error) {
	m := api.ChatMessage{Id: id}
	var sender userref.Row
	err := pool.QueryRow(ctx, `SELECT m.conversation_id, m.text, m.created_at, `+userref.Columns+`
		FROM chat_messages m JOIN users u ON u.id = m.sender_id WHERE m.id = $1`, id).
		Scan(append([]any{&m.ConversationId, &m.Text, &m.CreatedAt}, sender.Dest()...)...)
	m.Sender = sender.Ref()
	return m, err
}

// StatusOf returns the HTTP status and error code of a chat error, or 0 for any other error.
func StatusOf(err error) (int, string) {
	var e *chatError
	if errors.As(err, &e) {
		return e.status, e.code
	}
	return 0, ""
}
