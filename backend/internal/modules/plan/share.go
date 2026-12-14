package plan

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

// maxMissingContent caps the missing list the readiness view returns.
const maxMissingContent = 50

var errGroupPending = &apiError{"group_content_pending", "این درس را سازندهٔ گروه هنوز نساخته است."}

// ShareReadiness reports whether the owner's plan, every lesson and every exercise of a project
// are generated, i.e. whether the project may become a group or join a team.
func ShareReadiness(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) (api.ShareReadiness, error) {
	out := api.ShareReadiness{Missing: []api.MissingContent{}}
	row, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	out.PlanReady = err == nil && row.Status == "ready"
	tasks, err := q.ListShareContent(ctx, sqlc.ListShareContentParams{ProjectID: projectID, UserID: userID})
	if err != nil {
		return out, err
	}
	for _, task := range tasks {
		progress, state := &out.Lessons, task.LessonStatus
		if task.Kind == "exercise" {
			progress, state = &out.Exercises, exerciseState(task.ExerciseStatus)
		}
		progress.Total++
		switch state {
		case "ready":
			progress.Ready++
			continue
		case "generating":
			progress.Generating++
		case "failed":
			progress.Failed++
		}
		if len(out.Missing) < maxMissingContent {
			out.Missing = append(out.Missing, api.MissingContent{
				Kind: api.TaskKind(task.Kind), State: state, StepId: task.StepID, StepTitle: task.StepTitle,
				TaskId: task.TaskID, TaskTitle: task.TaskTitle,
			})
		}
	}
	out.Ready = out.PlanReady && out.Lessons.Ready == out.Lessons.Total && out.Exercises.Ready == out.Exercises.Total
	return out, nil
}

// exerciseState maps a code_exercises status (” = no row) to none, generating, failed or ready.
func exerciseState(status string) string {
	switch status {
	case "ready", "not_applicable":
		return "ready"
	case "pending":
		return "generating"
	case "failed":
		return "failed"
	default:
		return "none"
	}
}

func (s *Service) ShareReadiness(ctx context.Context, userID, projectID uuid.UUID) (api.ShareReadiness, error) {
	var out api.ShareReadiness
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if _, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID}); err != nil {
			return missing(err, errProject)
		}
		var err error
		out, err = ShareReadiness(ctx, q, userID, projectID)
		return err
	})
	return out, err
}

// GenerateAllContent queues every lesson and exercise the project still lacks. Items that are
// generating stay as they are; failed and never-started ones restart. Tasks that follow a group's
// source task are never generated here: the group's creator owns that content.
func (s *Service) GenerateAllContent(ctx context.Context, userID, projectID uuid.UUID) (api.ShareReadiness, error) {
	current, err := s.ShareReadiness(ctx, userID, projectID)
	if err != nil {
		return current, err
	}
	if !current.PlanReady {
		return current, errManualNotReady
	}
	if current.Ready {
		return current, nil
	}
	if err := s.preflight(ctx, userID, ai.Medium); err != nil {
		return current, err
	}
	var out api.ShareReadiness
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			return missing(err, errProject)
		}
		tasks, err := q.ListShareContent(ctx, sqlc.ListShareContentParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		for _, task := range tasks {
			if task.TeamTaskID.Valid {
				continue
			}
			if task.Kind == "lesson" {
				err = s.startLesson(ctx, tx, q, userID, task.TaskID)
			} else if exerciseState(task.ExerciseStatus) != "generating" {
				err = s.startExercise(ctx, tx, q, userID, task.TaskID)
			}
			if err != nil {
				return err
			}
		}
		out, err = ShareReadiness(ctx, q, userID, projectID)
		return err
	})
	return out, err
}

func (s *Service) startLesson(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, userID, taskID uuid.UUID) error {
	task, err := q.LockPlanTask(ctx, sqlc.LockPlanTaskParams{ID: taskID, UserID: userID})
	if err != nil {
		return err
	}
	need, err := s.lessonNeedsGeneration(ctx, q, task)
	if err != nil || !need {
		return err
	}
	task, err = q.BeginLesson(ctx, sqlc.BeginLessonParams{ID: taskID, UserID: userID})
	if err != nil {
		return err
	}
	return s.jobs.EnqueueLesson(ctx, tx, jobs.LessonGenerateArgs{TaskID: taskID, UserID: userID, Generation: task.LessonUpdatedAt})
}

func (s *Service) startExercise(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, userID, taskID uuid.UUID) error {
	row, err := q.BeginTaskCodeExercise(ctx, sqlc.BeginTaskCodeExerciseParams{TaskID: taskID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // already ready, not applicable or pending
	}
	if err != nil {
		return err
	}
	return s.jobs.EnqueuePractice(ctx, tx, jobs.ExerciseGenerateArgs{UserID: row.UserID, ExerciseID: row.ID, AttemptAt: row.AttemptAt})
}
