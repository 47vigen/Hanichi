// Package assessment serves the level test of a project: start, self-check, answers, retry and read.
// The model work itself runs in background jobs (internal/jobs); this package only moves the
// assessment between stages and shows it, never leaking the answer key before completion.
package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/assess"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/roadmap"
)

// StuckAfter is how long a background stage may stay unchanged before the assessment may be restarted.
const StuckAfter = 10 * time.Minute

var (
	// ErrNoProject covers projects that do not exist and projects that belong to someone else.
	ErrNoProject = errors.New("assessment: project not found")
	// ErrNoAssessment means the project has no level test yet.
	ErrNoAssessment = errors.New("assessment: not found")
)

// ConflictError is a 409 with a stable code and a Persian message.
type ConflictError struct{ Code, Message string }

func (e *ConflictError) Error() string { return e.Message }

// ValidationError is a 400 with a Persian message.
type ValidationError struct{ Code, Message string }

func (e *ValidationError) Error() string { return e.Message }

func conflict(code, msg string) error { return &ConflictError{code, msg} }
func invalid(code, msg string) error  { return &ValidationError{code, msg} }

var (
	errRunning    = conflict("assessment_running", "سنجش سطح در حال انجام است؛ کمی صبر کنید.")
	errProcessing = conflict("sources_processing", "منبع‌ها هنوز در حال پردازش‌اند؛ کمی صبر کنید تا آماده شوند.")
	// ErrNotConfigured is the 409 shown when the strong tier has no key at all.
	ErrNotConfigured = conflict("ai_not_configured", "برای مدل قوی هنوز کلیدی تنظیم نشده است؛ در تنظیمات هوش مصنوعی کلید API خودتان را وارد کنید.")
)

// Preflighter says whether a strong-tier call could be made now (*ai.Service).
type Preflighter interface {
	Preflight(ctx context.Context, userID uuid.UUID, t ai.Tier) error
}

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	jobs jobs.Enqueuer
	ai   Preflighter
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, enq jobs.Enqueuer, pre Preflighter) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), jobs: enq, ai: pre, now: time.Now}
}

func (s *Service) inTx(ctx context.Context, fn func(q *sqlc.Queries, tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := fn(s.q.WithTx(tx), tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// preflight maps the AI layer's "cannot call now" errors to what the API reports.
func (s *Service) preflight(ctx context.Context, userID uuid.UUID) error {
	switch err := s.ai.Preflight(ctx, userID, ai.Strong); {
	case errors.Is(err, ai.ErrNotConfigured):
		return ErrNotConfigured
	default:
		return err // nil, ai.ErrQuotaExceeded or an infrastructure error
	}
}

func (s *Service) requireProject(ctx context.Context, userID, projectID uuid.UUID) error {
	if _, err := s.q.GetProject(ctx, sqlc.GetProjectParams{ID: projectID, UserID: userID}); errors.Is(err, pgx.ErrNoRows) {
		return ErrNoProject
	} else if err != nil {
		return err
	}
	return nil
}

func isRunning(a sqlc.Assessment, now time.Time) bool {
	switch a.Status {
	case jobs.StageMapping, jobs.StageQuestioning, jobs.StageGrading:
		return now.Sub(a.UpdatedAt) < StuckAfter
	}
	return false
}

// Get returns the project's level test.
func (s *Service) Get(ctx context.Context, userID, projectID uuid.UUID) (api.Assessment, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, err
	}
	return s.load(ctx, s.q, userID, projectID)
}

func (s *Service) load(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) (api.Assessment, error) {
	a, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Assessment{}, ErrNoAssessment
	}
	if err != nil {
		return api.Assessment{}, err
	}
	cs, err := q.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: a.ID, UserID: userID})
	if err != nil {
		return api.Assessment{}, err
	}
	qs, err := q.ListAssessmentQuestions(ctx, sqlc.ListAssessmentQuestionsParams{AssessmentID: a.ID, UserID: userID})
	if err != nil {
		return api.Assessment{}, err
	}
	return toAPI(a, cs, qs), nil
}

