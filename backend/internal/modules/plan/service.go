// Package plan serves learning plans, task progress, lessons, and Today.
package plan

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi "github.com/oapi-codegen/runtime/types"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/assess"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/planning"
	"github.com/mahtifarahani/hanichi/backend/internal/roadmap"
	"github.com/mahtifarahani/hanichi/backend/internal/textnorm"
)

const (
	stuckAfter     = 10 * time.Minute
	defaultMinutes = 30
	defaultZone    = "Asia/Tehran"
)

type apiError struct {
	code, message string
}

func (e *apiError) Error() string { return e.message }

var (
	errProject         = &apiError{"project_not_found", "پروژه پیدا نشد."}
	errPlan            = &apiError{"plan_not_found", "هنوز برنامه‌ای برای این پروژه ساخته نشده است."}
	errNoteLength      = &apiError{"invalid_request", "متن یادداشت بیش از حد طولانی است."}
	errTask            = &apiError{"task_not_found", "کار پیدا نشد."}
	errStep            = &apiError{"step_not_found", "گام پیدا نشد."}
	errFeedbackRating  = &apiError{"invalid_request", "امتیاز بازخورد باید بین ۱ تا ۵ باشد."}
	errFeedbackComment = &apiError{"invalid_request", "متن بازخورد باید معتبر و حداکثر ۲۰۰۰ نویسه باشد."}
	errAssessment      = &apiError{"assessment_incomplete", "ابتدا سنجش سطح پروژه را کامل کنید."}
	errGenerating      = &apiError{"plan_generating", "برنامه در حال ساخت است؛ کمی صبر کنید."}
	errWrongStage      = &apiError{"wrong_stage", "فقط برنامهٔ ناموفق را می‌توان دوباره امتحان کرد."}
	errRestoreStage    = &apiError{"wrong_stage", "برنامهٔ قبلی قابل بازیابی وجود ندارد."}
	errRetryAssessment = &apiError{"wrong_stage", "پیش از تلاش دوباره، سنجش سطح پروژه را کامل کنید."}
	errSourcesPending  = &apiError{"sources_processing", "منبع‌ها هنوز در حال پردازش‌اند؛ کمی صبر کنید تا آماده شوند."}
	errSharedInTeam    = &apiError{"plan_shared_in_team", "این برنامه با گروه به اشتراک گذاشته شده است؛ به‌جای بازسازی کامل، گام‌ها را مستقیماً ویرایش کنید."}
	errInvalidSchedule = &apiError{"invalid_schedule", "تنظیمات زمان مطالعه یا حالت پوشش معتبر نیست."}
	errNotLesson       = &apiError{"not_a_lesson", "این کار از نوع درس نیست."}
	errTimezone        = &apiError{"invalid_timezone", "منطقهٔ زمانی معتبر نیست."}
	errStrongKey       = &apiError{"ai_not_configured", "برای مدل قوی هنوز کلیدی تنظیم نشده است؛ کلید API خودتان را وارد کنید."}
	errMediumKey       = &apiError{"ai_not_configured", "برای مدل متوسط هنوز کلیدی تنظیم نشده است؛ کلید API خودتان را وارد کنید."}
)

type Enqueuer interface {
	EnqueuePlan(context.Context, pgx.Tx, jobs.PlanGenerateArgs) error
	EnqueueLesson(context.Context, pgx.Tx, jobs.LessonGenerateArgs) error
	EnqueuePractice(context.Context, pgx.Tx, river.JobArgs) error
}

type Preflighter interface {
	Preflight(context.Context, uuid.UUID, ai.Tier) error
}

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	jobs Enqueuer
	ai   Preflighter
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, enq Enqueuer, pre Preflighter) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), jobs: enq, ai: pre, now: time.Now}
}

func (s *Service) readSnapshot(ctx context.Context, read func(*sqlc.Queries) error) error {
	return pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		return read(s.q.WithTx(tx))
	})
}

func (s *Service) preflight(ctx context.Context, userID uuid.UUID, tier ai.Tier) error {
	err := s.ai.Preflight(ctx, userID, tier)
	if errors.Is(err, ai.ErrNotConfigured) {
		if tier == ai.Medium {
			return errMediumKey
		}
		return errStrongKey
	}
	return err
}

