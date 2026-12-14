package learner

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
)

type review struct {
	api.PlanReview
	planID        uuid.UUID
	planCreatedAt time.Time
}

const reviewSelect = `SELECT r.id, r.project_id, p.title, r.status, r.trigger, r.week_start, r.summary,
	r.insights, r.pace_minutes_per_day, r.changes, r.error, r.created_at, r.decided_at, r.plan_id, r.plan_created_at
	FROM plan_reviews r JOIN projects p ON p.id = r.project_id AND p.user_id = r.user_id`

func scanReview(row scanner) (review, error) {
	var r review
	var changes []byte
	err := row.Scan(&r.Id, &r.ProjectId, &r.ProjectTitle, &r.Status, &r.Trigger, &r.WeekStart.Time,
		&r.Summary, &r.Insights, &r.PaceMinutesPerDay, &changes, &r.Error, &r.CreatedAt, &r.DecidedAt, &r.planID, &r.planCreatedAt)
	if err != nil {
		return r, missing(err)
	}
	return r, json.Unmarshal(changes, &r.Changes)
}

func readReview(ctx context.Context, db queryer, userID, id uuid.UUID, lock bool) (review, error) {
	query := reviewSelect + " WHERE r.user_id = $1 AND r.id = $2"
	if lock {
		query += " FOR UPDATE OF r"
	}
	return scanReview(db.QueryRow(ctx, query, userID, id))
}

func (s *Service) Review(ctx context.Context, userID, id uuid.UUID) (api.PlanReview, error) {
	r, err := readReview(ctx, s.pool, userID, id, false)
	return r.PlanReview, err
}

func (s *Service) Reviews(ctx context.Context, userID uuid.UUID, projectID *uuid.UUID) (api.PlanReviewList, error) {
	var out api.PlanReviewList
	if projectID != nil {
		if _, err := s.q.GetProject(ctx, sqlc.GetProjectParams{ID: *projectID, UserID: userID}); err != nil {
			return out, missing(err)
		}
	}
	rows, err := s.pool.Query(ctx, reviewSelect+` WHERE r.user_id = $1
		AND (($2::uuid IS NULL AND r.status = 'ready') OR r.project_id = $2)
		ORDER BY r.created_at DESC, r.id`, userID, projectID)
	if err != nil {
		return out, err
	}
	out.Items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.PlanReview, error) {
		r, err := scanReview(row)
		return r.PlanReview, err
	})
	return out, err
}

func saturday(date time.Time) time.Time {
	return date.AddDate(0, 0, -(int(date.Weekday())+1)%7)
}

func (s *Service) CreateReview(ctx context.Context, userID, projectID uuid.UUID, weekly bool) (api.PlanReview, error) {
	var out api.PlanReview
	date, err := localDate(s.now(), nil)
	if err != nil {
		return out, err
	}
	start := saturday(date)
	trigger := "manual"
	preflight := s.ai.Preflight(ctx, userID, ai.Strong)
	if weekly {
		trigger = "weekly"
		// Review the most recently completed week.
		start = start.AddDate(0, 0, -7)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			return missing(err)
		}
		plan, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{UserID: userID, ProjectID: projectID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && plan.Status != "ready") {
			return errPlanNotReady
		}
		if err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM plan_reviews
			WHERE user_id = $1 AND project_id = $2 AND (status = 'generating' OR ($3 AND created_at > now() - interval '7 days')))`,
			userID, projectID, weekly).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return errReviewGenerating
		}
		if preflight != nil {
			return aiProblem(preflight)
		}
		var id uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO plan_reviews (user_id, project_id, plan_id, plan_created_at, trigger, week_start)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			userID, projectID, plan.ID, plan.CreatedAt, trigger, start).Scan(&id)
		if err != nil {
			return err
		}
		if err := s.jobs.EnqueuePlanReview(ctx, tx, jobs.PlanReviewArgs{UserID: userID, ReviewID: id}); err != nil {
			return err
		}
		r, err := readReview(ctx, tx, userID, id, false)
		out = r.PlanReview
		return err
	})
	return out, err
}

func (s *Service) DismissReview(ctx context.Context, userID, id uuid.UUID) (api.PlanReview, error) {
	var out api.PlanReview
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := readReview(ctx, tx, userID, id, true)
		if err != nil {
			return err
		}
		if r.Status != "ready" {
			return errReviewNotReady
		}
		_, err = tx.Exec(ctx, `UPDATE plan_reviews SET status = 'dismissed', decided_at = now() WHERE user_id = $1 AND id = $2`, userID, id)
		if err != nil {
			return err
		}
		out, err = reviewInTx(ctx, tx, userID, id)
		return err
	})
	return out, err
}

func reviewInTx(ctx context.Context, tx pgx.Tx, userID, id uuid.UUID) (api.PlanReview, error) {
	r, err := readReview(ctx, tx, userID, id, false)
	return r.PlanReview, err
}

func (s *Service) ApplyReview(ctx context.Context, userID, id uuid.UUID, ids []uuid.UUID) (api.PlanReview, error) {
	var out api.PlanReview
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := readReview(ctx, tx, userID, id, false)
		if err != nil {
			return err
		}
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{UserID: userID, ID: r.ProjectId}); err != nil {
			return missing(err)
		}
		r, err = readReview(ctx, tx, userID, id, true)
		if err != nil {
			return err
		}
		if r.Status != "ready" {
			return errReviewNotReady
		}
		plan, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{UserID: userID, ProjectID: r.ProjectId})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !samePlan(r, plan)) {
			return errPlanChanged
		}
		if err != nil {
			return err
		}

		selected := make(map[uuid.UUID]bool, len(ids))
		for _, id := range ids {
			selected[id] = true
		}
		current, err := loadReviewPlan(ctx, q, userID, plan.ID)
		if err != nil {
			return err
		}
		for i := range r.Changes {
			change := &r.Changes[i]
			change.Status = "rejected"
			if !selected[change.Id] {
				continue
			}
			delete(selected, change.Id)
			applied, err := applyChange(ctx, tx, q, plan, current, *change)
			if err != nil {
				return err
			}
			if applied {
				change.Status = "applied"
				current, err = loadReviewPlan(ctx, q, userID, plan.ID)
				if err != nil {
					return err
				}
			}
		}
		if len(selected) > 0 {
			return errInvalid
		}
		changes, err := json.Marshal(r.Changes)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE plan_reviews SET status = 'applied', changes = $3, decided_at = now()
			WHERE user_id = $1 AND id = $2`, userID, id, changes)
		if err != nil {
			return err
		}
		out, err = reviewInTx(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		return jobs.PrefetchLessons(ctx, tx, q, s.jobs, sqlc.LockUpcomingLessonsParams{UserID: userID, PlanID: plan.ID})
	})
	return out, err
}

func samePlan(r review, plan sqlc.Plan) bool {
	return plan.Status == "ready" && plan.ID == r.planID && plan.CreatedAt.Equal(r.planCreatedAt)
}