// Start (re)starts the level test: the old one is deleted, a new one begins mapping.
func (s *Service) Start(ctx context.Context, userID, projectID uuid.UUID) (api.Assessment, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, err
	}
	// Cheap checks first; the running check is repeated under the row lock below.
	if old, err := s.q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: projectID, UserID: userID}); err == nil {
		if isRunning(old, s.now()) {
			return api.Assessment{}, errRunning
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return api.Assessment{}, err
	}
	if n, err := s.q.CountProjectSourcesInProgress(ctx, sqlc.CountProjectSourcesInProgressParams{ProjectID: projectID, UserID: userID}); err != nil {
		return api.Assessment{}, err
	} else if n > 0 {
		return api.Assessment{}, errProcessing
	}
	if err := s.preflight(ctx, userID); err != nil {
		return api.Assessment{}, err
	}

	err := s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		old, err := q.LockAssessmentByProject(ctx, sqlc.LockAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
		switch {
		case err == nil:
			if isRunning(old, s.now()) {
				return errRunning
			}
			if err := q.DeleteAssessmentByProject(ctx, sqlc.DeleteAssessmentByProjectParams{ProjectID: projectID, UserID: userID}); err != nil {
				return err
			}
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		a, err := q.CreateAssessment(ctx, sqlc.CreateAssessmentParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		if _, err := q.SetProjectStatus(ctx, sqlc.SetProjectStatusParams{ID: projectID, UserID: userID, Status: "assessing"}); err != nil {
			return err
		}
		return s.jobs.EnqueueAssess(ctx, tx, jobs.StageMapping, userID, a.ID)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return api.Assessment{}, errRunning // two starts raced; the other one won
	}
	if err != nil {
		return api.Assessment{}, err
	}
	return s.Get(ctx, userID, projectID)
}

// lockStage locks the project's assessment and requires it to be in the given status.
func (s *Service) lockStage(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID, status, msg string) (sqlc.Assessment, error) {
	a, err := q.LockAssessmentByProject(ctx, sqlc.LockAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrNoAssessment
	}
	if err != nil {
		return a, err
	}
	if a.Status != status {
		return a, conflict("wrong_stage", msg)
	}
	return a, nil
}

// Skip creates a completed beginner assessment without running any AI calls.
// When the project already has a ready roadmap source, concepts are populated deterministically
// from the roadmap's phases so plan feasibility and setup immediately reflect the full structure.
func (s *Service) Skip(ctx context.Context, userID, projectID uuid.UUID) (api.Assessment, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, err
	}
	if old, err := s.q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: projectID, UserID: userID}); err == nil {
		if isRunning(old, s.now()) {
			return api.Assessment{}, errRunning
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return api.Assessment{}, err
	}
	if n, err := s.q.CountProjectSourcesInProgress(ctx, sqlc.CountProjectSourcesInProgressParams{ProjectID: projectID, UserID: userID}); err != nil {
		return api.Assessment{}, err
	} else if n > 0 {
		return api.Assessment{}, errProcessing
	}

	// Best-effort deterministic roadmap concept synthesis (0 AI calls).
	var synthesized []roadmap.SynthesizedConcept
	var gaps []string
	if docs, err := s.q.ListRoadmapDocuments(ctx, sqlc.ListRoadmapDocumentsParams{ProjectID: projectID, UserID: userID}); err == nil {
		for _, d := range docs {
			if d.Role != "roadmap" && d.CharCount > 40000 {
				continue
			}
			parsed := roadmap.Parse(d.Content)
			if parsed.HasStructure {
				synthesized = roadmap.SynthesizeConcepts(parsed)
				for _, ph := range parsed.Phases {
					if len(gaps) < 6 {
						gaps = append(gaps, ph.Title)
					}
				}
				break
			}
		}
	}

	ids := make([]uuid.UUID, len(synthesized))
	for i := range ids {
		ids[i] = uuid.New()
	}
	var startID *uuid.UUID
	if len(ids) > 0 {
		id := ids[0]
		startID = &id
	}
	summary := "مسیرت از صفر و بدون آزمون شروع می‌شود. برنامه از پایه و مرحله‌به‌مرحله چیده می‌شود و هر زمان خواستی می‌توانی تعیین سطح را انجام دهی."
	rawResult, err := json.Marshal(struct {
		Level          string     `json:"level"`
		Summary        string     `json:"summary"`
		Strengths      []string   `json:"strengths"`
		Gaps           []string   `json:"gaps"`
		StartConceptID *uuid.UUID `json:"startConceptId"`
	}{
		Level: "beginner", Summary: summary, Strengths: []string{}, Gaps: nonNil(gaps), StartConceptID: startID,
	})
	if err != nil {
		return api.Assessment{}, err
	}

	err = s.inTx(ctx, func(q *sqlc.Queries, _ pgx.Tx) error {
		old, err := q.LockAssessmentByProject(ctx, sqlc.LockAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
		switch {
		case err == nil:
			if isRunning(old, s.now()) {
				return errRunning
			}
			if err := q.DeleteAssessmentByProject(ctx, sqlc.DeleteAssessmentByProjectParams{ProjectID: projectID, UserID: userID}); err != nil {
				return err
			}
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		a, err := q.CreateCompletedAssessment(ctx, sqlc.CreateCompletedAssessmentParams{
			ProjectID: projectID, UserID: userID, Mode: "skipped_beginner", Result: rawResult,
		})
		if err != nil {
			return err
		}
		for i, c := range synthesized {
			prereqs := make([]uuid.UUID, len(c.Prereqs))
			for k, p := range c.Prereqs {
				prereqs[k] = ids[p]
			}
			if err := q.InsertAssessmentConcept(ctx, sqlc.InsertAssessmentConceptParams{
				ID: ids[i], AssessmentID: a.ID, UserID: userID, Position: int32(i + 1),
				Title: c.Title, Summary: c.Summary, PrerequisiteIds: prereqs,
				PhaseIndex: pgInt4(c.PhaseIndex), PhaseTitle: pgText(c.PhaseTitle),
				EstMinutes: pgInt4(c.EstMinutes), IsCore: pgtype.Bool{Bool: c.IsCore, Valid: true},
			}); err != nil {
				return err
			}
			if _, err := q.SetConceptSelfRating(ctx, sqlc.SetConceptSelfRatingParams{
				ID: ids[i], AssessmentID: a.ID, UserID: userID, SelfRating: pgText(assess.RatingNone),
			}); err != nil {
				return err
			}
			if _, err := q.SetConceptMastery(ctx, sqlc.SetConceptMasteryParams{
				ID: ids[i], AssessmentID: a.ID, UserID: userID,
				Mastery: pgText("none"), MasteryNote: pgText("شروع از صفر بدون آزمون."),
				MasteryConfidence: pgText(assess.MasteryConfHigh),
				MasteryScore:      pgtype.Float8{Float64: 0.05, Valid: true},
				MasterySource:     pgText(assess.MasterySourceSystem),
			}); err != nil {
				return err
			}
		}
		_, err = q.SetProjectStatus(ctx, sqlc.SetProjectStatusParams{ID: projectID, UserID: userID, Status: "assessing"})
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return api.Assessment{}, errRunning
	}
	if err != nil {
		return api.Assessment{}, err
	}
	return s.Get(ctx, userID, projectID)
}

// SubmitSelfCheck saves the learner's rating of every concept.
// When every concept is rated "none" or skipQuiz is true, the assessment completes immediately
// with 0 extra AI calls (returning completedNow = true). Otherwise it queues targeted questions.
func (s *Service) SubmitSelfCheck(ctx context.Context, userID, projectID uuid.UUID, in api.SelfCheckInput) (api.Assessment, bool, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, false, err
	}
	var completedNow bool
	err := s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		a, err := s.lockStage(ctx, q, userID, projectID, "self_check", "الان نوبت خودارزیابی نیست.")
		if err != nil {
			return err
		}
		concepts, err := q.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: a.ID, UserID: userID})
		if err != nil {
			return err
		}
		rating := make(map[uuid.UUID]api.SelfRating, len(in.Ratings))
		for _, r := range in.Ratings {
			if _, dup := rating[r.ConceptId]; dup {
				return invalid("invalid_ratings", "برای هر مفهوم فقط یک امتیاز بفرستید.")
			}
			rating[r.ConceptId] = r.Rating
		}
		if len(rating) != len(concepts) {
			return invalid("invalid_ratings", "برای همه‌ی مفهوم‌ها امتیاز بفرستید.")
		}
		allNone := len(concepts) > 0
		for _, c := range concepts {
			r := rating[c.ID]
			if !r.Valid() {
				return invalid("invalid_ratings", "امتیاز یکی از مفهوم‌ها معتبر نیست یا مفهوم ناشناخته است.")
			}
			if r != api.SelfRatingNone {
				allNone = false
			}
		}
		skipQuiz := in.SkipQuiz != nil && *in.SkipQuiz

		for _, c := range concepts {
			if _, err := q.SetConceptSelfRating(ctx, sqlc.SetConceptSelfRatingParams{
				ID: c.ID, AssessmentID: a.ID, UserID: userID, SelfRating: pgText(string(rating[c.ID])),
			}); err != nil {
				return err
			}
		}

		if allNone || skipQuiz {
			completedNow = true
			mode := "self_check_only"
			if allNone {
				mode = "all_none_completed"
			}
			idxByID := make(map[uuid.UUID]int, len(concepts))
			for i, c := range concepts {
				idxByID[c.ID] = i
			}
			prereqs := make([][]int, len(concepts))
			results := make([]assess.ConceptMasteryResult, len(concepts))
			var strengths, gaps []string
			for i, c := range concepts {
				for _, pid := range c.PrerequisiteIds {
					if idx, ok := idxByID[pid]; ok {
						prereqs[i] = append(prereqs[i], idx)
					}
				}
				rStr := string(rating[c.ID])
				res := assess.ComputeConceptMastery(rStr, nil)
				if c.EstMinutes.Valid {
					res.EstMinutes = int(c.EstMinutes.Int32)
				}
				results[i] = res

				var note string
				switch rStr {
				case assess.RatingNone:
					note = "این مفهوم را بلد نبودید و از پایه در برنامه قرار می‌گیرد."
					if len(gaps) < 5 {
						gaps = append(gaps, c.Title)
					}
				case assess.RatingKnow:
					note = "بر اساس خودارزیابی شما (بدون آزمون)؛ برای اطمینان یک مرور کوتاه در برنامه می‌آید."
					if len(strengths) < 5 {
						strengths = append(strengths, c.Title)
					}
				default:
					note = "بر اساس خودارزیابی شما (آشنایی اولیه) در برنامه پوشش داده می‌شود."
					if len(gaps) < 5 {
						gaps = append(gaps, c.Title)
					}
				}
				if _, err := q.SetConceptMastery(ctx, sqlc.SetConceptMasteryParams{
					ID: c.ID, AssessmentID: a.ID, UserID: userID,
					Mastery: pgText(res.Mastery), MasteryNote: pgText(note),
					MasteryConfidence: pgText(res.Confidence),
					MasteryScore:      pgtype.Float8{Float64: res.Score, Valid: true},
					MasterySource:     pgText(assess.MasterySourceSystem),
				}); err != nil {
					return err
				}
			}
			level := assess.ComputeOverallLevel(results)
			startIdx := assess.PickStartConcept(results, prereqs)
			var startID *uuid.UUID
			if startIdx >= 0 && startIdx < len(concepts) {
				id := concepts[startIdx].ID
				startID = &id
			}
			summary := "بر اساس خودارزیابی شما برنامه با رویکردی محافظه‌کارانه آماده می‌شود؛ برای مفاهیمی که گفتید بلدید مرور کوتاه در نظر گرفته می‌شود تا چیزی از دست نرود."
			if allNone {
				summary = "همهٔ مفاهیم را برای یادگیری از پایه انتخاب کردید؛ بدون نیاز به آزمون اضافه، مستقیم سراغ ساخت برنامه می‌رویم."
			}
			rawResult, err := json.Marshal(struct {
				Level          string     `json:"level"`
				Summary        string     `json:"summary"`
				Strengths      []string   `json:"strengths"`
				Gaps           []string   `json:"gaps"`
				StartConceptID *uuid.UUID `json:"startConceptId"`
			}{
				Level: level, Summary: summary, Strengths: nonNil(strengths), Gaps: nonNil(gaps), StartConceptID: startID,
			})
			if err != nil {
				return err
			}
			n, err := q.CompleteAssessmentFromSelfCheck(ctx, sqlc.CompleteAssessmentFromSelfCheckParams{
				ID: a.ID, UserID: userID, Mode: mode, Result: rawResult,
			})
			if err != nil {
				return err
			}
			if n == 0 {
				return conflict("wrong_stage", "وضعیت سنجش تغییر کرد؛ دوباره تلاش کنید.")
			}
			return nil
		}

		if err := s.preflight(ctx, userID); err != nil {
			return err
		}
		if err := s.advance(ctx, q, a, "self_check", "questioning"); err != nil {
			return err
		}
		return s.jobs.EnqueueAssess(ctx, tx, jobs.StageQuestioning, userID, a.ID)
	})
	if err != nil {
		return api.Assessment{}, false, err
	}
	res, err := s.Get(ctx, userID, projectID)
	return res, completedNow, err
}