func (s *Service) Get(ctx context.Context, userID, projectID uuid.UUID) (api.Plan, error) {
	var out api.Plan
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			if _, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID}); err != nil {
				return missing(err, errProject)
			}
			return errPlan
		}
		if err != nil {
			return err
		}
		out, err = s.planView(ctx, q, row)
		return err
	})
	return out, err
}

func (s *Service) planView(ctx context.Context, q *sqlc.Queries, row sqlc.Plan) (api.Plan, error) {
	out := planSummary(row)
	userID := row.UserID
	if row.Status != "ready" {
		hasPrev, err := q.HasPlanSteps(ctx, sqlc.HasPlanStepsParams{PlanID: row.ID, UserID: userID})
		if err != nil {
			return out, err
		}
		out.HasPreviousPlan = hasPrev
		return out, nil
	}
	plans, err := loadSteps(ctx, q, userID, []uuid.UUID{row.ID})
	if err != nil {
		return out, err
	}
	if steps := plans[row.ID]; len(steps) > 0 {
		out.Steps = steps
	}
	out.TotalSteps = len(out.Steps)
	for _, step := range out.Steps {
		out.TotalMinutes += step.Minutes
		if step.Status == api.Done {
			out.CompletedSteps++
		}
		for _, task := range step.Tasks {
			if task.DoneAt == nil {
				out.RemainingMinutes += task.Minutes
			}
		}
	}
	if out.RemainingMinutes > 0 {
		minutes, daysPerWeek, _, err := ProjectSchedule(ctx, q, userID, row.ProjectID)
		if err != nil {
			return out, err
		}
		loc, err := time.LoadLocation(defaultZone)
		if err != nil {
			return out, err
		}
		out.EstimatedFinish = EstimatedFinishWithSchedule(s.now().In(loc), out.RemainingMinutes, minutes, daysPerWeek)
	}
	return out, nil
}

// FeasibilityParams carries optional live preview overrides from query parameters.
type FeasibilityParams struct {
	DailyMinutes     *int
	StudyDaysPerWeek *int
	TargetDate       *openapi.Date
	ClearTargetDate  bool
	Timezone         string
}

// Feasibility computes a deterministic study-time and scope estimate (0 AI calls).
func (s *Service) Feasibility(ctx context.Context, userID, projectID uuid.UUID, params FeasibilityParams) (api.PlanFeasibility, error) {
	zone := defaultZone
	if params.Timezone != "" {
		zone = params.Timezone
	}
	loc, err := time.LoadLocation(zone)
	if err != nil || zone == "Local" {
		return api.PlanFeasibility{}, errTimezone
	}
	if params.DailyMinutes != nil && (*params.DailyMinutes < 15 || *params.DailyMinutes > 360) {
		return api.PlanFeasibility{}, errInvalidSchedule
	}
	if params.StudyDaysPerWeek != nil && (*params.StudyDaysPerWeek < 1 || *params.StudyDaysPerWeek > 7) {
		return api.PlanFeasibility{}, errInvalidSchedule
	}

	var out api.PlanFeasibility
	err = s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		goal, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID})
		if err != nil {
			return missing(err, errProject)
		}
		daily, daysPerWk, target, err := ProjectSchedule(ctx, q, userID, projectID)
		if err != nil {
			return err
		}
		if params.DailyMinutes != nil {
			daily = *params.DailyMinutes
		}
		if params.StudyDaysPerWeek != nil {
			daysPerWk = *params.StudyDaysPerWeek
		}
		if params.ClearTargetDate {
			target = nil
		} else if params.TargetDate != nil && !params.TargetDate.Time.IsZero() {
			t := params.TargetDate.Time
			target = &t
		}

		// Load roadmap (explicit roadmap source, legacy structured text source, or structured goal).
		var parsedRoadmap *roadmap.ParsedRoadmap
		rmDocs, err := q.ListRoadmapDocuments(ctx, sqlc.ListRoadmapDocumentsParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		for _, d := range rmDocs {
			if d.Role != "roadmap" && d.CharCount > 40000 {
				continue
			}
			p := roadmap.Parse(d.Content)
			if p.HasStructure {
				parsedRoadmap = &p
				break
			}
		}
		if parsedRoadmap == nil {
			if p := roadmap.Parse(goal.Goal); p.HasStructure {
				parsedRoadmap = &p
			}
		}

		// Load reference document char counts.
		refDocs, err := q.ListPlanningDocuments(ctx, sqlc.ListPlanningDocumentsParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		refChars := 0
		for _, d := range refDocs {
			refChars += int(d.CharCount)
		}

		// Load assessment concepts when present.
		var concepts []planning.Concept
		asm, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && asm.ID != uuid.Nil {
			rows, err := q.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: asm.ID, UserID: userID})
			if err != nil {
				return err
			}
			concepts = make([]planning.Concept, 0, len(rows))
			for i, r := range rows {
				est := 60
				if r.EstMinutes.Valid {
					est = int(r.EstMinutes.Int32)
				}
				concepts = append(concepts, planning.Concept{
					Key:               assess.Key(i),
					Title:             r.Title,
					EstMinutes:        est,
					IsCore:            r.IsCore,
					Mastery:           r.Mastery.String,
					MasteryConfidence: r.MasteryConfidence.String,
					MasterySource:     r.MasterySource,
				})
			}
		}

		res := planning.EstimateFeasibility(planning.FeasibilityInput{
			Today:            s.now().In(loc),
			DailyMinutes:     daily,
			StudyDaysPerWeek: daysPerWk,
			TargetDate:       target,
			Roadmap:          parsedRoadmap,
			Concepts:         concepts,
			RefDocsChars:     refChars,
		})
		out = toAPIFeasibility(res)
		return nil
	})
	return out, err
}

