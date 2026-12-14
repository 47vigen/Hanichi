package practice

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/practice"
)

const wrongTaskKind = practice.InvalidInput("فقط برای فعالیت‌های تمرینی می‌توانید تمرین کدنویسی بسازید.")

// errGroupPending: a member's copy of a group task never generates its own exercise; the group's creator does.
var errGroupPending = errors.New("group exercise pending")

const exerciseNotReady = practice.InvalidInput("تمرین کدنویسی هنوز آماده نیست.")

func exerciseWithLatest(ctx context.Context, q *sqlc.Queries, row sqlc.CodeExercise) (api.CodeExercise, error) {
	out, err := practice.Exercise(row)
	if err != nil {
		return out, err
	}
	if out.Status != api.ExerciseStatusReady {
		return out, nil
	}
	submission, err := q.GetLatestCodeSubmission(ctx, sqlc.GetLatestCodeSubmissionParams{ExerciseID: row.ID, UserID: row.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	latest, err := practice.Submission(submission)
	out.LatestSubmission = &latest
	return out, err
}

func (s *Service) TaskExercise(ctx context.Context, userID, taskID uuid.UUID) (api.CodeExercise, error) {
	var out api.CodeExercise
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		task, err := q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: userID})
		if err != nil {
			return err
		}
		if task.PlanTask.Kind != "exercise" {
			return wrongTaskKind
		}
		row, err := q.GetTaskCodeExercise(ctx, sqlc.GetTaskCodeExerciseParams{TaskID: practice.DBUUID(&taskID), UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			out = api.CodeExercise{ProjectId: task.ProjectID, TaskId: &taskID, Status: api.ExerciseStatusNone}
			return nil
		}
		if err != nil {
			return err
		}
		out, err = exerciseWithLatest(ctx, q, row)
		return err
	})
	return out, err
}

func canStartExercise(status api.ExerciseStatus) bool {
	return status == api.ExerciseStatusNone || status == api.ExerciseStatusFailed
}

func (s *Service) GenerateTaskExercise(ctx context.Context, userID, taskID uuid.UUID) (api.CodeExercise, error) {
	current, err := s.TaskExercise(ctx, userID, taskID)
	if err != nil || !canStartExercise(current.Status) {
		return current, err
	}
	link, err := s.q.GetTaskGroupLink(ctx, sqlc.GetTaskGroupLinkParams{ID: taskID, UserID: userID})
	if err != nil {
		return api.CodeExercise{}, err
	}
	if link {
		return api.CodeExercise{}, errGroupPending
	}
	if err := s.ai.Preflight(ctx, userID, ai.Medium); err != nil {
		existing, readErr := s.TaskExercise(ctx, userID, taskID)
		if readErr != nil || !canStartExercise(existing.Status) {
			return existing, readErr
		}
		return api.CodeExercise{}, err
	}
	var row sqlc.CodeExercise
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, err = s.q.WithTx(tx).BeginTaskCodeExercise(ctx, sqlc.BeginTaskCodeExerciseParams{TaskID: taskID, UserID: userID})
		if err != nil {
			return err
		}
		return s.enqueueExercise(ctx, tx, row)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return s.TaskExercise(ctx, userID, taskID)
	}
	if err != nil {
		return api.CodeExercise{}, err
	}
	return practice.Exercise(row)
}

func (s *Service) enqueueExercise(ctx context.Context, tx pgx.Tx, row sqlc.CodeExercise) error {
	return s.jobs.EnqueuePractice(ctx, tx, jobs.ExerciseGenerateArgs{UserID: row.UserID, ExerciseID: row.ID, AttemptAt: row.AttemptAt})
}

func (s *Service) CreateExercise(ctx context.Context, userID, projectID uuid.UUID, in api.ExerciseCreate) (api.CodeExercise, error) {
	if err := checkProject(ctx, s.q, userID, projectID); err != nil {
		return api.CodeExercise{}, err
	}
	if err := practice.ValidateExerciseCreate(in); err != nil {
		return api.CodeExercise{}, err
	}
	if in.ConceptKeys != nil && len(*in.ConceptKeys) > 0 {
		if err := practice.CheckExerciseConcepts(ctx, s.q, userID, projectID, *in.ConceptKeys); err != nil {
			return api.CodeExercise{}, err
		}
	}
	if err := s.ai.Preflight(ctx, userID, ai.Medium); err != nil {
		return api.CodeExercise{}, err
	}
	input, err := json.Marshal(in)
	if err != nil {
		return api.CodeExercise{}, err
	}
	var row sqlc.CodeExercise
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, err = s.q.WithTx(tx).InsertCodeExercise(ctx, sqlc.InsertCodeExerciseParams{UserID: userID, ProjectID: projectID, Input: input})
		if err != nil {
			return err
		}
		return s.enqueueExercise(ctx, tx, row)
	})
	if err != nil {
		return api.CodeExercise{}, err
	}
	return practice.Exercise(row)
}