// OverrideConceptMastery lets a learner manually correct a concept's mastery on a completed
// assessment (0 AI calls), updating mastery_source='user' and recomputing overall level and startConceptId.
func (s *Service) OverrideConceptMastery(ctx context.Context, userID, projectID, conceptID uuid.UUID, mastery api.Mastery) (api.Assessment, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, err
	}
	if !mastery.Valid() {
		return api.Assessment{}, invalid("invalid_mastery", "سطح تسلط معتبر نیست.")
	}
	err := s.inTx(ctx, func(q *sqlc.Queries, _ pgx.Tx) error {
		a, err := s.lockStage(ctx, q, userID, projectID, "completed", "فقط پس از تکمیل سنجش می‌توان سطح مفاهیم را اصلاح کرد.")
		if err != nil {
			return err
		}
		n, err := q.SetConceptMasteryByUser(ctx, sqlc.SetConceptMasteryByUserParams{
			ID: conceptID, AssessmentID: a.ID, UserID: userID,
			Mastery: pgText(string(mastery)), MasteryNote: pgText("تنظیم‌شده توسط شما."),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return invalid("invalid_concept", "این مفهوم در سنجش فعلی پیدا نشد.")
		}
		concepts, err := q.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: a.ID, UserID: userID})
		if err != nil {
			return err
		}
		idxByID := make(map[uuid.UUID]int, len(concepts))
		for i, c := range concepts {
			idxByID[c.ID] = i
		}
		prereqs := make([][]int, len(concepts))
		results := make([]assess.ConceptMasteryResult, len(concepts))
		for i, c := range concepts {
			for _, pid := range c.PrerequisiteIds {
				if idx, ok := idxByID[pid]; ok {
					prereqs[i] = append(prereqs[i], idx)
				}
			}
			est := 60
			if c.EstMinutes.Valid {
				est = int(c.EstMinutes.Int32)
			}
			results[i] = assess.ConceptMasteryResult{
				Mastery:       c.Mastery.String,
				Confidence:    c.MasteryConfidence.String,
				MasterySource: c.MasterySource,
				EstMinutes:    est,
			}
		}

		var stored struct {
			Level          string     `json:"level"`
			Summary        string     `json:"summary"`
			Strengths      []string   `json:"strengths"`
			Gaps           []string   `json:"gaps"`
			StartConceptID *uuid.UUID `json:"startConceptId"`
		}
		if len(a.Result) > 0 {
			_ = json.Unmarshal(a.Result, &stored)
		}
		stored.Level = assess.ComputeOverallLevel(results)
		if idx := assess.PickStartConcept(results, prereqs); idx >= 0 && idx < len(concepts) {
			id := concepts[idx].ID
			stored.StartConceptID = &id
		} else {
			stored.StartConceptID = nil
		}
		stored.Strengths = nonNil(stored.Strengths)
		stored.Gaps = nonNil(stored.Gaps)
		raw, err := json.Marshal(stored)
		if err != nil {
			return err
		}
		_, err = q.UpdateAssessmentResult(ctx, sqlc.UpdateAssessmentResultParams{ID: a.ID, UserID: userID, Result: raw})
		return err
	})
	if err != nil {
		return api.Assessment{}, err
	}
	return s.Get(ctx, userID, projectID)
}