// Start creates or rebuilds a learning plan. Rebuilds keep previous steps intact until generation succeeds.
func (s *Service) Start(ctx context.Context, userID, projectID uuid.UUID, retry bool, opts *api.PlanCreateInput) (api.Plan, error) {
	if _, err := s.q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID}); err != nil {
		return api.Plan{}, missing(err, errProject)
	}
	if opts != nil {
		if opts.DailyMinutes != nil && (*opts.DailyMinutes < 15 || *opts.DailyMinutes > 360) {
			return api.Plan{}, errInvalidSchedule
		}
		if opts.StudyDaysPerWeek != nil && (*opts.StudyDaysPerWeek < 1 || *opts.StudyDaysPerWeek > 7) {
			return api.Plan{}, errInvalidSchedule
		}
		if opts.ScopeMode != nil && !opts.ScopeMode.Valid() {
			return api.Plan{}, errInvalidSchedule
		}
	}
	if _, err := s.checkStart(ctx, s.q, userID, projectID, retry); err != nil {
		return api.Plan{}, err
	}
	if err := s.preflight(ctx, userID, ai.Strong); err != nil {
		return api.Plan{}, err
	}

	var row sqlc.Plan
	var hasPrev bool
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			return missing(err, errProject)
		}
		old, err := s.checkStart(ctx, q, userID, projectID, retry)
		if err != nil {
			return err
		}
		if !retry && opts != nil && (opts.DailyMinutes != nil || opts.StudyDaysPerWeek != nil || opts.TargetDate != nil || (opts.ClearTargetDate != nil && *opts.ClearTargetDate)) {
			sched := sqlc.UpdateProjectScheduleParams{ID: projectID, UserID: userID}
			if opts.DailyMinutes != nil {
				sched.DailyMinutes = pgtype.Int4{Int32: int32(*opts.DailyMinutes), Valid: true}
			}
			if opts.StudyDaysPerWeek != nil {
				sched.StudyDaysPerWeek = pgtype.Int4{Int32: int32(*opts.StudyDaysPerWeek), Valid: true}
			}
			if opts.ClearTargetDate != nil && *opts.ClearTargetDate {
				sched.ClearTargetDate = pgtype.Bool{Bool: true, Valid: true}
			} else if opts.TargetDate != nil && !opts.TargetDate.Time.IsZero() {
				t := opts.TargetDate.Time
				sched.TargetDate = &t
			}
			if err := q.UpdateProjectSchedule(ctx, sched); err != nil {
				return err
			}
		}

		scopeMode := pgtype.Text{String: planning.ScopeFull, Valid: true}
		if opts != nil && opts.ScopeMode != nil && *opts.ScopeMode != "" {
			scopeMode = pgtype.Text{String: string(*opts.ScopeMode), Valid: true}
		}

		if retry {
			row, err = q.RestartPlan(ctx, sqlc.RestartPlanParams{ID: old.ID, UserID: userID})
		} else if old.ID != uuid.Nil {
			// Non-destructive rebuild: preserve plan ID and previous steps until commitPlan succeeds.
			row, err = q.BeginPlanRebuild(ctx, sqlc.BeginPlanRebuildParams{ID: old.ID, UserID: userID, ScopeMode: scopeMode})
		} else {
			row, err = q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: projectID, UserID: userID, ScopeMode: scopeMode})
		}
		if err != nil {
			return err
		}
		hasPrev, err = q.HasPlanSteps(ctx, sqlc.HasPlanStepsParams{PlanID: row.ID, UserID: userID})
		if err != nil {
			return err
		}
		return s.jobs.EnqueuePlan(ctx, tx, jobs.PlanGenerateArgs{PlanID: row.ID, UserID: userID, Generation: row.UpdatedAt})
	})
	out := planSummary(row)
	out.HasPreviousPlan = hasPrev
	return out, err
}

