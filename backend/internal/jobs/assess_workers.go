package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/assess"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

// The stages of the level test, as stored in assessments.status / failed_stage.
const (
	StageMapping     = "mapping"
	StageQuestioning = "questioning"
	StageGrading     = "grading"
)

// The mapping prompt reads the first chunks of every document: a few, cut short.
const (
	mapExcerptChunks = 3
	mapExcerptChars  = 1200
)

// assessTimeout covers two model calls (answer plus one repair) with room for the database.
const assessTimeout = 2*ai.JSONCallTimeout + 2*time.Minute

type AssessMapArgs struct {
	AssessmentID uuid.UUID `json:"assessment_id"`
	UserID       uuid.UUID `json:"user_id"`
}

func (AssessMapArgs) Kind() string { return "assess_map" }
func (AssessMapArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

type AssessQuestionsArgs struct {
	AssessmentID uuid.UUID `json:"assessment_id"`
	UserID       uuid.UUID `json:"user_id"`
}

func (AssessQuestionsArgs) Kind() string { return "assess_questions" }
func (AssessQuestionsArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

type AssessGradeArgs struct {
	AssessmentID uuid.UUID `json:"assessment_id"`
	UserID       uuid.UUID `json:"user_id"`
}

func (AssessGradeArgs) Kind() string { return "assess_grade" }
func (AssessGradeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

// AssessRunner holds what the three stage workers share.
//
// A stage job does nothing unless its assessment still exists and is in the status the stage
// expects (a restart replaces the row, a retry or double enqueue finds it moved on). An AI
// problem (no key, quota, bad key, timeout, unusable answer) is recorded on the assessment
// as status=failed with a Persian message and the job completes; only database errors are
// returned, so River retries them.
type AssessRunner struct {
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
	AI      Completer
	Log     *slog.Logger
	// NewRand seeds the option shuffle; nil means a fresh random source.
	NewRand func() *rand.Rand
}

func (r *AssessRunner) rng() *rand.Rand {
	if r.NewRand != nil {
		return r.NewRand()
	}
	return rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), rand.Uint64()))
}

type stageJob struct {
	assessmentID, userID     uuid.UUID
	attempt, maxAttempts     int
	stage, expected, failMsg string
}

// commitFn writes a stage's result inside a transaction in which the assessment is locked
// and still in the expected status.
type commitFn func(ctx context.Context, q *sqlc.Queries) error