// SubmitAnswers saves the answer to every question and starts grading.
func (s *Service) SubmitAnswers(ctx context.Context, userID, projectID uuid.UUID, in api.AnswersInput) (api.Assessment, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, err
	}
	err := s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		a, err := s.lockStage(ctx, q, userID, projectID, "answering", "الان نوبت پاسخ دادن به سؤال‌ها نیست.")
		if err != nil {
			return err
		}
		questions, err := q.ListAssessmentQuestions(ctx, sqlc.ListAssessmentQuestionsParams{AssessmentID: a.ID, UserID: userID})
		if err != nil {
			return err
		}
		stored, err := normalizeAnswers(questions, in)
		if err != nil {
			return err
		}
		if err := s.preflight(ctx, userID); err != nil {
			return err
		}
		for _, qu := range questions {
			raw, err := json.Marshal(stored[qu.ID])
			if err != nil {
				return err
			}
			if _, err := q.SetQuestionAnswer(ctx, sqlc.SetQuestionAnswerParams{ID: qu.ID, AssessmentID: a.ID, UserID: userID, Answer: raw}); err != nil {
				return err
			}
		}
		if err := s.advance(ctx, q, a, "answering", "grading"); err != nil {
			return err
		}
		return s.jobs.EnqueueAssess(ctx, tx, jobs.StageGrading, userID, a.ID)
	})
	if err != nil {
		return api.Assessment{}, err
	}
	return s.Get(ctx, userID, projectID)
}