// RestorePrevious recovers the prior ready plan if a rebuild attempt failed.
func (s *Service) RestorePrevious(ctx context.Context, userID, projectID uuid.UUID) (api.Plan, error) {
	var out api.Plan
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			return missing(err, errProject)
		}
		old, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return missing(err, errPlan)
		}
		restored, err := q.RestorePreviousPlan(ctx, sqlc.RestorePreviousPlanParams{ID: old.ID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return errRestoreStage
		}
		if err != nil {
			return err
		}
		out, err = s.planView(ctx, q, restored)
		return err
	})
	return out, err
}

func (s *Service) checkStart(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID, retry bool) (sqlc.Plan, error) {
	var old sqlc.Plan
	if !retry {
		if err := requireCompletedAssessment(ctx, q, userID, projectID, errAssessment); err != nil {
			return old, err
		}
		if n, err := q.CountProjectSourcesInProgress(ctx, sqlc.CountProjectSourcesInProgressParams{ProjectID: projectID, UserID: userID}); err != nil {
			return old, err
		} else if n > 0 {
			return old, errSourcesPending
		}
	}
	old, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return old, err
	}
	if retry {
		if err != nil {
			return old, errPlan
		}
		if old.Status != "failed" {
			return old, errWrongStage
		}
		// The learner could have restarted the assessment since the first plan attempt.
		return old, requireCompletedAssessment(ctx, q, userID, projectID, errRetryAssessment)
	}
	if old.ID != uuid.Nil {
		shared, err := q.IsPlanSharedInTeam(ctx, old.ID)
		if err != nil {
			return old, err
		}
		if shared {
			return old, errSharedInTeam
		}
	}
	if old.Status == "generating" {
		if s.now().Sub(old.UpdatedAt) < stuckAfter {
			return old, errGenerating
		}
		waiting, err := q.HasActiveAgentGeneration(ctx, sqlc.HasActiveAgentGenerationParams{
			UserID: userID, SubjectID: old.ID, Kind: "plan", Generation: old.UpdatedAt,
		})
		if err != nil {
			return old, err
		}
		if waiting {
			return old, errGenerating
		}
	}
	return old, nil
}

func requireCompletedAssessment(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID, conflict error) error {
	assessment, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && assessment.Status != "completed") {
		return conflict
	}
	return err
}

func (s *Service) PutTaskNote(ctx context.Context, userID, taskID uuid.UUID, body string) error {
	if utf8.RuneCountInString(body) > 20000 {
		return errNoteLength
	}
	_, err := s.q.PutTaskNote(ctx, sqlc.PutTaskNoteParams{ID: taskID, UserID: userID, Body: body})
	return missing(err, errTask)
}