func (s *Service) ListExercises(ctx context.Context, userID, projectID uuid.UUID) ([]api.CodeExercise, error) {
	out := []api.CodeExercise{}
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if err := checkProject(ctx, q, userID, projectID); err != nil {
			return err
		}
		rows, err := q.ListCodeExercises(ctx, sqlc.ListCodeExercisesParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		for _, row := range rows {
			exercise, err := practice.Exercise(row)
			if err != nil {
				return err
			}
			out = append(out, exercise)
		}
		return nil
	})
	return out, err
}

func (s *Service) Exercise(ctx context.Context, userID, id uuid.UUID) (api.CodeExercise, error) {
	var out api.CodeExercise
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		out, err = exerciseWithLatest(ctx, q, row)
		return err
	})
	return out, err
}

func (s *Service) RevealSolution(ctx context.Context, userID, id uuid.UUID) (api.CodeExercise, error) {
	var out api.CodeExercise
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.LockCodeExercise(ctx, sqlc.LockCodeExerciseParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		if row.Status != "ready" {
			return exerciseNotReady
		}
		row, err = q.RevealCodeExercise(ctx, sqlc.RevealCodeExerciseParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		out, err = exerciseWithLatest(ctx, q, row)
		return err
	})
	return out, err
}

func (s *Service) DeleteExercise(ctx context.Context, userID, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.LockCodeExercise(ctx, sqlc.LockCodeExerciseParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		if row.TaskID.Valid {
			return practice.InvalidInput("تمرین وابسته به فعالیت قابل حذف نیست.")
		}
		return q.DeleteStandaloneCodeExercise(ctx, sqlc.DeleteStandaloneCodeExerciseParams{ID: id, UserID: userID})
	})
}

func (s *Service) SubmitCode(ctx context.Context, userID, id uuid.UUID, in api.SubmissionCreate) (api.CodeSubmission, error) {
	exercise, err := s.q.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: id, UserID: userID})
	if err != nil {
		return api.CodeSubmission{}, err
	}
	if exercise.Status != "ready" {
		return api.CodeSubmission{}, exerciseNotReady
	}
	if err := practice.ValidateSubmission(in); err != nil {
		return api.CodeSubmission{}, err
	}
	if string(in.Language) != exercise.Language.String {
		return api.CodeSubmission{}, practice.InvalidInput("زبان کد باید با زبان تمرین یکسان باشد.")
	}
	if err := s.ai.Preflight(ctx, userID, ai.Strong); err != nil {
		return api.CodeSubmission{}, err
	}
	run, err := json.Marshal(in.Run)
	if err != nil {
		return api.CodeSubmission{}, err
	}
	var row sqlc.CodeSubmission
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, err = s.q.WithTx(tx).InsertCodeSubmission(ctx, sqlc.InsertCodeSubmissionParams{
			UserID: userID, ExerciseID: id, Code: in.Code, Language: exercise.Language, Run: run,
		})
		if err != nil {
			return err
		}
		return s.jobs.EnqueuePractice(ctx, tx, jobs.CodeReviewArgs{UserID: userID, SubmissionID: row.ID})
	})
	if err != nil {
		return api.CodeSubmission{}, err
	}
	return practice.Submission(row)
}

func (s *Service) ListSubmissions(ctx context.Context, userID, id uuid.UUID) ([]api.CodeSubmission, error) {
	out := []api.CodeSubmission{}
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if _, err := q.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: id, UserID: userID}); err != nil {
			return err
		}
		rows, err := q.ListCodeSubmissions(ctx, sqlc.ListCodeSubmissionsParams{ExerciseID: id, UserID: userID})
		if err != nil {
			return err
		}
		for _, row := range rows {
			submission, err := practice.Submission(row)
			if err != nil {
				return err
			}
			out = append(out, submission)
		}
		return nil
	})
	return out, err
}

func (s *Service) Submission(ctx context.Context, userID, id uuid.UUID) (api.CodeSubmission, error) {
	row, err := s.q.GetCodeSubmission(ctx, sqlc.GetCodeSubmissionParams{ID: id, UserID: userID})
	if err != nil {
		return api.CodeSubmission{}, err
	}
	return practice.Submission(row)
}