// normalizeAnswers checks one valid answer per question and returns what to store: only the
// part that belongs to the question's kind, nothing at all for "don't know".
func normalizeAnswers(questions []sqlc.AssessmentQuestion, in api.AnswersInput) (map[uuid.UUID]assess.Answer, error) {
	byID := make(map[uuid.UUID]sqlc.AssessmentQuestion, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	out := make(map[uuid.UUID]assess.Answer, len(questions))
	for _, a := range in.Answers {
		q, ok := byID[a.QuestionId]
		if !ok {
			return nil, invalid("invalid_answers", "یکی از پاسخ‌ها به سؤال این آزمون مربوط نیست.")
		}
		if _, dup := out[q.ID]; dup {
			return nil, invalid("invalid_answers", "برای هر سؤال فقط یک پاسخ بفرستید.")
		}
		skipped := a.Skipped != nil && *a.Skipped
		conf := ""
		if a.Confidence != nil {
			conf = string(*a.Confidence)
			if !assess.ValidAnswerConfidence(conf) {
				return nil, invalid("invalid_answers", "میزان اطمینان پاسخ معتبر نیست.")
			}
		}
		switch {
		case a.DontKnow:
			out[q.ID] = assess.Answer{DontKnow: true}
		case skipped:
			out[q.ID] = assess.Answer{Skipped: true}
		case q.Kind == assess.KindSingleChoice:
			if a.ChoiceIndex == nil || *a.ChoiceIndex < 0 || *a.ChoiceIndex >= len(q.Options) {
				return nil, invalid("invalid_answers", "گزینه‌ی انتخاب‌شده معتبر نیست.")
			}
			c := *a.ChoiceIndex
			out[q.ID] = assess.Answer{ChoiceIndex: &c, Confidence: conf}
		default:
			if a.Text == nil || strings.TrimSpace(*a.Text) == "" {
				return nil, invalid("invalid_answers", "پاسخ تشریحی نمی‌تواند خالی باشد؛ اگر نمی‌دانید «نمی‌دونم» را بزنید.")
			}
			t := strings.TrimSpace(*a.Text)
			out[q.ID] = assess.Answer{Text: &t, Confidence: conf}
		}
	}
	if len(out) != len(questions) {
		return nil, invalid("invalid_answers", "به همه‌ی سؤال‌ها پاسخ بدهید.")
	}
	return out, nil
}

// Retry re-runs the stage that failed, keeping everything the learner already gave.
func (s *Service) Retry(ctx context.Context, userID, projectID uuid.UUID) (api.Assessment, error) {
	if err := s.requireProject(ctx, userID, projectID); err != nil {
		return api.Assessment{}, err
	}
	err := s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		a, err := s.lockStage(ctx, q, userID, projectID, "failed", "فقط سنجش ناموفق دوباره امتحان می‌شود.")
		if err != nil {
			return err
		}
		if err := s.preflight(ctx, userID); err != nil {
			return err
		}
		stage, err := q.RetryAssessment(ctx, sqlc.RetryAssessmentParams{ID: a.ID, UserID: userID})
		if err != nil {
			return err
		}
		return s.jobs.EnqueueAssess(ctx, tx, stage, userID, a.ID)
	})
	if err != nil {
		return api.Assessment{}, err
	}
	return s.Get(ctx, userID, projectID)
}

