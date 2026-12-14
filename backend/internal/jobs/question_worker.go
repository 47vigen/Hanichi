package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/reading"
)

type DocQuestionArgs struct {
	QuestionID uuid.UUID `json:"question_id"`
	UserID     uuid.UUID `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (DocQuestionArgs) Kind() string { return "doc_question" }

func (DocQuestionArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

func (i *Inserter) EnqueueDocQuestion(ctx context.Context, tx pgx.Tx, args DocQuestionArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

func DocQuestionTier(mode string) ai.Tier {
	if mode == "simplify" || mode == "translate" {
		return ai.Weak
	}
	return ai.Medium
}

type DocQuestionWorker struct {
	river.WorkerDefaults[DocQuestionArgs]
	Queries *sqlc.Queries
	AI      Completer
}

func (*DocQuestionWorker) Timeout(*river.Job[DocQuestionArgs]) time.Duration { return assessTimeout }

func (w *DocQuestionWorker) Work(ctx context.Context, job *river.Job[DocQuestionArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	a := job.Args
	row, err := w.Queries.StartDocQuestion(ctx, sqlc.StartDocQuestionParams{
		ID: a.QuestionID, UserID: a.UserID, CreatedAt: a.CreatedAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	params := sqlc.FinishDocQuestionParams{ID: row.ID, UserID: row.UserID, AttemptAt: row.AttemptAt}
	source, err := w.questionContext(ctx, row)
	if errors.Is(err, pgx.ErrNoRows) && !row.TaskID.Valid && !row.TranslationLang.Valid {
		return nil // The document and its question were deleted.
	}
	var message string
	if errors.Is(err, pgx.ErrNoRows) {
		if row.TranslationLang.Valid {
			message = "ترجمهٔ سند آماده نیست؛ دوباره تلاش کنید."
		} else {
			message = "درس آماده نیست؛ دوباره تلاش کنید."
		}
	} else if err != nil {
		if job.Attempt < job.MaxAttempts || errors.Is(ctx.Err(), context.Canceled) {
			return err
		}
		message = "خواندن متن ناموفق بود؛ دوباره تلاش کنید."
	} else {
		answer, err := w.answer(ctx, row, source)
		if errors.Is(ctx.Err(), context.Canceled) {
			return ctx.Err()
		}
		if err == nil {
			params.Status, params.Answer = "ready", textVal(answer)
			return w.Queries.FinishDocQuestion(ctx, params)
		}
		if parked := ParkForAgent(err); parked != nil {
			return parked
		}
		message = questionFailure(err)
	}

	params.Status, params.Error = "failed", textVal(message)
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return w.Queries.FinishDocQuestion(saveCtx, params)
}

func (w *DocQuestionWorker) questionContext(ctx context.Context, row sqlc.DocQuestion) (sqlc.GetDocQuestionContextRow, error) {
	if row.TaskID.Valid {
		lesson, err := w.Queries.GetTaskQuestionContext(ctx, sqlc.GetTaskQuestionContextParams{
			ID: uuid.UUID(row.TaskID.Bytes), UserID: row.UserID,
		})
		return sqlc.GetDocQuestionContextRow(lesson), err
	}
	return w.Queries.GetDocQuestionContext(ctx, sqlc.GetDocQuestionContextParams{
		ID: uuid.UUID(row.DocumentID.Bytes), UserID: row.UserID, TranslationLang: row.TranslationLang,
	})
}

func (w *DocQuestionWorker) answer(ctx context.Context, row sqlc.DocQuestion, source sqlc.GetDocQuestionContextRow) (string, error) {
	var assessment resultJSON
	if source.AssessmentResult != nil {
		if err := json.Unmarshal(source.AssessmentResult, &assessment); err != nil {
			return "", err
		}
	}
	passage := reading.Passage{
		Exact: row.Exact.String, Prefix: row.Prefix.String, Suffix: row.Suffix.String,
		Start: row.StartOffset.Int64, End: row.EndOffset.Int64,
	}
	input := reading.QuestionInput{
		Title: source.Title, StepTitle: source.StepTitle, Goal: source.Goal, Known: source.KnownTopics, Level: assessment.Level,
		Passage: passage.Exact, Context: reading.Context(source.Content, passage), Question: row.Question.String,
	}
	if row.Mode == "translate" {
		input.TargetLang = strings.TrimSpace(row.TargetLang.String)
		if input.TargetLang == "" {
			input.TargetLang = "fa"
		}
	}

	tier := DocQuestionTier(row.Mode)
	req := ai.Request{Title: "پاسخ به پرسش متن", ProjectID: row.ProjectID, System: reading.QuestionSystem, User: reading.Prompt(row.Mode, input), MaxTokens: reading.QuestionTokens}
	for range 2 {
		callCtx, cancel := context.WithTimeout(ctx, ai.JSONCallTimeout)
		res, err := w.AI.Complete(callCtx, row.UserID, tier, req)
		cancel()
		if err != nil {
			return "", err
		}
		if res.Truncated {
			req.MaxTokens *= 2
			continue
		}
		if answer := strings.TrimSpace(res.Text); answer != "" {
			return answer, nil
		}
		return "", &ai.InvalidOutputError{Reason: "the answer was empty"}
	}
	return "", &ai.InvalidOutputError{Reason: "the answer was cut off at the token limit"}
}

func questionFailure(err error) string {
	var invalid *ai.InvalidOutputError
	switch {
	case errors.Is(err, ai.ErrNotConfigured):
		return "برای مدل این درخواست هنوز کلیدی تنظیم نشده است؛ کلید API خودتان را وارد کنید."
	case errors.Is(err, ai.ErrQuotaExceeded):
		return "سهمیهٔ رایگان امروز تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید."
	case errors.As(err, &invalid):
		return "مدل پاسخ قابل‌استفاده‌ای نداد؛ دوباره تلاش کنید."
	default:
		return ai.Classify(err).Message
	}
}
