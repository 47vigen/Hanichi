package learner

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
)

const reflectionFields = "r.id, r.local_date, r.project_id, p.title, r.text, r.created_at, r.updated_at"

func scanReflection(row scanner) (api.Reflection, error) {
	var item api.Reflection
	err := row.Scan(&item.Id, &item.Date.Time, &item.ProjectId, &item.ProjectTitle, &item.Text, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func (s *Service) Reflections(ctx context.Context, userID uuid.UUID, p api.ListReflectionsParams) (api.ReflectionList, error) {
	var from, to *time.Time
	if p.From != nil {
		from = &p.From.Time
	}
	if p.To != nil {
		to = &p.To.Time
	}
	rows, err := s.pool.Query(ctx, `SELECT `+reflectionFields+`
		FROM reflections r LEFT JOIN projects p ON p.id = r.project_id AND p.user_id = r.user_id
		WHERE r.user_id = $1 AND ($2::date IS NULL OR r.local_date >= $2)
			AND ($3::date IS NULL OR r.local_date <= $3) AND ($4::uuid IS NULL OR r.project_id = $4)
		ORDER BY r.local_date DESC, r.updated_at DESC, r.id`, userID, from, to, p.ProjectId)
	if err != nil {
		return api.ReflectionList{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.Reflection, error) { return scanReflection(row) })
	return api.ReflectionList{Items: items}, err
}

func (s *Service) SaveReflection(ctx context.Context, userID uuid.UUID, in api.ReflectionInput) (api.Reflection, error) {
	var out api.Reflection
	in.Text = strings.TrimSpace(in.Text)
	if !bounded(in.Text, 1000) {
		return out, errInvalid
	}
	date, err := localDate(s.now(), in.Tz)
	if err != nil {
		return out, err
	}
	tier, preflight := jobs.MemoryTier(ctx, s.ai, userID)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		out, err = scanReflection(tx.QueryRow(ctx, `WITH r AS (
			INSERT INTO reflections (user_id, project_id, local_date, text)
			SELECT $1, $2::uuid, $3, $4
			WHERE $2::uuid IS NULL OR EXISTS (SELECT 1 FROM projects WHERE id = $2 AND user_id = $1)
			ON CONFLICT (user_id, local_date, project_id) DO UPDATE SET text = excluded.text, updated_at = now()
			RETURNING *
		) SELECT `+reflectionFields+` FROM r LEFT JOIN projects p ON p.id = r.project_id AND p.user_id = r.user_id`,
			userID, in.ProjectId, date, in.Text))
		if err != nil {
			return missing(err)
		}
		if preflight == nil {
			_, err = s.jobs.RequestMemoryRefresh(ctx, tx, userID, tier, false)
		}
		return err
	})
	return out, err
}