func (s *Service) PutStepFeedback(ctx context.Context, userID, stepID uuid.UUID, in api.StepFeedbackInput) (api.StepFeedback, error) {
	if in.Rating < 1 || in.Rating > 5 {
		return api.StepFeedback{}, errFeedbackRating
	}
	var comment string
	if in.Comment != nil {
		comment = *in.Comment
		if utf8.RuneCountInString(comment) > 2000 || strings.ContainsRune(comment, 0) {
			return api.StepFeedback{}, errFeedbackComment
		}
	}

	var out api.StepFeedback
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		projectID, err := q.GetStepProject(ctx, sqlc.GetStepProjectParams{StepID: stepID, UserID: userID})
		if err != nil {
			return missing(err, errStep)
		}
		// Serialize with rebuilds so feedback is either archived or rejected for a replaced step.
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			return missing(err, errStep)
		}
		row, err := q.UpsertStepFeedback(ctx, sqlc.UpsertStepFeedbackParams{
			UserID: userID, ProjectID: projectID, StepID: stepID, Rating: int32(in.Rating), Comment: comment,
		})
		if err != nil {
			return missing(err, errStep)
		}
		out = api.StepFeedback{Rating: int(row.Rating), Comment: row.Comment, UpdatedAt: row.UpdatedAt}
		return nil
	})
	return out, err
}

func (s *Service) GetTask(ctx context.Context, userID, taskID uuid.UUID) (api.TaskDetail, error) {
	var out api.TaskDetail
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: userID})
		if err != nil {
			return missing(err, errTask)
		}
		out, err = taskDetail(ctx, q, row)
		return err
	})
	return out, err
}

func (s *Service) SetDone(ctx context.Context, userID, taskID uuid.UUID, done bool) (api.PlanTask, error) {
	var result sqlc.PlanTask
	memory, _ := s.jobs.(interface {
		RequestMemoryRefresh(context.Context, pgx.Tx, uuid.UUID, ai.Tier, bool) (bool, error)
	})
	var memoryTier ai.Tier
	var memoryUnavailable error
	if done && memory != nil {
		memoryTier, memoryUnavailable = jobs.MemoryTier(ctx, s.ai, userID)
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: userID})
		if err != nil {
			return missing(err, errTask)
		}
		// Serialize completion changes before updating any task. Rebuilds and source
		// mutations use the same project lock, so rows are always locked in this order.
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: row.ProjectID, UserID: userID}); err != nil {
			return missing(err, errTask)
		}
		result, err = q.SetPlanTaskDone(ctx, sqlc.SetPlanTaskDoneParams{ID: taskID, UserID: userID, Done: done})
		if err != nil {
			return missing(err, errTask)
		}
		if err := q.RefreshStepCompletion(ctx, sqlc.RefreshStepCompletionParams{ID: result.StepID, UserID: userID}); err != nil {
			return err
		}
		if done {
			if err := q.ActivatePlannedProject(ctx, sqlc.ActivatePlannedProjectParams{ID: row.ProjectID, UserID: userID}); err != nil {
				return err
			}
			if memory != nil && memoryUnavailable == nil && row.PlanTask.DoneAt == nil {
				var completed bool
				err := tx.QueryRow(ctx, `SELECT completed_at IS NOT NULL FROM plan_steps WHERE user_id = $1 AND id = $2`,
					userID, result.StepID).Scan(&completed)
				if err != nil {
					return err
				}
				if completed {
					if _, err := memory.RequestMemoryRefresh(ctx, tx, userID, memoryTier, false); err != nil {
						return err
					}
				}
			}
			return jobs.PrefetchLessons(ctx, tx, q, s.jobs, sqlc.LockUpcomingLessonsParams{
				PlanID: result.PlanID, UserID: userID,
			})
		}
		return nil
	})
	return planTask(sqlc.ListPlanTasksRow{
		ID: result.ID, StepID: result.StepID, Position: result.Position, Kind: result.Kind,
		Title: result.Title, Minutes: result.Minutes, DocumentID: result.DocumentID, DoneAt: result.DoneAt,
	}), err
}

