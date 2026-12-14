package learner

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
)

func (s *Service) Examples(ctx context.Context, userID, taskID uuid.UUID) (api.ExampleSet, error) {
	return readExamples(ctx, s.pool, userID, taskID)
}

func readExamples(ctx context.Context, db queryer, userID, taskID uuid.UUID) (api.ExampleSet, error) {
	out := api.ExampleSet{TaskId: taskID}
	err := db.QueryRow(ctx, `SELECT COALESCE(s.status, 'idle'), s.error FROM plan_tasks t
		LEFT JOIN task_example_sets s ON s.task_id = t.id AND s.user_id = t.user_id WHERE t.id = $2 AND t.user_id = $1`,
		userID, taskID).Scan(&out.Status, &out.Error)
	if err != nil {
		return out, missing(err)
	}
	rows, err := db.Query(ctx, `SELECT e.id, e.kind, e.title, e.summary, e.url, e.source_name, e.body,
		e.concept_id, c.title, e.created_at FROM task_examples e
		LEFT JOIN assessment_concepts c ON c.id = e.concept_id AND c.user_id = e.user_id
		WHERE e.user_id = $1 AND e.task_id = $2 ORDER BY e.created_at DESC, e.id`, userID, taskID)
	if err != nil {
		return out, err
	}
	out.Items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.Example, error) {
		var e api.Example
		err := row.Scan(&e.Id, &e.Kind, &e.Title, &e.Summary, &e.Url, &e.SourceName, &e.Body, &e.ConceptId, &e.ConceptName, &e.CreatedAt)
		return e, err
	})
	return out, err
}

func (s *Service) FindExamples(ctx context.Context, userID, taskID uuid.UUID, in api.ExampleFindInput) (api.ExampleSet, error) {
	var out api.ExampleSet
	hint := ""
	if in.Hint != nil {
		hint = strings.TrimSpace(*in.Hint)
	}
	task, err := s.q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: userID})
	if err != nil {
		return out, missing(err)
	}
	preflight := s.ai.Preflight(ctx, userID, ai.Medium)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: task.ProjectID, UserID: userID}); err != nil {
			return missing(err)
		}
		if _, err := q.LockPlanTask(ctx, sqlc.LockPlanTaskParams{ID: taskID, UserID: userID}); err != nil {
			return missing(err)
		}
		if in.ConceptId != nil {
			concepts, err := taskConcepts(ctx, tx, userID, taskID, in.ConceptId)
			if err != nil {
				return err
			}
			if len(concepts) == 0 {
				return errMissing
			}
		}
		attempt := uuid.New()
		tag, err := tx.Exec(ctx, `INSERT INTO task_example_sets (task_id, user_id, status, attempt_id)
			VALUES ($2, $1, 'generating', $3) ON CONFLICT (task_id) DO UPDATE SET
			status = 'generating', attempt_id = excluded.attempt_id, error = NULL
			WHERE task_example_sets.user_id = $1 AND task_example_sets.status <> 'generating'`, userID, taskID, attempt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errExamplesGenerating
		}
		if preflight != nil {
			return aiProblem(preflight)
		}
		if err := s.jobs.EnqueueTaskExamples(ctx, tx, jobs.TaskExamplesArgs{
			UserID: userID, TaskID: taskID, AttemptID: attempt, ConceptID: in.ConceptId, Hint: clip(hint, 300),
		}); err != nil {
			return err
		}
		out, err = readExamples(ctx, tx, userID, taskID)
		return err
	})
	return out, err
}

func (s *Service) DeleteExample(ctx context.Context, userID, id uuid.UUID) error {
	var removed uuid.UUID
	err := s.pool.QueryRow(ctx, `WITH deleted AS (
		DELETE FROM task_examples WHERE user_id = $1 AND id = $2 RETURNING task_id, title, url, user_id
	)
	INSERT INTO deleted_task_examples (user_id, project_id, task_id, title, url)
	SELECT d.user_id, p.project_id, d.task_id, d.title, d.url FROM deleted d
	JOIN plan_tasks t ON t.id = d.task_id AND t.user_id = d.user_id
	JOIN plans p ON p.id = t.plan_id AND p.user_id = d.user_id RETURNING task_id`, userID, id).Scan(&removed)
	return missing(err)
}

type exampleConcept struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

func taskConcepts(ctx context.Context, db queryer, userID, taskID uuid.UUID, focus *uuid.UUID) ([]exampleConcept, error) {
	rows, err := db.Query(ctx, `SELECT c.id, c.title FROM plan_tasks t
		JOIN plan_steps s ON s.id = t.step_id AND s.user_id = t.user_id
		JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
		JOIN assessments a ON a.project_id = p.project_id AND a.user_id = t.user_id
		JOIN assessment_concepts c ON c.assessment_id = a.id AND c.user_id = t.user_id AND c.id = ANY(s.concept_ids)
		WHERE t.user_id = $1 AND t.id = $2 AND ($3::uuid IS NULL OR c.id = $3)
		ORDER BY c.position, c.id LIMIT 12`, userID, taskID, focus)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (exampleConcept, error) {
		var c exampleConcept
		err := row.Scan(&c.ID, &c.Title)
		return c, err
	})
}

type previousExample struct {
	Title string  `json:"title"`
	URL   *string `json:"url"`
}

func exampleHistory(ctx context.Context, db queryer, userID, taskID uuid.UUID) ([]previousExample, error) {
	rows, err := db.Query(ctx, `SELECT title, url FROM task_examples WHERE user_id = $1 AND task_id = $2
		UNION ALL SELECT title, url FROM deleted_task_examples WHERE user_id = $1 AND task_id = $2`, userID, taskID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (previousExample, error) {
		var e previousExample
		err := row.Scan(&e.Title, &e.URL)
		return e, err
	})
}

var errNoExampleDraft = errors.New("examples must include at least two fresh usable examples")
