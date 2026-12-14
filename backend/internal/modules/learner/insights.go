package learner

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

var (
	errForbidden        = &problem{"forbidden", "برای این کار دسترسی کافی ندارید."}
	errInsightsUpdating = &problem{"insights_updating", "تحلیل گروه در حال آماده شدن است."}
)

// minInsightMembers is the smallest group a row may describe; anything backed by fewer members
// would point at an individual.
const minInsightMembers = 2

// authorizeInsights checks the caller manages the team and the team project belongs to it.
// A caller who is not in the team, or an unknown project, sees 404; a plain member sees 403.
func authorizeInsights(ctx context.Context, db queryer, teamID, teamProjectID, userID uuid.UUID) error {
	var role string
	err := db.QueryRow(ctx, `SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID).Scan(&role)
	if err != nil {
		return missing(err)
	}
	var ok bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM team_projects WHERE id = $1 AND team_id = $2)`, teamProjectID, teamID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errMissing
	}
	if role != string(api.Owner) && role != string(api.Manager) {
		return errForbidden
	}
	return nil
}

// Insights returns the live aggregates plus the cached AI summary for managers of the team.
func (s *Service) Insights(ctx context.Context, teamID, teamProjectID, userID uuid.UUID) (api.TeamProjectInsights, error) {
	if err := authorizeInsights(ctx, s.pool, teamID, teamProjectID, userID); err != nil {
		return api.TeamProjectInsights{}, err
	}
	return s.insights(ctx, teamProjectID)
}