func (s *Service) GenerateLesson(ctx context.Context, userID, taskID uuid.UUID) (api.TaskDetail, error) {
	arg := sqlc.GetPlanTaskParams{ID: taskID, UserID: userID}
	var out api.TaskDetail
	var needsGeneration bool
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetPlanTask(ctx, arg)
		if err != nil {
			return missing(err, errTask)
		}
		if row.PlanTask.Kind != "lesson" {
			return errNotLesson
		}
		needsGeneration, err = s.lessonNeedsGeneration(ctx, q, row.PlanTask)
		if err != nil {
			return err
		}
		if !needsGeneration {
			out, err = taskDetail(ctx, q, row)
		} else if row.PlanTask.TeamTaskID.Valid {
			// A member's copy of a group task: the group's creator generates and shares the lesson.
			return errGroupPending
		}
		return err
	})
	if err != nil || !needsGeneration {
		return out, err
	}
	if err := s.preflight(ctx, userID, ai.Medium); err != nil {
		return out, err
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		task, err := q.LockPlanTask(ctx, sqlc.LockPlanTaskParams{ID: taskID, UserID: userID})
		if err != nil {
			return missing(err, errTask)
		}
		needsGeneration, err := s.lessonNeedsGeneration(ctx, q, task)
		if err != nil {
			return err
		}
		if needsGeneration {
			task, err = q.BeginLesson(ctx, sqlc.BeginLessonParams{ID: taskID, UserID: userID})
			if err != nil {
				return err
			}
			if err := s.jobs.EnqueueLesson(ctx, tx, jobs.LessonGenerateArgs{TaskID: taskID, UserID: userID, Generation: task.LessonUpdatedAt}); err != nil {
				return err
			}
		}
		row, err := q.GetPlanTask(ctx, arg)
		if err != nil {
			return missing(err, errTask)
		}
		out, err = taskDetail(ctx, q, row)
		return err
	})
	return out, err
}

func (s *Service) lessonNeedsGeneration(ctx context.Context, q *sqlc.Queries, task sqlc.PlanTask) (bool, error) {
	switch task.LessonStatus {
	case "ready":
		return false, nil
	case "generating":
		if s.now().Sub(task.LessonUpdatedAt) < stuckAfter {
			return false, nil
		}
		waiting, err := q.HasActiveAgentGeneration(ctx, sqlc.HasActiveAgentGenerationParams{
			UserID: task.UserID, SubjectID: task.ID, Kind: "lesson", Generation: task.LessonUpdatedAt,
		})
		return !waiting, err
	default:
		return true, nil
	}
}

// DailyMinutes reads the learner’s study budget, with a default for users without a profile.
func DailyMinutes(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (int, error) {
	p, err := q.GetLearnerProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultMinutes, nil
	}
	if err != nil {
		return 0, err
	}
	return int(p.DailyMinutes), nil
}

// ProjectSchedule resolves a project's effective (dailyMinutes, studyDaysPerWeek, targetDate),
// falling back to learner_profiles and defaults (30 min, 7 days/week for legacy rows).
func ProjectSchedule(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) (int, int, *time.Time, error) {
	daily := defaultMinutes
	daysPerWeek := 7
	var target *time.Time

	p, err := q.GetLearnerProfile(ctx, userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil, err
	}
	if err == nil {
		if p.DailyMinutes > 0 {
			daily = int(p.DailyMinutes)
		}
		if p.Deadline != nil {
			t := *p.Deadline
			target = &t
		}
	}
	g, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil, err
	}
	if err == nil {
		if g.DailyMinutes.Valid && g.DailyMinutes.Int32 >= 15 {
			daily = int(g.DailyMinutes.Int32)
		}
		if g.StudyDaysPerWeek.Valid && g.StudyDaysPerWeek.Int32 >= 1 && g.StudyDaysPerWeek.Int32 <= 7 {
			daysPerWeek = int(g.StudyDaysPerWeek.Int32)
		}
		if g.TargetDate != nil {
			t := *g.TargetDate
			target = &t
		}
	}
	return daily, daysPerWeek, target, nil
}

// EstimatedFinish applies the daily study budget starting on the supplied local day (7 days/week).
func EstimatedFinish(today time.Time, remaining, dailyMinutes int) *openapi.Date {
	return EstimatedFinishWithSchedule(today, remaining, dailyMinutes, 7)
}

// EstimatedFinishWithSchedule projects finish date respecting studyDaysPerWeek (1..7).
func EstimatedFinishWithSchedule(today time.Time, remaining, dailyMinutes, studyDaysPerWeek int) *openapi.Date {
	if remaining <= 0 {
		return nil
	}
	if dailyMinutes <= 0 {
		dailyMinutes = defaultMinutes
	}
	sessions := (remaining + dailyMinutes - 1) / dailyMinutes
	span := planning.CalendarSpanForSessions(sessions, studyDaysPerWeek)
	return &openapi.Date{Time: today.AddDate(0, 0, span)}
}

