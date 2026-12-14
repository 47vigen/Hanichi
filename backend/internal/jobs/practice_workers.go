package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/practice"
)

type CardGenerateArgs struct {
	UserID  uuid.UUID `json:"user_id"`
	BatchID uuid.UUID `json:"batch_id"`
}

func (CardGenerateArgs) Kind() string                 { return "card_generate" }
func (CardGenerateArgs) InsertOpts() river.InsertOpts { return practiceJobOpts }

type QuizGenerateArgs struct {
	UserID       uuid.UUID `json:"user_id"`
	QuizID       uuid.UUID `json:"quiz_id"`
	GenerationID uuid.UUID `json:"generation_id"`
}

func (QuizGenerateArgs) Kind() string                 { return "quiz_generate" }
func (QuizGenerateArgs) InsertOpts() river.InsertOpts { return practiceJobOpts }

type QuizGradeArgs struct {
	UserID uuid.UUID `json:"user_id"`
	ItemID uuid.UUID `json:"item_id"`
}

func (QuizGradeArgs) Kind() string                 { return "quiz_grade" }
func (QuizGradeArgs) InsertOpts() river.InsertOpts { return practiceJobOpts }

var practiceJobOpts = river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}

func (i *Inserter) EnqueuePractice(ctx context.Context, tx pgx.Tx, args river.JobArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

type PracticeRunner struct {
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
	AI      ai.Completer
}

type CardGenerateWorker struct {
	river.WorkerDefaults[CardGenerateArgs]
	R *PracticeRunner
}

func (*CardGenerateWorker) Timeout(*river.Job[CardGenerateArgs]) time.Duration { return assessTimeout }

func (w *CardGenerateWorker) Work(ctx context.Context, job *river.Job[CardGenerateArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, a := w.R, job.Args
	row, err := r.Queries.GetCardBatch(ctx, sqlc.GetCardBatchParams{ID: a.BatchID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.Status != "pending") {
		return nil
	}
	if err != nil {
		return err
	}
	fail := func(ctx context.Context, message string) error {
		_, err := r.Queries.FinishCardBatch(ctx, sqlc.FinishCardBatchParams{
			ID: row.ID, UserID: row.UserID, Status: "failed", Error: practice.DBText(message),
		})
		return err
	}
	var input api.CardGenerateInput
	if err := json.Unmarshal(row.Input, &input); err != nil {
		return fail(ctx, "منبع ساخت کارت معتبر نیست.")
	}
	source, err := practice.LoadCardMaterial(ctx, r.Queries, row.UserID, row.ProjectID, input)
	var invalid practice.InvalidInput
	if errors.Is(err, pgx.ErrNoRows) || errors.As(err, &invalid) {
		return fail(ctx, "متن منبع دیگر آماده نیست؛ دوباره آن را انتخاب کنید.")
	}
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, false, fail)
	}
	cards, err := practice.GenerateCards(ctx, r.AI, row, source)
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, true, fail)
	}
	err = pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		q := r.Queries.WithTx(tx)
		changed, err := q.FinishCardBatch(ctx, sqlc.FinishCardBatchParams{
			ID: row.ID, UserID: row.UserID, Status: "ready",
		})
		if err != nil || changed == 0 {
			return err
		}
		for _, card := range cards {
			if _, err := q.InsertCard(ctx, card); err != nil {
				return err
			}
		}
		return nil
	})
	return finishPracticeJob(ctx, job.JobRow, err, false, fail)
}

type QuizGenerateWorker struct {
	river.WorkerDefaults[QuizGenerateArgs]
	R *PracticeRunner
}

func (*QuizGenerateWorker) Timeout(*river.Job[QuizGenerateArgs]) time.Duration { return assessTimeout }