func (s *Service) advance(ctx context.Context, q *sqlc.Queries, a sqlc.Assessment, from, to string) error {
	n, err := q.AdvanceAssessment(ctx, sqlc.AdvanceAssessmentParams{ID: a.ID, UserID: a.UserID, Next: to, Expected: from})
	if err != nil {
		return err
	}
	if n == 0 {
		return conflict("wrong_stage", "وضعیت سنجش تغییر کرد؛ دوباره تلاش کنید.")
	}
	return nil
}

// ---------------------------------------------------------------- API shape

func toAPI(a sqlc.Assessment, cs []sqlc.AssessmentConcept, qs []sqlc.AssessmentQuestion) api.Assessment {
	done := a.Status == "completed"
	mode := api.AssessmentMode(a.Mode)
	if mode == "" {
		mode = api.AssessmentModeFull
	}
	out := api.Assessment{
		Id: a.ID, ProjectId: a.ProjectID, Status: api.AssessmentStatus(a.Status), Mode: mode,
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
		Concepts: make([]api.Concept, 0, len(cs)), Questions: make([]api.AssessmentQuestion, 0, len(qs)),
	}
	if a.FailedStage.Valid {
		st := api.AssessmentStage(a.FailedStage.String)
		out.FailedStage = &st
	}
	if a.Error.Valid {
		out.Error = &a.Error.String
	}
	for _, c := range cs {
		src := api.MasterySource(c.MasterySource)
		if src == "" {
			src = api.MasterySourceSystem
		}
		ac := api.Concept{
			Id: c.ID, Title: c.Title, Summary: c.Summary, Position: int(c.Position),
			IsCore: c.IsCore, MasterySource: src,
			PrerequisiteIds: make([]openapi_types.UUID, len(c.PrerequisiteIds)),
		}
		copy(ac.PrerequisiteIds, c.PrerequisiteIds)
		if c.PhaseIndex.Valid {
			v := int(c.PhaseIndex.Int32)
			ac.PhaseIndex = &v
		}
		if c.PhaseTitle.Valid {
			ac.PhaseTitle = &c.PhaseTitle.String
		}
		if c.EstMinutes.Valid {
			v := int(c.EstMinutes.Int32)
			ac.EstMinutes = &v
		}
		if c.Analogy.Valid {
			ac.Analogy = &c.Analogy.String
		}
		if c.SelfRating.Valid {
			r := api.SelfRating(c.SelfRating.String)
			ac.SelfRating = &r
		}
		if done && c.Mastery.Valid {
			m := api.Mastery(c.Mastery.String)
			ac.Mastery = &m
			if c.MasteryNote.Valid {
				ac.MasteryNote = &c.MasteryNote.String
			}
			if c.MasteryConfidence.Valid {
				mc := api.MasteryConfidence(c.MasteryConfidence.String)
				ac.MasteryConfidence = &mc
			}
		}
		out.Concepts = append(out.Concepts, ac)
	}
	// Questions exist from the moment they are written, but are only shown from `answering` on.
	showQuestions := a.Status == "answering" || a.Status == "grading" || done ||
		(a.Status == "failed" && a.FailedStage.String == "grading")
	if showQuestions {
		for _, q := range qs {
			out.Questions = append(out.Questions, toAPIQuestion(q, done))
		}
	}
	if done && len(a.Result) > 0 {
		var r struct {
			Level          api.LearnerLevel    `json:"level"`
			Summary        string              `json:"summary"`
			Strengths      []string            `json:"strengths"`
			Gaps           []string            `json:"gaps"`
			StartConceptID *openapi_types.UUID `json:"startConceptId"`
		}
		if json.Unmarshal(a.Result, &r) == nil {
			out.Result = &api.AssessmentResult{
				Level: r.Level, Summary: r.Summary, Strengths: nonNil(r.Strengths), Gaps: nonNil(r.Gaps), StartConceptId: r.StartConceptID,
			}
		}
	}
	return out
}

