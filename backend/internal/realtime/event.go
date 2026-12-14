// Package realtime delivers server-pushed events to browsers over WebSockets.
//
// Any process (API server or worker) publishes an event with Publish, which sends a Postgres
// NOTIFY on channel hanichi_rt. Every API server process listens on that channel and hands the event
// to its in-process Hub, which writes it to the connected sockets of the target users. A NOTIFY
// issued inside a transaction is only delivered when the transaction commits.
package realtime

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// Channel is the Postgres LISTEN/NOTIFY channel shared by every process.
const Channel = "hanichi_rt"

type EventType string

const (
	TypeHello            EventType = "hello"
	TypeMessage          EventType = "message"
	TypeMessageDeleted   EventType = "message_deleted"
	TypeConversationRead EventType = "conversation_read"
	TypeNotification     EventType = "notification"
	TypeUnread           EventType = "unread"
	TypePong             EventType = "pong"
)

// Event is the JSON frame sent over the socket (schema RealtimeEvent in api/openapi.yaml).
type Event struct {
	Type           EventType         `json:"type"`
	Message        *api.ChatMessage  `json:"message,omitempty"`
	ClientID       *string           `json:"clientId,omitempty"`
	ConversationID *uuid.UUID        `json:"conversationId,omitempty"`
	MessageID      *uuid.UUID        `json:"messageId,omitempty"`
	Notification   *api.Notification `json:"notification,omitempty"`
	Unread         *api.UnreadCounts `json:"unread,omitempty"`
}

// Execer is satisfied by pgx.Tx, *pgxpool.Pool and *pgx.Conn.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// envelope is the NOTIFY payload. Postgres limits a payload to 8000 bytes, so a chat message that
// does not fit is replaced by its id and the receiving server loads it from the database.
type envelope struct {
	UserIDs []uuid.UUID `json:"userIds"`
	Event   Event       `json:"event"`
	// LoadMessage asks the receiver to load this chat message into Event.Message.
	LoadMessage *uuid.UUID `json:"loadMessage,omitempty"`
}

const (
	maxPayload   = 7500
	usersPerSend = 80
)

// Publish sends ev to every socket of the given users, on every API server instance.
// Call it with the transaction that made the change so the event appears only after commit.
// An `unread` event without counts, or a message, notification or read event, makes the hub
// follow up with fresh unread counts for each connected recipient.
func Publish(ctx context.Context, db Execer, userIDs []uuid.UUID, ev Event) error {
	for len(userIDs) > 0 {
		n := min(len(userIDs), usersPerSend)
		if err := publishChunk(ctx, db, userIDs[:n], ev); err != nil {
			return err
		}
		userIDs = userIDs[n:]
	}
	return nil
}

func publishChunk(ctx context.Context, db Execer, userIDs []uuid.UUID, ev Event) error {
	env := envelope{UserIDs: userIDs, Event: ev}
	payload, err := json.Marshal(env)
	if err != nil {
		return err
	}
	if len(payload) > maxPayload && ev.Message != nil {
		id := ev.Message.Id
		env.LoadMessage = &id
		env.Event.Message = nil
		if payload, err = json.Marshal(env); err != nil {
			return err
		}
	}
	if len(payload) > maxPayload {
		return fmt.Errorf("realtime: event too large (%d bytes)", len(payload))
	}
	_, err = db.Exec(ctx, "SELECT pg_notify($1, $2)", Channel, string(payload))
	return err
}