func (w *QuizGenerateWorker) Work(ctx context.Context, job *river.Job[QuizGenerateArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, a := w.R, job.Args
	row, err := r.Queries.GetPracticeQuiz(ctx, sqlc.GetPracticeQuizParams{ID: a.QuizID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (row.Status != "pending" || row.GenerationID != a.GenerationID)) {
		return nil
	}
	if err != nil {
		return err
	}
	fail := func(ctx context.Context, message string) error {
		_, err := r.Queries.FinishQuizGeneration(ctx, sqlc.FinishQuizGenerationParams{
			ID: row.ID, UserID: row.UserID, GenerationID: a.GenerationID, Status: "failed", Error: practice.DBText(message),
		})
		return err
	}
	material, err := practice.LoadQuizMaterial(ctx, r.Queries, row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, false, fail)
	}
	items, err := practice.GenerateQuiz(ctx, r.AI, row, material)
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, true, fail)
	}
	err = pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		q := r.Queries.WithTx(tx)
		changed, err := q.FinishQuizGeneration(ctx, sqlc.FinishQuizGenerationParams{
			ID: row.ID, UserID: row.UserID, GenerationID: a.GenerationID, Status: "ready",
		})
		if err != nil || changed == 0 {
			return err
		}
		for _, item := range items {
			if err := q.InsertPracticeQuizItem(ctx, item); err != nil {
				return err
			}
		}
		return nil
	})
	return finishPracticeJob(ctx, job.JobRow, err, false, fail)
}

type QuizGradeWorker struct {
	river.WorkerDefaults[QuizGradeArgs]
	R *PracticeRunner
}

func (*QuizGradeWorker) Timeout(*river.Job[QuizGradeArgs]) time.Duration { return assessTimeout }

func (w *QuizGradeWorker) Work(ctx context.Context, job *river.Job[QuizGradeArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, a := w.R, job.Args
	row, err := r.Queries.GetPracticeQuizItem(ctx, sqlc.GetPracticeQuizItemParams{ID: a.ItemID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (row.GradingStatus != "pending" || row.Kind != "short")) {
		return nil
	}
	if err != nil {
		return err
	}
	fail := func(ctx context.Context, message string) error {
		_, err := r.Queries.GradePracticeQuizItem(ctx, sqlc.GradePracticeQuizItemParams{
			ID: row.ID, UserID: row.UserID, GradingStatus: "failed", Feedback: practice.DBText(message),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	grade, err := practice.GradeShort(ctx, r.AI, row)
	if err != nil {
		return finishPracticeJob(ctx, job.JobRow, err, true, fail)
	}
	err = pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		q := r.Queries.WithTx(tx)
		current, err := q.LockPracticeQuizForItem(ctx, sqlc.LockPracticeQuizForItemParams{ID: a.ItemID, UserID: a.UserID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && current.Quiz.Status != "ready") {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = practice.SaveGrade(ctx, q, current.Quiz, row, grade)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return finishPracticeJob(ctx, job.JobRow, err, false, fail)
}

// finishPracticeJob retries transient failures with sanitized provider errors.
// A terminal failure is saved even when the worker's deadline has expired.
func finishPracticeJob(ctx context.Context, job *rivertype.JobRow, err error, modelCall bool, fail func(context.Context, string) error) error {
	if parked := ParkForAgent(err); parked != nil {
		return parked
	}
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return ctx.Err()
	}
	message := "ذخیره یا خواندن تمرین ناموفق بود؛ دوباره تلاش کنید."
	if modelCall {
		message = questionFailure(err)
		failure := ai.Classify(err)
		if failure.Kind == ai.FailNetwork || failure.Kind == ai.FailTimeout || failure.Status >= 500 {
			var invalid *ai.InvalidOutputError
			if !errors.As(err, &invalid) && !errors.Is(err, ai.ErrNotConfigured) &&
				!errors.Is(err, ai.ErrQuotaExceeded) && job.Attempt < job.MaxAttempts {
				return failure
			}
		}
	} else if job.Attempt < job.MaxAttempts {
		return err
	}
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return fail(saveCtx, message)
}
