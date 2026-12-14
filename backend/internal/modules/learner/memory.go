package learner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

const memoryItemFields = `i.id, i.kind, i.text, i.project_id, p.title, i.concept_id, i.evidence,
	i.source, i.pinned, i.stale, i.created_at, i.updated_at`

func scanMemoryItem(row scanner) (api.MemoryItem, error) {
	var item api.MemoryItem
	var stale bool
	err := row.Scan(&item.Id, &item.Kind, &item.Text, &item.ProjectId, &item.ProjectTitle,
		&item.ConceptId, &item.Evidence, &item.Source, &item.Pinned, &stale, &item.CreatedAt, &item.UpdatedAt)
	item.Stale = &stale
	return item, err
}

func memoryItems(ctx context.Context, q queryer, userID uuid.UUID) ([]api.MemoryItem, error) {
	rows, err := q.Query(ctx, `SELECT `+memoryItemFields+`
		FROM learner_memory_items i LEFT JOIN projects p ON p.id = i.project_id AND p.user_id = i.user_id
		WHERE i.user_id = $1 ORDER BY i.pinned DESC, i.kind, i.updated_at DESC, i.id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.MemoryItem, error) { return scanMemoryItem(row) })
}

func (s *Service) Memory(ctx context.Context, userID uuid.UUID) (api.LearnerMemory, error) {
	var out api.LearnerMemory
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var err error
		out, err = s.memory(ctx, tx, userID)
		return err
	})
	return out, err
}

func (s *Service) memory(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (api.LearnerMemory, error) {
	out := api.LearnerMemory{Status: "empty"}
	err := tx.QueryRow(ctx, `SELECT status, version, summary, refreshed_at, error, consolidated_at FROM learner_memories WHERE user_id = $1`, userID).
		Scan(&out.Status, &out.Version, &out.Summary, &out.RefreshedAt, &out.Error, &out.ConsolidatedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	out.Card, err = loadCard(ctx, tx, userID)
	if err != nil {
		return out, err
	}
	out.Items, err = memoryItems(ctx, tx, userID)
	if err != nil {
		return out, err
	}
	now := s.now()
	today, err := localDate(now, nil)
	if err != nil {
		return out, err
	}
	pattern, err := s.q.WithTx(tx).LearnerStudyPattern(ctx, sqlc.LearnerStudyPatternParams{
		UserID: userID, Today: today, Since: now.AddDate(0, 0, -30),
	})
	if err != nil {
		return out, err
	}
	out.StudyPattern = api.StudyPattern{
		ActiveMinutes7d: int(pattern.Minutes), ActiveDays7d: int(pattern.Days), AvgSessionMinutes: int(pattern.AvgMinutes),
		PreferredHours: make([]int, 0, len(pattern.Hours)),
	}
	for _, hour := range pattern.Hours {
		out.StudyPattern.PreferredHours = append(out.StudyPattern.PreferredHours, int(hour))
	}
	return out, nil
}

func (s *Service) Refresh(ctx context.Context, userID uuid.UUID) (api.LearnerMemory, error) {
	var out api.LearnerMemory
	var active bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM learner_memories WHERE user_id = $1 AND status = 'updating')`, userID).Scan(&active); err != nil {
		return out, err
	}
	if active {
		return out, errUpdating
	}
	tier, err := jobs.MemoryTier(ctx, s.ai, userID)
	if err != nil {
		return out, aiProblem(err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		started, err := s.jobs.RequestMemoryRefresh(ctx, tx, userID, tier, true)
		if err != nil {
			return err
		}
		if !started {
			return errUpdating
		}
		out, err = s.memory(ctx, tx, userID)
		return err
	})
	return out, err
}

func (s *Service) AddMemoryItem(ctx context.Context, userID uuid.UUID, in api.MemoryItemCreate) (api.MemoryItem, error) {
	in.Text = strings.TrimSpace(in.Text)
	if !in.Kind.Valid() || !bounded(in.Text, 300) {
		return api.MemoryItem{}, errInvalid
	}
	item, err := scanMemoryItem(s.pool.QueryRow(ctx, `WITH i AS (
		INSERT INTO learner_memory_items (user_id, project_id, kind, text, source)
		SELECT $1, $2::uuid, $3, $4, 'user'
		WHERE $2::uuid IS NULL OR EXISTS (SELECT 1 FROM projects WHERE id = $2 AND user_id = $1)
		RETURNING *
	) SELECT `+memoryItemFields+` FROM i LEFT JOIN projects p ON p.id = i.project_id AND p.user_id = i.user_id`,
		userID, in.ProjectId, in.Kind, in.Text))
	return item, missing(err)
}

func (s *Service) EditMemoryItem(ctx context.Context, userID, id uuid.UUID, in api.MemoryItemUpdate) (api.MemoryItem, error) {
	if in.Text != nil {
		value := strings.TrimSpace(*in.Text)
		in.Text = &value
		if !bounded(value, 300) {
			return api.MemoryItem{}, errInvalid
		}
	}
	if in.Kind != nil && !in.Kind.Valid() {
		return api.MemoryItem{}, errInvalid
	}
	item, err := scanMemoryItem(s.pool.QueryRow(ctx, `WITH i AS (
		UPDATE learner_memory_items SET kind = COALESCE($3, kind), text = COALESCE($4, text),
			pinned = COALESCE($5, pinned), updated_at = now(),
			source = CASE WHEN $3::text IS NOT NULL OR $4::text IS NOT NULL THEN 'user' ELSE source END,
			evidence = CASE WHEN $3::text IS NOT NULL OR $4::text IS NOT NULL THEN NULL ELSE evidence END
		WHERE user_id = $1 AND id = $2 RETURNING *
	) SELECT `+memoryItemFields+` FROM i LEFT JOIN projects p ON p.id = i.project_id AND p.user_id = i.user_id`,
		userID, id, in.Kind, in.Text, in.Pinned))
	return item, missing(err)
}

func fingerprint(text string) string {
	const normalization = "\u200c"
	text = strings.NewReplacer(normalization, " ", "ي", "ی", "ك", "ک").Replace(strings.ToLower(text))
	text = strings.TrimRight(strings.Join(strings.Fields(text), " "), ".!?؟۔")
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func (s *Service) ForgetMemoryItem(ctx context.Context, userID, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Serialize deletion against a rebuild's final write, including an AI result
		// already in flight when the learner deletes a fact.
		if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
			return err
		}
		var text string
		err := tx.QueryRow(ctx, `DELETE FROM learner_memory_items WHERE user_id = $1 AND id = $2 RETURNING text`, userID, id).Scan(&text)
		if err != nil {
			return missing(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO learner_forgotten_facts (user_id, fingerprint) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			userID, fingerprint(text))
		return err
	})
}