// toAPIQuestion never carries the rubric, and the correct index only once `done`.
func toAPIQuestion(q sqlc.AssessmentQuestion, done bool) api.AssessmentQuestion {
	out := api.AssessmentQuestion{
		Id: q.ID, ConceptId: q.ConceptID, Position: int(q.Position), Kind: api.QuestionKind(q.Kind),
		Prompt: q.Prompt, Options: nonNil(q.Options),
	}
	if len(q.Answer) > 0 {
		var a assess.Answer
		if json.Unmarshal(q.Answer, &a) == nil {
			qa := &api.QuestionAnswer{ChoiceIndex: a.ChoiceIndex, Text: a.Text, DontKnow: a.DontKnow}
			if a.Skipped {
				s := true
				qa.Skipped = &s
			}
			if a.Confidence != "" {
				c := api.AnswerConfidence(a.Confidence)
				qa.Confidence = &c
			}
			out.Answer = qa
		}
	}
	if done && q.Score.Valid {
		g := &api.QuestionGrade{Score: float32(q.Score.Float64), Feedback: q.Feedback.String}
		if q.Kind == assess.KindSingleChoice && q.CorrectIndex.Valid {
			ci := int(q.CorrectIndex.Int32)
			g.CorrectChoiceIndex = &ci
		}
		out.Grade = g
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