func toAPIFeasibility(f planning.FeasibilityResult) api.PlanFeasibility {
	out := api.PlanFeasibility{
		Status:                    api.FeasibilityStatus(f.Status),
		EffectiveDailyMinutes:     f.EffectiveDailyMinutes,
		EffectiveStudyDaysPerWeek: f.EffectiveStudyDaysPerWk,
		RequiredMinutesMin:        f.RequiredMinutesMin,
		RequiredMinutesMax:        f.RequiredMinutesMax,
		AvailableMinutes:          f.AvailableMinutes,
		EstimatedSessions:         f.EstimatedSessions,
		EstimatedWeeksMin:         f.EstimatedWeeksMin,
		EstimatedWeeksMax:         f.EstimatedWeeksMax,
		CoveragePercent:           f.CoveragePercent,
		RecommendedDailyMinutes:   f.RecommendedDailyMinutes,
		SuggestedScopeMode:        api.ScopeMode(f.SuggestedScopeMode),
		RoadmapDetected:           f.RoadmapDetected,
		RoadmapPhasesCount:        f.RoadmapPhasesCount,
		TotalConceptsCount:        f.TotalConceptsCount,
		SolidConceptsCount:        f.SolidConceptsCount,
	}
	if f.EffectiveTargetDate != nil {
		out.EffectiveTargetDate = &openapi.Date{Time: *f.EffectiveTargetDate}
	}
	if f.RecommendedTargetDate != nil {
		out.RecommendedTargetDate = &openapi.Date{Time: *f.RecommendedTargetDate}
	}
	if f.RoadmapTitle != "" {
		out.RoadmapTitle = &f.RoadmapTitle
	}
	if f.RoadmapDurationHint != "" {
		out.RoadmapDurationHint = &f.RoadmapDurationHint
	}
	return out
}

func planSummary(row sqlc.Plan) api.Plan {
	scopeMode := api.ScopeMode(row.ScopeMode)
	if scopeMode == "" {
		scopeMode = api.ScopeModeFull
	}
	out := api.Plan{
		Id: row.ID, ProjectId: row.ProjectID, Status: api.PlanStatus(row.Status), ScopeMode: scopeMode,
		Error: textPointer(row.Error), Overview: textPointer(row.Overview),
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, Steps: []api.PlanStep{},
		DeferredTopics: []api.DeferredTopic{}, RecommendedResources: []api.RecommendedResource{},
	}
	if len(row.PlanMeta) > 0 {
		var meta planning.PlanMeta
		if json.Unmarshal(row.PlanMeta, &meta) == nil {
			for _, d := range meta.DeferredTopics {
				item := api.DeferredTopic{Title: d.Title}
				if d.PhaseTitle != "" {
					p := d.PhaseTitle
					item.PhaseTitle = &p
				}
				if d.Reason != "" {
					r := d.Reason
					item.Reason = &r
				}
				out.DeferredTopics = append(out.DeferredTopics, item)
			}
			for _, r := range meta.RecommendedResources {
				item := api.RecommendedResource{Title: r.Title}
				if r.Note != "" {
					n := r.Note
					item.Note = &n
				}
				if r.URL != "" {
					u := r.URL
					item.Url = &u
				}
				out.RecommendedResources = append(out.RecommendedResources, item)
			}
		}
	}
	return out
}

