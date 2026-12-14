package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/practice"
)

type ExerciseGenerateArgs struct {
	UserID     uuid.UUID `json:"user_id"`
	ExerciseID uuid.UUID `json:"exercise_id"`
	AttemptAt  time.Time `json:"attempt_at"`
}

func (ExerciseGenerateArgs) Kind() string                 { return "exercise_generate" }
func (ExerciseGenerateArgs) InsertOpts() river.InsertOpts { return practiceJobOpts }

type CodeReviewArgs struct {
	UserID       uuid.UUID `json:"user_id"`
	SubmissionID uuid.UUID `json:"submission_id"`
}

func (CodeReviewArgs) Kind() string                 { return "code_review" }
func (CodeReviewArgs) InsertOpts() river.InsertOpts { return practiceJobOpts }

type ExerciseGenerateWorker struct {
	river.WorkerDefaults[ExerciseGenerateArgs]
	R *PracticeRunner
}

func (*ExerciseGenerateWorker) Timeout(*river.Job[ExerciseGenerateArgs]) time.Duration {
	return assessTimeout
}

func (w *ExerciseGenerateWorker) Work(ctx context.Context, job *river.Job[ExerciseGenerateArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, args := w.R, job.Args
	row, err := r.Queries.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: args.ExerciseID, UserID: args.UserID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (row.Status != "pending" || !row.AttemptAt.Equal(args.AttemptAt))) {
		return nil
	}
	fail := func(ctx context.Context, message string) error {
		return r.Queries.FinishCodeExercise(ctx, sqlc.FinishCodeExerciseParams{
			ID: args.ExerciseID, UserID: args.UserID, AttemptAt: args.AttemptAt, Status: "failed",
			Tests: []byte("[]"), Hints: []byte("[]"), Error: practice.DBText(message),
		})
	}
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, false, fail)
	}
	material, err := practice.LoadExerciseMaterial(ctx, r.Queries, row)
	if errors.Is(err, pgx.ErrNoRows) {
		return fail(ctx, "منبع ساخت تمرین دیگر در دسترس نیست.")
	}
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, false, fail)
	}
	finish, err := practice.GenerateExercise(ctx, r.AI, row, material)
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, true, fail)
	}
	return finishPracticeJob(ctx, job.JobRow, r.Queries.FinishCodeExercise(ctx, finish), false, fail)
}

type CodeReviewWorker struct {
	river.WorkerDefaults[CodeReviewArgs]
	R *PracticeRunner
}

func (*CodeReviewWorker) Timeout(*river.Job[CodeReviewArgs]) time.Duration {
	return assessTimeout
}

func (w *CodeReviewWorker) Work(ctx context.Context, job *river.Job[CodeReviewArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, args := w.R, job.Args
	row, err := r.Queries.GetCodeSubmission(ctx, sqlc.GetCodeSubmissionParams{ID: args.SubmissionID, UserID: args.UserID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.Status != "pending") {
		return nil
	}
	fail := func(ctx context.Context, message string) error {
		_, err := r.Queries.FinishCodeSubmission(ctx, sqlc.FinishCodeSubmissionParams{
			ID: args.SubmissionID, UserID: args.UserID, Status: "failed", Error: practice.DBText(message),
		})
		return err
	}
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, false, fail)
	}
	exercise, err := r.Queries.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: row.ExerciseID, UserID: row.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, false, fail)
	}
	review, err := practice.ReviewCode(ctx, r.AI, exercise, row)
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, true, fail)
	}
	err = pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		q := r.Queries.WithTx(tx)
		// Lock the parent first to serialize flashcard creation and concurrent exercise deletion.
		_, err := q.LockCodeExercise(ctx, sqlc.LockCodeExerciseParams{ID: exercise.ID, UserID: row.UserID})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		changed, err := q.FinishCodeSubmission(ctx, sqlc.FinishCodeSubmissionParams{
			ID: row.ID, UserID: row.UserID, Status: "ready",
			Score: pgtype.Float8{Float64: *review.Score, Valid: true}, Review: practice.DBText(review.Review),
		})
		if err != nil || changed == 0 || *review.Score >= 0.6 {
			return err
		}
		claimed, err := q.ClaimExerciseCardDay(ctx, sqlc.ClaimExerciseCardDayParams{ID: exercise.ID, UserID: row.UserID})
		if err != nil || claimed == 0 {
			return err
		}
		_, err = q.InsertCard(ctx, practice.CodeReviewCard(exercise, review))
		return err
	})
	return finishPracticeJob(ctx, job.JobRow, err, false, fail)
}