func (s *Service) insights(ctx context.Context, teamProjectID uuid.UUID) (api.TeamProjectInsights, error) {
	out, err := s.insightAggregates(ctx, teamProjectID)
	if err != nil {
		return out, err
	}
	out.Status = api.MemoryStatusReady
	var status string
	err = s.pool.QueryRow(ctx, `SELECT status, summary, generated_at FROM team_project_insights WHERE team_project_id = $1`, teamProjectID).
		Scan(&status, &out.Summary, &out.GeneratedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	if err == nil {
		out.Status = api.MemoryStatus(status)
	}
	return out, nil
}

// RefreshInsights queues the AI advice for the managers of a team project.
func (s *Service) RefreshInsights(ctx context.Context, teamID, teamProjectID, userID uuid.UUID) (api.TeamProjectInsights, error) {
	if err := authorizeInsights(ctx, s.pool, teamID, teamProjectID, userID); err != nil {
		return api.TeamProjectInsights{}, err
	}
	tier, err := jobs.MemoryTier(ctx, s.ai, userID)
	if err != nil {
		return api.TeamProjectInsights{}, aiProblem(err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		attempt := uuid.New()
		// A request stuck for over 30 minutes (lost worker) may be restarted.
		var started uuid.UUID
		err := tx.QueryRow(ctx, `INSERT INTO team_project_insights (team_project_id, status, attempt_id, requested_by, requested_at)
			VALUES ($1, 'updating', $2, $3, now())
			ON CONFLICT (team_project_id) DO UPDATE SET status = 'updating', attempt_id = excluded.attempt_id,
				requested_by = excluded.requested_by, requested_at = now(), error = NULL
			WHERE team_project_insights.status <> 'updating' OR team_project_insights.requested_at < now() - interval '30 minutes'
			RETURNING attempt_id`, teamProjectID, attempt, userID).Scan(&started)
		if errors.Is(err, pgx.ErrNoRows) {
			return errInsightsUpdating
		}
		if err != nil {
			return err
		}
		return s.jobs.EnqueueInsights(ctx, tx, jobs.InsightsArgs{TeamProjectID: teamProjectID, AttemptID: attempt, RequestedBy: userID, Tier: tier})
	})
	if err != nil {
		return api.TeamProjectInsights{}, err
	}
	return s.insights(ctx, teamProjectID)
}

// insightAggregates computes the group numbers. It never returns user ids or names, and omits any
// row that fewer than minInsightMembers members stand behind.
func (s *Service) insightAggregates(ctx context.Context, teamProjectID uuid.UUID) (api.TeamProjectInsights, error) {
	out := api.TeamProjectInsights{Status: api.MemoryStatusReady, StuckSteps: []api.InsightStep{},
		HardQuestions: []api.InsightQuestion{}, WeakConcepts: []api.InsightConcept{}}
	err := s.pool.QueryRow(ctx, `SELECT count(*)::int, count(*) FILTER (WHERE
		EXISTS (SELECT 1 FROM activity_days d WHERE d.user_id = c.user_id AND d.project_id = c.project_id
			AND d.local_date > (now() AT TIME ZONE 'Asia/Tehran')::date - 7)
		OR EXISTS (SELECT 1 FROM study_sessions s WHERE s.user_id = c.user_id AND s.project_id = c.project_id
			AND s.last_seen_at >= now() - interval '7 days' AND s.active_seconds > 0)
		OR EXISTS (SELECT 1 FROM plan_tasks t JOIN plans p ON p.id = t.plan_id WHERE p.project_id = c.project_id
			AND t.user_id = c.user_id AND t.done_at >= now() - interval '7 days'))::int
		FROM team_project_copies c WHERE c.team_project_id = $1`, teamProjectID).Scan(&out.MemberCount, &out.ActiveMembers)
	if err != nil {
		return out, err
	}

	rows, err := s.pool.Query(ctx, `WITH copies AS (
			SELECT c.user_id, p.id AS plan_id, p.created_at AS plan_created
			FROM team_project_copies c JOIN plans p ON p.project_id = c.project_id WHERE c.team_project_id = $1
		), progress AS (
			SELECT c.user_id, c.plan_id, GREATEST(c.plan_created,
				COALESCE((SELECT max(t.done_at) FROM plan_tasks t WHERE t.plan_id = c.plan_id), 'epoch'),
				COALESCE((SELECT max(s.completed_at) FROM plan_steps s WHERE s.plan_id = c.plan_id), 'epoch')) AS last_at
			FROM copies c
		), current_step AS (
			SELECT DISTINCT ON (s.plan_id) s.team_step_id, pr.last_at
			FROM plan_steps s JOIN progress pr ON pr.plan_id = s.plan_id
			WHERE s.completed_at IS NULL ORDER BY s.plan_id, s.position
		), spans AS (
			SELECT team_step_id, GREATEST(0, extract(epoch FROM completed_at - started_at) / 86400.0) AS days, completed_at FROM (
				SELECT s.team_step_id, s.completed_at,
					COALESCE(lag(s.completed_at) OVER (PARTITION BY s.plan_id ORDER BY s.position), c.plan_created) AS started_at
				FROM plan_steps s JOIN copies c ON c.plan_id = s.plan_id) x
			WHERE completed_at IS NOT NULL AND team_step_id IS NOT NULL
		)
		SELECT st.id, st.position, st.title,
			(SELECT count(*) FROM current_step cs WHERE cs.team_step_id = st.id AND cs.last_at < now() - interval '3 days')::int AS stuck,
			(SELECT count(*) FROM spans sp WHERE sp.team_step_id = st.id)::int AS done,
			(SELECT avg(sp.days) FROM spans sp WHERE sp.team_step_id = st.id HAVING count(*) >= $2)::real AS avg_days
		FROM plan_steps st JOIN team_projects tp ON tp.source_plan_id = st.plan_id WHERE tp.id = $1
		ORDER BY stuck DESC, st.position`, teamProjectID, minInsightMembers)
	if err != nil {
		return out, err
	}
	steps, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.InsightStep, error) {
		var st api.InsightStep
		var position int32
		err := row.Scan(&st.StepId, &position, &st.Title, &st.MembersStuck, &st.MembersDone, &st.AvgDays)
		st.Position = int(position)
		return st, err
	})
	if err != nil {
		return out, err
	}
	for _, st := range steps {
		if st.MembersStuck >= minInsightMembers && len(out.StuckSteps) < 10 {
			out.StuckSteps = append(out.StuckSteps, st)
		}
	}

	rows, err = s.pool.Query(ctx, `SELECT text, step_title, attempts, wrong FROM (
			SELECT src.title AS text, st.title AS step_title, count(*)::int AS attempts,
				(count(*) FILTER (WHERE s.score < 0.7))::real / count(*) AS wrong
			FROM code_submissions s
			JOIN code_exercises e ON e.id = s.exercise_id AND e.user_id = s.user_id
			JOIN plan_tasks t ON t.id = e.task_id
			JOIN plan_tasks src ON src.id = t.team_task_id
			JOIN plan_steps st ON st.id = src.step_id
			JOIN team_project_copies c ON c.project_id = e.project_id AND c.user_id = e.user_id AND c.team_project_id = $1
			WHERE s.status = 'ready' AND s.score IS NOT NULL
			GROUP BY src.id, st.id HAVING count(DISTINCT s.user_id) >= $2
			UNION ALL
			SELECT 'آزمون‌های قدم «' || st.title || '»', st.title, count(*)::int,
				(count(*) FILTER (WHERE i.correct IS FALSE))::real / count(*)
			FROM quiz_items i JOIN quizzes q ON q.id = i.quiz_id AND q.user_id = i.user_id
			JOIN team_project_copies c ON c.project_id = q.project_id AND c.user_id = q.user_id AND c.team_project_id = $1
			JOIN plans pl ON pl.project_id = c.project_id
			JOIN plan_steps cs ON cs.plan_id = pl.id AND cs.team_step_id IS NOT NULL
			JOIN assessment_concepts ac ON ac.id = ANY (cs.concept_ids) AND lower(ac.title) = lower(i.concept_title)
			JOIN plan_steps st ON st.id = cs.team_step_id
			WHERE i.grading_status = 'graded' AND i.correct IS NOT NULL
			GROUP BY st.id HAVING count(DISTINCT i.user_id) >= $2
		) q WHERE wrong > 0 ORDER BY wrong DESC, attempts DESC, text LIMIT 10`, teamProjectID, minInsightMembers)
	if err != nil {
		return out, err
	}
	out.HardQuestions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.InsightQuestion, error) {
		var q api.InsightQuestion
		err := row.Scan(&q.Text, &q.StepTitle, &q.Attempts, &q.WrongRate)
		return q, err
	})
	if err != nil {
		return out, err
	}

	rows, err = s.pool.Query(ctx, `SELECT min(ac.title), count(DISTINCT i.user_id)::int
		FROM learner_memory_items i
		JOIN assessment_concepts ac ON ac.id = i.concept_id AND ac.user_id = i.user_id
		JOIN assessments a ON a.id = ac.assessment_id AND a.user_id = ac.user_id
		JOIN team_project_copies c ON c.project_id = a.project_id AND c.user_id = i.user_id AND c.team_project_id = $1
		WHERE i.kind = 'weakness' AND NOT i.stale
		GROUP BY lower(ac.title) HAVING count(DISTINCT i.user_id) >= $2
		ORDER BY count(DISTINCT i.user_id) DESC, lower(ac.title) LIMIT 10`, teamProjectID, minInsightMembers)
	if err != nil {
		return out, err
	}
	out.WeakConcepts, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.InsightConcept, error) {
		var c api.InsightConcept
		err := row.Scan(&c.Concept, &c.Members)
		return c, err
	})
	if out.HardQuestions == nil {
		out.HardQuestions = []api.InsightQuestion{}
	}
	if out.WeakConcepts == nil {
		out.WeakConcepts = []api.InsightConcept{}
	}
	slices.SortStableFunc(out.StuckSteps, func(a, b api.InsightStep) int { return b.MembersStuck - a.MembersStuck })
	return out, err
}