// run executes one stage: precheck, model work (outside any transaction), then commit.
func (r *AssessRunner) run(ctx context.Context, j stageJob, work func(ctx context.Context, asm sqlc.Assessment) (commitFn, error)) error {
	asm, err := r.Queries.GetAssessment(ctx, sqlc.GetAssessmentParams{ID: j.assessmentID, UserID: j.userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // restarted or deleted while queued
	}
	if err != nil {
		return err
	}
	if asm.Status != j.expected {
		return nil // stale job
	}

	start := time.Now()
	commit, err := work(ctx, asm)
	if err != nil {
		return r.handle(ctx, j, err)
	}
	if err := r.commit(ctx, j, commit); err != nil {
		return err
	}
	r.Log.Info("assessment stage done", "assessment_id", j.assessmentID, "stage", j.stage, "duration_ms", time.Since(start).Milliseconds())
	return nil
}

func (r *AssessRunner) commit(ctx context.Context, j stageJob, commit commitFn) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	q := r.Queries.WithTx(tx)
	asm, err := q.LockAssessment(ctx, sqlc.LockAssessmentParams{ID: j.assessmentID, UserID: j.userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if asm.Status != j.expected {
		return nil // restarted or moved on while the model was thinking
	}
	if err := commit(ctx, q); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// handle decides what a failed stage means.
func (r *AssessRunner) handle(ctx context.Context, j stageJob, err error) error {
	if parked := ParkForAgent(err); parked != nil {
		return parked
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return ctx.Err() // shutting down: River runs the job again
	}
	if msg, kind, ok := assessFailureMessage(err); ok {
		r.markFailed(j, msg)
		attrs := []any{"assessment_id", j.assessmentID, "stage", j.stage, "cause", kind}
		// The validation reason is a short structural description (no prompt or learner text); it is what
		// makes a bad model answer debuggable.
		var inv *ai.InvalidOutputError
		if errors.As(err, &inv) {
			attrs = append(attrs, "reason", truncate(inv.Reason, 300))
		}
		r.Log.Warn("assessment stage failed", attrs...)
		return nil
	}
	if j.attempt >= j.maxAttempts {
		r.markFailed(j, "ساخت آزمون سطح‌سنجی ناموفق بود؛ دوباره تلاش کنید.")
	}
	return err
}

func (r *AssessRunner) markFailed(j stageJob, msg string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := r.Queries.FailAssessment(ctx, sqlc.FailAssessmentParams{
		ID: j.assessmentID, UserID: j.userID, Expected: j.expected, Stage: j.stage, Error: msg,
	}); err != nil {
		r.Log.Error("mark assessment failed", "assessment_id", j.assessmentID, "err", err)
	}
}

// assessFailureMessage maps an AI-side error to the Persian text shown to the learner, and a
// short cause label for the log (never the provider's text).
func assessFailureMessage(err error) (msg, kind string, ok bool) {
	var f *ai.Failure
	var inv *ai.InvalidOutputError
	switch {
	case errors.Is(err, ai.ErrNotConfigured):
		return "برای مدل قوی هنوز کلیدی تنظیم نشده است؛ در تنظیمات هوش مصنوعی کلید API خودتان را وارد کنید.", "not_configured", true
	case errors.Is(err, ai.ErrQuotaExceeded):
		return "سهمیه‌ی رایگان امروز برای مدل قوی تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید.", "quota_exceeded", true
	case errors.As(err, &f):
		return f.Message, string(f.Kind), true
	case errors.As(err, &inv):
		return "مدل پاسخ قابل‌استفاده‌ای نداد؛ دوباره تلاش کنید.", "invalid_output", true
	case errors.Is(err, context.DeadlineExceeded):
		return ai.Classify(err).Message, string(ai.FailTimeout), true
	}
	return "", "", false
}

func textVal(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// ---------------------------------------------------------------- mapping

type AssessMapWorker struct {
	river.WorkerDefaults[AssessMapArgs]
	R *AssessRunner
}

func (w *AssessMapWorker) Timeout(*river.Job[AssessMapArgs]) time.Duration { return assessTimeout }

func (w *AssessMapWorker) Work(ctx context.Context, job *river.Job[AssessMapArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	a := job.Args
	j := stageJob{assessmentID: a.AssessmentID, userID: a.UserID, attempt: job.Attempt, maxAttempts: job.MaxAttempts,
		stage: StageMapping, expected: StageMapping}
	r := w.R
	return r.run(ctx, j, func(ctx context.Context, asm sqlc.Assessment) (commitFn, error) {
		goal, err := r.Queries.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: asm.ProjectID, UserID: a.UserID})
		if err != nil {
			return nil, err
		}
		prof, err := r.profile(ctx, a.UserID)
		if err != nil {
			return nil, err
		}
		rows, err := r.Queries.ListDocumentOutlines(ctx, sqlc.ListDocumentOutlinesParams{
			ProjectID: asm.ProjectID, UserID: a.UserID, MaxExcerptChunks: mapExcerptChunks, ExcerptChars: mapExcerptChars,
		})
		if err != nil {
			return nil, err
		}
		sources := assess.SampleSources(outlineRows(rows), assess.SourceBudget)

		out, err := ai.CompleteJSON(ctx, r.AI, a.UserID, ai.Strong, ai.Request{
			Kind: "assessment", Title: "نقشهٔ مفاهیم برای سطح‌سنجی", ProjectID: asm.ProjectID, System: assess.MapSystem, User: assess.MapPrompt(goal.Goal, prof, sources), JSON: assess.MapSchema,
		}, assess.CheckMap)
		if err != nil {
			return nil, err
		}
		concepts := out.Build(len(prof.Known) > 0)

		ids := make([]uuid.UUID, len(concepts))
		for i := range ids {
			ids[i] = uuid.New()
		}
		return func(ctx context.Context, q *sqlc.Queries) error {
			// Idempotent: a retried job replaces what an earlier attempt wrote.
			if err := q.DeleteAssessmentConcepts(ctx, sqlc.DeleteAssessmentConceptsParams{AssessmentID: asm.ID, UserID: a.UserID}); err != nil {
				return err
			}
			for i, c := range concepts {
				prereqs := make([]uuid.UUID, len(c.Prereqs))
				for k, p := range c.Prereqs {
					prereqs[k] = ids[p]
				}
				if err := q.InsertAssessmentConcept(ctx, sqlc.InsertAssessmentConceptParams{
					ID: ids[i], AssessmentID: asm.ID, UserID: a.UserID, Position: int32(i + 1),
					Title: c.Title, Summary: c.Summary, Analogy: textVal(c.Analogy), PrerequisiteIds: prereqs,
				}); err != nil {
					return err
				}
			}
			return advance(ctx, q, asm.ID, a.UserID, StageMapping, "self_check")
		}, nil
	})
}

func (r *AssessRunner) profile(ctx context.Context, userID uuid.UUID) (assess.Profile, error) {
	p, err := r.Queries.GetLearnerProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return assess.Profile{}, nil
	}
	if err != nil {
		return assess.Profile{}, err
	}
	return assess.Profile{
		Known: p.KnownTopics, Seriousness: p.Seriousness, DailyMinutes: int(p.DailyMinutes),
		StudyHabit: p.StudyHabit, Structure: p.Structure, Methods: p.Methods, Present: true,
	}, nil
}

func outlineRows(rows []sqlc.ListDocumentOutlinesRow) []assess.OutlineRow {
	out := make([]assess.OutlineRow, len(rows))
	for i, r := range rows {
		o := assess.OutlineRow{DocumentID: r.DocumentID, Title: r.DocumentTitle, Heading: r.HeadingPath.String, Excerpt: r.Excerpt}
		if r.Ord.Valid {
			ord := r.Ord.Int32
			o.Ord = &ord
		}
		out[i] = o
	}
	return out
}

// advance moves the assessment on; zero rows means it changed under us, which cannot
// happen while the row is locked, so it is reported as an error and rolled back.
func advance(ctx context.Context, q *sqlc.Queries, id, userID uuid.UUID, from, to string) error {
	n, err := q.AdvanceAssessment(ctx, sqlc.AdvanceAssessmentParams{ID: id, UserID: userID, Next: to, Expected: from})
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("assessment changed during commit")
	}
	return nil
}

// ---------------------------------------------------------------- questions

type AssessQuestionsWorker struct {
	river.WorkerDefaults[AssessQuestionsArgs]
	R *AssessRunner
}

func (w *AssessQuestionsWorker) Timeout(*river.Job[AssessQuestionsArgs]) time.Duration {
	return assessTimeout
}

func (w *AssessQuestionsWorker) Work(ctx context.Context, job *river.Job[AssessQuestionsArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	a := job.Args
	j := stageJob{assessmentID: a.AssessmentID, userID: a.UserID, attempt: job.Attempt, maxAttempts: job.MaxAttempts,
		stage: StageQuestioning, expected: StageQuestioning}
	r := w.R
	return r.run(ctx, j, func(ctx context.Context, asm sqlc.Assessment) (commitFn, error) {
		goal, err := r.Queries.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: asm.ProjectID, UserID: a.UserID})
		if err != nil {
			return nil, err
		}
		rows, err := r.Queries.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: asm.ID, UserID: a.UserID})
		if err != nil {
			return nil, err
		}
		cs := make([]assess.RatedConcept, len(rows))
		for i, c := range rows {
			rating := c.SelfRating.String
			if !c.SelfRating.Valid {
				rating = assess.RatingSome
			}
			cs[i] = assess.RatedConcept{Title: c.Title, Summary: c.Summary, Rating: rating}
		}

		rng := r.rng()
		var qs []assess.Question
		_, err = ai.CompleteJSON(ctx, r.AI, a.UserID, ai.Strong, ai.Request{
			Kind: "assessment", Title: "پرسش‌های سطح‌سنجی", ProjectID: asm.ProjectID, System: assess.QuestionsSystem, User: assess.QuestionsPrompt(goal.Goal, cs), JSON: assess.QuestionsSchema,
		}, func(o *assess.QuestionsOutput) error {
			if err := assess.CheckQuestions(o, cs); err != nil {
				return err
			}
			var err error
			qs, err = o.Build(cs, rng)
			return err
		})
		if err != nil {
			return nil, err
		}

		return func(ctx context.Context, q *sqlc.Queries) error {
			if err := q.DeleteAssessmentQuestions(ctx, sqlc.DeleteAssessmentQuestionsParams{AssessmentID: asm.ID, UserID: a.UserID}); err != nil {
				return err
			}
			for i, x := range qs {
				arg := sqlc.InsertAssessmentQuestionParams{
					ID: uuid.New(), AssessmentID: asm.ID, ConceptID: rows[x.Concept].ID, UserID: a.UserID,
					Position: int32(i + 1), Kind: x.Kind, Prompt: x.Prompt, Options: x.Options, Rubric: textVal(x.Rubric),
				}
				if arg.Options == nil {
					arg.Options = []string{}
				}
				if x.Kind == assess.KindSingleChoice {
					arg.CorrectIndex = pgtype.Int4{Int32: int32(x.CorrectIndex), Valid: true}
				}
				if err := q.InsertAssessmentQuestion(ctx, arg); err != nil {
					return err
				}
			}
			return advance(ctx, q, asm.ID, a.UserID, StageQuestioning, "answering")
		}, nil
	})
}