func loadSteps(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, planIDs []uuid.UUID) (map[uuid.UUID][]api.PlanStep, error) {
	out := make(map[uuid.UUID][]api.PlanStep, len(planIDs))
	if len(planIDs) == 0 {
		return out, nil
	}
	steps, err := q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: userID, PlanIds: planIDs})
	if err != nil {
		return nil, err
	}
	tasks, err := q.ListPlanTasks(ctx, sqlc.ListPlanTasksParams{UserID: userID, PlanIds: planIDs})
	if err != nil {
		return nil, err
	}
	feedbackRows, err := q.ListStepFeedbackByPlans(ctx, sqlc.ListStepFeedbackByPlansParams{UserID: userID, PlanIds: planIDs})
	if err != nil {
		return nil, err
	}
	feedbackByStep := make(map[uuid.UUID]*api.StepFeedback, len(feedbackRows))
	for _, row := range feedbackRows {
		feedbackByStep[row.StepID] = &api.StepFeedback{Rating: int(row.Rating), Comment: row.Comment, UpdatedAt: row.UpdatedAt}
	}
	byStep := make(map[uuid.UUID][]api.PlanTask, len(steps))
	for _, task := range tasks {
		byStep[task.StepID] = append(byStep[task.StepID], planTask(task))
	}
	for _, row := range steps {
		step := api.PlanStep{
			Id: row.ID, Position: int(row.Position), Title: row.Title, Summary: row.Summary,
			Status: api.Todo, CompletedAt: row.CompletedAt, ConceptIds: row.ConceptIds, Tasks: byStep[row.ID],
			Feedback: feedbackByStep[row.ID], PhaseTitle: textPointer(row.PhaseTitle),
		}
		if row.PhaseIndex.Valid {
			pi := int(row.PhaseIndex.Int32)
			step.PhaseIndex = &pi
		}
		if step.Tasks == nil {
			step.Tasks = []api.PlanTask{}
		}
		done := 0
		for _, task := range step.Tasks {
			step.Minutes += task.Minutes
			if task.DoneAt != nil {
				done++
			}
		}
		if done > 0 {
			step.Status = api.InProgress
			if done == len(step.Tasks) {
				step.Status = api.Done
			}
		}
		out[row.PlanID] = append(out[row.PlanID], step)
	}
	return out, nil
}

func planTask(task sqlc.ListPlanTasksRow) api.PlanTask {
	return api.PlanTask{
		Id: task.ID, StepId: task.StepID, Position: int(task.Position), Kind: api.TaskKind(task.Kind),
		Title: task.Title, Minutes: int(task.Minutes), DocumentId: uuidPointer(task.DocumentID), DoneAt: task.DoneAt,
	}
}

func taskDetail(ctx context.Context, q *sqlc.Queries, row sqlc.GetPlanTaskRow) (api.TaskDetail, error) {
	task := row.PlanTask
	nav, err := q.GetTaskNavigation(ctx, sqlc.GetTaskNavigationParams{ID: task.ID, UserID: task.UserID})
	if err != nil {
		return api.TaskDetail{}, err
	}
	feedback, feedbackErr := q.GetStepFeedback(ctx, sqlc.GetStepFeedbackParams{UserID: task.UserID, StepID: task.StepID})
	if feedbackErr != nil && !errors.Is(feedbackErr, pgx.ErrNoRows) {
		return api.TaskDetail{}, feedbackErr
	}
	out := api.TaskDetail{
		Id: task.ID, StepId: task.StepID, Position: int(task.Position), Kind: api.TaskKind(task.Kind),
		Title: task.Title, Minutes: int(task.Minutes), DocumentId: uuidPointer(task.DocumentID), DoneAt: task.DoneAt,
		ProjectId: row.ProjectID, ProjectTitle: row.ProjectTitle, StepTitle: row.StepTitle, StepPosition: int(row.StepPosition),
		TotalSteps: int(nav.TotalSteps), Focus: textPointer(task.Focus), Prompt: textPointer(task.Prompt),
		Note: textPointer(task.Note), Hint: textPointer(task.Hint), Solution: textPointer(task.Solution), LessonStatus: api.LessonStatusNone,
	}
	if feedbackErr == nil {
		out.StepFeedback = &api.StepFeedback{Rating: int(feedback.Rating), Comment: feedback.Comment, UpdatedAt: feedback.UpdatedAt}
	}
	if nav.PrevID != "" {
		id := uuid.MustParse(nav.PrevID)
		out.PrevTaskId = &id
	}
	if nav.NextID != "" {
		id := uuid.MustParse(nav.NextID)
		out.NextTaskId = &id
	}
	if task.Kind == "lesson" {
		out.LessonStatus = api.LessonStatus(task.LessonStatus)
		if task.LessonContent.Valid {
			cleaned := textnorm.UnwrapEscapedMarkdown(task.LessonContent.String)
			out.LessonContent = &cleaned
		}
		out.LessonError = textPointer(task.LessonError)
	}
	return out, nil
}

func textPointer(t pgtype.Text) *string {
	if t.Valid {
		return &t.String
	}
	return nil
}

func uuidPointer(u pgtype.UUID) *uuid.UUID {
	if u.Valid {
		id := uuid.UUID(u.Bytes)
		return &id
	}
	return nil
}

func missing(err error, replacement *apiError) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return replacement
	}
	return err
}
