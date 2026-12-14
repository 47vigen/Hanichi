package progress

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

const (
	maxCredit  = 60
	sessionGap = 5 * time.Minute
)

func (s *Service) Heartbeat(ctx context.Context, userID uuid.UUID, input api.HeartbeatInput) error {
	if !input.Kind.Valid() || input.Seconds < 1 || input.Seconds > maxCredit {
		return errHeartbeat
	}
	loc, err := timezone(input.Tz)
	if err != nil {
		return err
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		// Serialize all tabs for this user, including heartbeats with no project.
		if _, err := q.LockHeartbeatUser(ctx, userID); err != nil {
			return err
		}
		project, err := heartbeatProject(ctx, q, userID, input)
		if err != nil {
			return err
		}
		prev, err := q.GetHeartbeatState(ctx, userID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		now := s.now()
		if now.Before(prev.LastSeenAt) {
			now = prev.LastSeenAt
		}
		credit := input.Seconds
		projectKey := ""
		if project != nil {
			projectKey = project.String()
		}

		var sessionID uuid.UUID
		elapsed := now.Sub(prev.LastSeenAt)
		if prev.SessionID.Valid && elapsed < sessionGap && prev.SessionProject == projectKey {
			sessionID = uuid.UUID(prev.SessionID.Bytes)
			credit = min(credit, int(elapsed/time.Second)+5)
		} else {
			sessionID = uuid.New()
		}

		used := 0
		if now.Truncate(time.Minute).Equal(prev.LastSeenAt.Truncate(time.Minute)) {
			used = int(prev.MinuteSeconds)
		}
		credit = min(credit, maxCredit-used)
		return q.RecordHeartbeat(ctx, sqlc.RecordHeartbeatParams{
			UserID: userID, ProjectID: nullableUUID(project), Kind: string(input.Kind),
			SessionID: sessionID, SeenAt: now, LocalDate: civilDate(now.In(loc)),
			CreditedSeconds: int32(credit), MinuteSeconds: int32(used + credit),
		})
	})
}

func heartbeatProject(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, input api.HeartbeatInput) (*uuid.UUID, error) {
	project := input.ProjectId
	var related []string
	if input.DocumentId != nil || input.TaskId != nil {
		refs, err := q.GetHeartbeatReferences(ctx, sqlc.GetHeartbeatReferencesParams{
			UserID: userID, DocumentID: nullableUUID(input.DocumentId), TaskID: nullableUUID(input.TaskId),
		})
		if err != nil {
			return nil, err
		}
		if (input.DocumentId != nil && refs.DocumentProject == "") || (input.TaskId != nil && refs.TaskProject == "") {
			return nil, errNotFound
		}
		related = []string{refs.DocumentProject, refs.TaskProject}
		for _, id := range related {
			if project == nil && id != "" {
				parsed, err := uuid.Parse(id)
				if err != nil {
					return nil, err
				}
				project = &parsed
			}
		}
	}
	if project == nil {
		return nil, nil
	}
	_, err := q.LockHeartbeatProject(ctx, sqlc.LockHeartbeatProjectParams{ID: *project, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	for _, id := range related {
		if id != "" && id != project.String() {
			return nil, errProjectMismatch
		}
	}
	return project, nil
}

func nullableUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}