// ---------------------------------------------------------------- grading

type AssessGradeWorker struct {
	river.WorkerDefaults[AssessGradeArgs]
	R *AssessRunner
}

func (w *AssessGradeWorker) Timeout(*river.Job[AssessGradeArgs]) time.Duration { return assessTimeout }

// resultJSON is the stored AssessmentResult.
type resultJSON struct {
	Level          string     `json:"level"`
	Summary        string     `json:"summary"`
	Strengths      []string   `json:"strengths"`
	Gaps           []string   `json:"gaps"`
	StartConceptID *uuid.UUID `json:"startConceptId"`
}

func (w *AssessGradeWorker) Work(ctx context.Context, job *river.Job[AssessGradeArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	a := job.Args
	j := stageJob{assessmentID: a.AssessmentID, userID: a.UserID, attempt: job.Attempt, maxAttempts: job.MaxAttempts,
		stage: StageGrading, expected: StageGrading}
	r := w.R
	return r.run(ctx, j, func(ctx context.Context, asm sqlc.Assessment) (commitFn, error) {
		goal, err := r.Queries.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: asm.ProjectID, UserID: a.UserID})
		if err != nil {
			return nil, err
		}
		concepts, err := r.Queries.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: asm.ID, UserID: a.UserID})
		if err != nil {
			return nil, err
		}
		questions, err := r.Queries.ListAssessmentQuestions(ctx, sqlc.ListAssessmentQuestionsParams{AssessmentID: asm.ID, UserID: a.UserID})
		if err != nil {
			return nil, err
		}

		conceptIdx := make(map[uuid.UUID]int, len(concepts))
		gcs := make([]assess.GradeConcept, len(concepts))
		ratings := make([]string, len(concepts))
		for i, c := range concepts {
			conceptIdx[c.ID] = i
			ratings[i] = c.SelfRating.String
			gcs[i] = assess.GradeConcept{Key: assess.Key(i), Title: c.Title, Rating: c.SelfRating.String}
		}
		gqs := make([]assess.GradeQuestion, len(questions))
		aqs := make([]assess.GradedQuestion, len(questions))
		for i, q := range questions {
			var ans assess.Answer
			if len(q.Answer) == 0 || json.Unmarshal(q.Answer, &ans) != nil {
				ans = assess.Answer{DontKnow: true}
			}
			ci := conceptIdx[q.ConceptID]
			gq := assess.GradeQuestion{
				N: i + 1, Concept: assess.Key(ci), Kind: q.Kind, Prompt: q.Prompt, Options: q.Options,
				Rubric: q.Rubric.String, DontKnow: ans.DontKnow, ChoiceIndex: ans.ChoiceIndex,
			}
			if ans.Text != nil {
				gq.Text = *ans.Text
			}
			aq := assess.GradedQuestion{Concept: ci, Kind: q.Kind, ChoiceIndex: ans.ChoiceIndex, DontKnow: ans.DontKnow}
			if q.Kind == assess.KindSingleChoice {
				aq.CorrectIndex = int(q.CorrectIndex.Int32)
				aq.Score = assess.ServerScore(aq.CorrectIndex, ans.ChoiceIndex, ans.DontKnow)
				gq.CorrectIndex = aq.CorrectIndex
				gq.ServerScore = &aq.Score
			}
			gqs[i], aqs[i] = gq, aq
		}

		out, err := ai.CompleteJSON(ctx, r.AI, a.UserID, ai.Strong, ai.Request{
			Kind: "assessment", Title: "ارزیابی پاسخ‌های سطح‌سنجی", ProjectID: asm.ProjectID, System: assess.GradeSystem, User: assess.GradePrompt(goal.Goal, gcs, gqs), JSON: assess.GradeSchema,
		}, func(o *assess.GradeOutput) error { return assess.CheckGrade(o, aqs, len(concepts)) })
		if err != nil {
			return nil, err
		}
		g := out.Build(aqs, ratings)

		res := resultJSON{Level: g.Level, Summary: g.Summary, Strengths: g.Strength, Gaps: g.Gaps}
		if g.Start >= 0 {
			id := concepts[g.Start].ID
			res.StartConceptID = &id
		}
		raw, err := json.Marshal(res)
		if err != nil {
			return nil, err
		}

		return func(ctx context.Context, q *sqlc.Queries) error {
			for i, qu := range questions {
				if _, err := q.SetQuestionGrade(ctx, sqlc.SetQuestionGradeParams{
					ID: qu.ID, AssessmentID: asm.ID, UserID: a.UserID,
					Score: pgtype.Float8{Float64: g.Scores[i], Valid: true}, Feedback: textVal(g.Feedback[i]),
				}); err != nil {
					return err
				}
			}
			for i, c := range concepts {
				if _, err := q.SetConceptMastery(ctx, sqlc.SetConceptMasteryParams{
					ID: c.ID, AssessmentID: asm.ID, UserID: a.UserID,
					Mastery: textVal(g.Mastery[i]), MasteryNote: textVal(g.Notes[i]),
				}); err != nil {
					return err
				}
			}
			n, err := q.CompleteAssessment(ctx, sqlc.CompleteAssessmentParams{ID: asm.ID, UserID: a.UserID, Result: raw})
			if err != nil {
				return err
			}
			if n == 0 {
				return errors.New("assessment changed during commit")
			}
			return nil
		}, nil
	})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
