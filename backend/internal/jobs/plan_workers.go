package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/assess"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/planning"
	"github.com/mahtifarahani/hanichi/backend/internal/roadmap"
	"github.com/mahtifarahani/hanichi/backend/internal/textnorm"
)

type PlanGenerateArgs struct {
	PlanID     uuid.UUID `json:"plan_id"`
	UserID     uuid.UUID `json:"user_id"`
	Generation time.Time `json:"generation"`
}

func (PlanGenerateArgs) Kind() string { return "plan_generate" }
func (PlanGenerateArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

type LessonGenerateArgs struct {
	TaskID     uuid.UUID `json:"task_id"`
	UserID     uuid.UUID `json:"user_id"`
	Generation time.Time `json:"generation"`
	Prefetch   bool      `json:"prefetch,omitempty"`
}

func (LessonGenerateArgs) Kind() string { return "lesson_generate" }
func (LessonGenerateArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

type PlanningRunner struct {
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
	AI      Completer
	Log     *slog.Logger
	Jobs    lessonEnqueuer
}

type PlanGenerateWorker struct {
	river.WorkerDefaults[PlanGenerateArgs]
	R *PlanningRunner
}

func (*PlanGenerateWorker) Timeout(*river.Job[PlanGenerateArgs]) time.Duration { return assessTimeout }

func (w *PlanGenerateWorker) Work(ctx context.Context, job *river.Job[PlanGenerateArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, a := w.R, job.Args
	plan, err := r.Queries.GetPlan(ctx, sqlc.GetPlanParams{ID: a.PlanID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err == nil && !currentGeneration(plan.Status, plan.UpdatedAt, a.Generation) {
		return nil
	}
	if err == nil {
		err = r.generatePlan(ctx, plan)
	}
	return r.generationResult(ctx, ai.Strong, a.PlanID, job.Attempt, job.MaxAttempts, err, func(ctx context.Context, msg string) error {
		return r.Queries.FailPlan(ctx, sqlc.FailPlanParams{ID: a.PlanID, UserID: a.UserID, UpdatedAt: a.Generation, Error: textVal(msg)})
	})
}

var errAssessmentChanged = errors.New("completed assessment is unavailable")

func (r *PlanningRunner) generatePlan(ctx context.Context, plan sqlc.Plan) error {
	userID, projectID := plan.UserID, plan.ProjectID
	assessment, err := r.Queries.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: projectID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && assessment.Status != "completed") {
		return errAssessmentChanged
	}
	if err != nil {
		return err
	}
	var result resultJSON
	if err := json.Unmarshal(assessment.Result, &result); err != nil {
		return err
	}
	goal, err := r.Queries.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID})
	if err != nil {
		return err
	}
	profile, err := r.profile(ctx, userID)
	if err != nil {
		return err
	}
	rows, err := r.Queries.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{AssessmentID: assessment.ID, UserID: userID})
	if err != nil {
		return err
	}
	keys := make(map[uuid.UUID]string, len(rows))
	conceptIDs := make(map[string]uuid.UUID, len(rows))
	conceptTitles := make(map[string]string, len(rows))
	for i, row := range rows {
		key := assess.Key(i)
		keys[row.ID], conceptIDs[key], conceptTitles[key] = key, row.ID, row.Title
	}
	concepts := make([]planning.Concept, 0, len(rows))
	for _, row := range rows {
		est := 60
		if row.EstMinutes.Valid {
			est = int(row.EstMinutes.Int32)
		}
		concept := planning.Concept{
			Key: keys[row.ID], Title: row.Title, Summary: row.Summary, SelfRating: row.SelfRating.String,
			PhaseIndex: int(row.PhaseIndex.Int32), PhaseTitle: row.PhaseTitle.String,
			EstMinutes: est, IsCore: row.IsCore,
			Mastery: row.Mastery.String, MasteryConfidence: row.MasteryConfidence.String,
			MasterySource: row.MasterySource, MasteryNote: row.MasteryNote.String, Analogy: row.Analogy.String,
		}
		for _, id := range row.PrerequisiteIds {
			if key, ok := keys[id]; ok {
				concept.Prerequisites = append(concept.Prerequisites, key)
			}
		}
		concepts = append(concepts, concept)
	}
	level := planning.Assessment{Level: result.Level, Summary: result.Summary, Gaps: result.Gaps}
	if result.StartConceptID != nil {
		level.StartConcept = keys[*result.StartConceptID]
	}
	docRows, err := r.Queries.ListPlanningDocuments(ctx, sqlc.ListPlanningDocumentsParams{ProjectID: projectID, UserID: userID})
	if err != nil {
		return err
	}
	documents := make([]planning.Document, 0, len(docRows))
	documentIDs := make(map[int]uuid.UUID, len(docRows))
	refChars := 0
	for _, row := range docRows {
		documents = append(documents, planning.Document{
			Position: int(row.Position), Title: row.Title, CharCount: int(row.CharCount),
			Lang: row.Lang.String, URL: row.Url.String, Headings: row.Headings,
		})
		documentIDs[int(row.Position)] = row.ID
		refChars += int(row.CharCount)
	}

	parsedRoadmap, err := r.loadRoadmap(ctx, userID, projectID, goal.Goal)
	if err != nil {
		return err
	}

	tehran, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return err
	}
	today := plan.UpdatedAt.In(tehran)

	// Apply per-project schedule overrides onto profile.
	daily := profile.DailyMinutes
	if daily < 15 {
		daily = planning.DefaultDailyMinutes
	}
	if goal.DailyMinutes.Valid && goal.DailyMinutes.Int32 >= 15 {
		daily = int(goal.DailyMinutes.Int32)
	}
	profile.DailyMinutes = daily

	daysPerWeek := planning.DefaultDaysPerWeek
	if goal.StudyDaysPerWeek.Valid && goal.StudyDaysPerWeek.Int32 >= 1 && goal.StudyDaysPerWeek.Int32 <= 7 {
		daysPerWeek = int(goal.StudyDaysPerWeek.Int32)
	}
	var targetDate *time.Time
	if goal.TargetDate != nil {
		t := *goal.TargetDate
		targetDate = &t
		profile.Deadline = t.Format(time.DateOnly)
	} else if profile.Deadline != "" {
		if parsed, parseErr := time.Parse(time.DateOnly, profile.Deadline); parseErr == nil {
			targetDate = &parsed
		}
	}

	scopeMode := plan.ScopeMode
	if scopeMode == "" {
		scopeMode = planning.ScopeFull
	}
	feas := planning.EstimateFeasibility(planning.FeasibilityInput{
		Today:            today,
		DailyMinutes:     daily,
		StudyDaysPerWeek: daysPerWeek,
		TargetDate:       targetDate,
		Roadmap:          parsedRoadmap,
		Concepts:         concepts,
		RefDocsChars:     refChars,
	})
	targetSessions := planning.TargetSessionsForScope(feas, scopeMode)

	var phases []roadmap.Phase
	phaseTitles := map[int]string{}
	if parsedRoadmap != nil && parsedRoadmap.HasStructure {
		phases = parsedRoadmap.Phases
		for _, ph := range phases {
			phaseTitles[ph.Index] = ph.Title
		}
	}
	batches := planning.BuildBatches(targetSessions, phases)

	// Determine which phases are non-mastered (required unless scopeMode is core_first).
	phaseMastered := map[int]bool{}
	phaseHasConcept := map[int]bool{}
	for _, c := range concepts {
		if c.PhaseIndex <= 0 {
			continue
		}
		if !phaseHasConcept[c.PhaseIndex] {
			phaseHasConcept[c.PhaseIndex] = true
			phaseMastered[c.PhaseIndex] = true
		}
		if !assess.IsMasteredForSkip(c.Mastery, c.MasteryConfidence, c.MasterySource) {
			phaseMastered[c.PhaseIndex] = false
		}
	}
	requiredForBatch := func(b planning.BatchSpec) []int {
		if scopeMode == planning.ScopeCoreFirst || len(b.PhaseIndices) == 0 {
			return nil
		}
		var req []int
		for _, idx := range b.PhaseIndices {
			if phaseHasConcept[idx] && phaseMastered[idx] {
				continue
			}
			req = append(req, idx)
		}
		return req
	}

	feedback, err := planning.LoadRecentFeedback(ctx, r.Queries, userID, projectID)
	if err != nil {
		return err
	}
	preferences := planning.PlanPreferences{Urgency: goal.Urgency, Importance: goal.Importance, RecentStepFeedback: feedback}
	dateStr := today.Format(time.DateOnly)

	// Batch 1 (or single-call plan when targetSessions <= 36).
	b1 := batches[0]
	b1Max := min(planning.MaxSteps, max(b1.TargetSteps+8, 12))
	if len(batches) == 1 {
		b1Max = planning.MaxSteps
	}
	b1Budget := &planning.PlanBudget{
		DailyMinutes:      daily,
		StudyDaysPerWeek:  daysPerWeek,
		TargetDate:        profile.Deadline,
		ScopeMode:         scopeMode,
		FeasibilityStatus: feas.Status,
		TargetSessions:    b1.TargetSteps,
		MaxSteps:          b1Max,
		AssignedPhases:    b1.PhaseIndices,
		BatchPart:         b1.PartIndex,
		TotalParts:        b1.TotalParts,
	}
	var roadmapSummary string
	if parsedRoadmap != nil && parsedRoadmap.HasStructure {
		roadmapSummary = roadmap.FormatForPrompt(*parsedRoadmap, 24000)
	}
	b1Opts := planning.PlanOptions{
		Budget:         b1Budget,
		Roadmap:        subsetRoadmap(parsedRoadmap, b1.PhaseIndices, len(batches) > 1),
		RoadmapSummary: roadmapSummary,
	}

	out, err := ai.CompleteJSON(ctx, r.AI, userID, ai.Strong, ai.Request{
		Kind: "plan", SubjectID: plan.ID, ProjectID: projectID,
		System:    planning.PlanSystem,
		User:      planning.PlanPromptWithOptions(goal.Goal, dateStr, profile, level, concepts, documents, preferences, b1Opts),
		JSON:      planning.PlanSchema,
		MaxTokens: planning.PlanTokens,
	}, func(out *planning.Output) error {
		if err := planning.NormalizeWithOptions(out, conceptIDs, documentIDs, planning.NormalizeOptions{
			MaxSteps:       b1Max,
			RequiredPhases: requiredForBatch(b1),
			PhaseTitles:    phaseTitles,
		}); err != nil {
			return err
		}
		planning.HumanizeKeys(out, conceptTitles)
		return nil
	})
	if err != nil {
		return err
	}

	// Continuation batches 2..N for large plans (37..96 steps). Uses BatchContinuation=true so
	// Batch 1's quota reservation covers the whole plan.
	for _, b := range batches[1:] {
		if len(out.Steps) >= planning.MaxSteps {
			break
		}
		remainingCap := planning.MaxSteps - len(out.Steps)
		bMax := min(remainingCap, max(b.TargetSteps+6, 10))
		prevSummary := recentStepSummaries(out.Steps, 8)
		bBudget := &planning.PlanBudget{
			DailyMinutes:      daily,
			StudyDaysPerWeek:  daysPerWeek,
			TargetDate:        profile.Deadline,
			ScopeMode:         scopeMode,
			FeasibilityStatus: feas.Status,
			TargetSessions:    min(b.TargetSteps, remainingCap),
			MaxSteps:          bMax,
			AssignedPhases:    b.PhaseIndices,
			BatchPart:         b.PartIndex,
			TotalParts:        b.TotalParts,
		}
		bOpts := planning.PlanOptions{
			Budget:               bBudget,
			Roadmap:              subsetRoadmap(parsedRoadmap, b.PhaseIndices, true),
			PreviousStepsSummary: prevSummary,
		}
		partKind := fmt.Sprintf("plan_part_%d", b.PartIndex)
		partOut, err := ai.CompleteJSON(ctx, r.AI, userID, ai.Strong, ai.Request{
			Kind:              partKind,
			SubjectID:         plan.ID,
			ProjectID:         projectID,
			BatchContinuation: true,
			System:            planning.PlanSystem,
			User:              planning.PlanBatchPrompt(goal.Goal, dateStr, profile, level, concepts, documents, preferences, bOpts),
			JSON:              planning.PlanBatchSchema,
			MaxTokens:         planning.PlanTokens,
		}, func(bo *planning.BatchOutput) error {
			steps, normErr := planning.NormalizeSteps(bo.Steps, conceptIDs, documentIDs, planning.NormalizeOptions{
				MaxSteps:       bMax,
				RequiredPhases: requiredForBatch(b),
				PhaseTitles:    phaseTitles,
			})
			if normErr != nil {
				return normErr
			}
			tmp := planning.Output{Steps: steps}
			planning.HumanizeKeys(&tmp, conceptTitles)
			bo.Steps = tmp.Steps
			return nil
		})
		if err != nil {
			return err
		}
		out.Steps = append(out.Steps, partOut.Steps...)
	}

	// Ensure external roadmap resources aren't accidentally dropped by the LLM.
	if parsedRoadmap != nil && len(parsedRoadmap.Resources) > 0 {
		out.RecommendedResources = mergeResources(out.RecommendedResources, parsedRoadmap.Resources)
	}

	return r.commitPlan(ctx, plan, assessment.ID, daily, parsedRoadmap, out)
}

func (r *PlanningRunner) commitPlan(ctx context.Context, plan sqlc.Plan, assessmentID uuid.UUID, dailyMinutes int, rm *roadmap.ParsedRoadmap, out planning.Output) error {
	meta := planning.PlanMeta{
		DeferredTopics:       out.DeferredTopics,
		RecommendedResources: out.RecommendedResources,
	}
	if rm != nil && rm.HasStructure {
		meta.RoadmapTitle = rm.Title
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return err
	}

	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		q := r.Queries.WithTx(tx)
		id, userID := plan.ID, plan.UserID
		_, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: plan.ProjectID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		current, err := q.LockPlan(ctx, sqlc.LockPlanParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !currentGeneration(current.Status, current.UpdatedAt, plan.UpdatedAt)) {
			return nil
		}
		if err != nil {
			return err
		}
		assessment, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: plan.ProjectID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (assessment.ID != assessmentID || assessment.Status != "completed")) {
			return errAssessmentChanged
		}
		if err != nil {
			return err
		}

		// Non-destructive rebuild commit: archive feedback & replace old steps only now that generation succeeded.
		hadOldSteps, err := q.HasPlanSteps(ctx, sqlc.HasPlanStepsParams{PlanID: id, UserID: userID})
		if err != nil {
			return err
		}
		if hadOldSteps {
			if err := q.ArchivePlanStepFeedback(ctx, sqlc.ArchivePlanStepFeedbackParams{PlanID: id, UserID: userID}); err != nil {
				return err
			}
			if err := q.DeletePlanSteps(ctx, sqlc.DeletePlanStepsParams{PlanID: id, UserID: userID}); err != nil {
				return err
			}
		}

		for i, step := range out.Steps {
			stepID, err := q.InsertPlanStep(ctx, sqlc.InsertPlanStepParams{
				PlanID: id, UserID: userID, Position: int32(i + 1), Title: step.Title, Summary: step.Summary, ConceptIds: step.ConceptIDs,
				PhaseIndex: int4Val(step.PhaseIndex), PhaseTitle: textVal(step.PhaseTitle),
			})
			if err != nil {
				return err
			}
			for j, task := range step.Tasks {
				if err := q.InsertPlanTask(ctx, sqlc.InsertPlanTaskParams{
					StepID: stepID, PlanID: id, UserID: userID, ProjectID: plan.ProjectID, Position: int32(j + 1),
					Kind: task.Kind, Title: task.Title, Minutes: int32(task.Minutes),
					DocumentID: pgtype.UUID{Bytes: task.DocumentID, Valid: task.DocumentID != uuid.Nil},
					Focus:      textVal(task.Focus), Prompt: textVal(task.Prompt), Hint: textVal(task.Hint), Solution: textVal(task.Solution),
				}); err != nil {
					return err
				}
			}
		}
		if err := q.CompletePlan(ctx, sqlc.CompletePlanParams{
			ID: id, UserID: userID, Overview: textVal(out.Overview),
			PlanMeta:               metaJSON,
			InitialDailyGoalMinutes: int4Val(dailyMinutes),
			RefreshCreatedAt:       pgtype.Bool{Bool: hadOldSteps, Valid: true},
		}); err != nil {
			return err
		}
		if _, err := q.SetProjectStatus(ctx, sqlc.SetProjectStatusParams{ID: plan.ProjectID, UserID: userID, Status: "planned"}); err != nil {
			return err
		}
		return PrefetchLessons(ctx, tx, q, r.Jobs, sqlc.LockUpcomingLessonsParams{
			PlanID: id, UserID: userID, FirstStepOnly: true,
		})
	})
}

func (r *PlanningRunner) loadRoadmap(ctx context.Context, userID, projectID uuid.UUID, goal string) (*roadmap.ParsedRoadmap, error) {
	docs, err := r.Queries.ListRoadmapDocuments(ctx, sqlc.ListRoadmapDocumentsParams{ProjectID: projectID, UserID: userID})
	if err != nil {
		return nil, err
	}
	for _, d := range docs {
		if d.Role != "roadmap" && d.CharCount > 40000 {
			continue
		}
		p := roadmap.Parse(d.Content)
		if p.HasStructure {
			return &p, nil
		}
	}
	if p := roadmap.Parse(goal); p.HasStructure {
		return &p, nil
	}
	return nil, nil
}

func subsetRoadmap(rm *roadmap.ParsedRoadmap, phaseIndices []int, split bool) *roadmap.ParsedRoadmap {
	if rm == nil || !rm.HasStructure {
		return nil
	}
	if !split || len(phaseIndices) == 0 {
		return rm
	}
	want := make(map[int]bool, len(phaseIndices))
	for _, idx := range phaseIndices {
		want[idx] = true
	}
	sub := *rm
	sub.Phases = nil
	for _, ph := range rm.Phases {
		if want[ph.Index] {
			sub.Phases = append(sub.Phases, ph)
		}
	}
	return &sub
}

func recentStepSummaries(steps []planning.Step, n int) []string {
	if len(steps) == 0 {
		return nil
	}
	start := max(0, len(steps)-n)
	out := make([]string, 0, len(steps)-start)
	for i := start; i < len(steps); i++ {
		s := steps[i]
		if s.PhaseTitle != "" {
			out = append(out, fmt.Sprintf("Step %d [%s]: %s", i+1, s.PhaseTitle, s.Title))
		} else {
			out = append(out, fmt.Sprintf("Step %d: %s", i+1, s.Title))
		}
	}
	return out
}

func mergeResources(modelRes []planning.RecommendedResource, rmRes []roadmap.Resource) []planning.RecommendedResource {
	seen := make(map[string]bool, len(modelRes))
	out := append([]planning.RecommendedResource(nil), modelRes...)
	for _, r := range out {
		seen[strings.ToLower(strings.TrimSpace(r.Title))] = true
	}
	for _, r := range rmRes {
		k := strings.ToLower(strings.TrimSpace(r.Title))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, planning.RecommendedResource{Title: r.Title, Note: r.Note, URL: r.URL})
	}
	return out
}

type lessonEnqueuer interface {
	EnqueueLesson(context.Context, pgx.Tx, LessonGenerateArgs) error
}

// PrefetchLessons starts eligible lessons in the caller's transaction. Callers hold
// the project lock so progress changes cannot move the window while it is selected.
func PrefetchLessons(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, enq lessonEnqueuer, params sqlc.LockUpcomingLessonsParams, taskIDs ...uuid.UUID) error {
	var lessons []sqlc.LockUpcomingLessonsRow
	var err error
	if len(taskIDs) == 0 {
		lessons, err = q.LockUpcomingLessons(ctx, params)
	} else {
		var selected []sqlc.LockMCPLessonsRow
		selected, err = q.LockMCPLessons(ctx, sqlc.LockMCPLessonsParams{
			UserID: params.UserID, PlanID: params.PlanID, TaskIds: taskIDs,
		})
		for _, task := range selected {
			lessons = append(lessons, sqlc.LockUpcomingLessonsRow(task))
		}
	}
	if err != nil {
		return err
	}
	for _, lesson := range lessons {
		if lesson.LessonStatus != "none" && lesson.LessonStatus != "failed" {
			continue
		}
		task, err := q.BeginLesson(ctx, sqlc.BeginLessonParams{ID: lesson.ID, UserID: params.UserID})
		if err != nil {
			return err
		}
		if err := enq.EnqueueLesson(ctx, tx, LessonGenerateArgs{
			TaskID: task.ID, UserID: task.UserID, Generation: task.LessonUpdatedAt, Prefetch: true,
		}); err != nil {
			return err
		}
	}
	return nil
}

type LessonGenerateWorker struct {
	river.WorkerDefaults[LessonGenerateArgs]
	R *PlanningRunner
}

func (*LessonGenerateWorker) Timeout(*river.Job[LessonGenerateArgs]) time.Duration {
	return assessTimeout
}

func (w *LessonGenerateWorker) Work(ctx context.Context, job *river.Job[LessonGenerateArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	r, a := w.R, job.Args
	row, err := r.Queries.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: a.TaskID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	task := row.PlanTask
	if err == nil && (task.Kind != "lesson" || !currentGeneration(task.LessonStatus, task.LessonUpdatedAt, a.Generation)) {
		return nil
	}
	finish := sqlc.FinishLessonParams{ID: a.TaskID, UserID: a.UserID, LessonUpdatedAt: a.Generation}
	if err == nil {
		var lesson string
		lesson, err = r.generateLesson(ctx, row)
		if a.Prefetch && (errors.Is(err, ai.ErrNotConfigured) || errors.Is(err, ai.ErrQuotaExceeded)) {
			finish.LessonStatus = "none"
			return r.Queries.FinishLesson(ctx, finish)
		}
		if err == nil {
			finish.LessonStatus, finish.LessonContent = "ready", textVal(lesson)
			// The conditional UPDATE locks the row and rechecks the generation atomically.
			err = r.Queries.FinishLesson(ctx, finish)
		}
	}
	return r.generationResult(ctx, ai.Medium, a.TaskID, job.Attempt, job.MaxAttempts, err, func(ctx context.Context, msg string) error {
		finish.LessonStatus, finish.LessonContent, finish.LessonError = "failed", pgtype.Text{}, textVal(msg)
		return r.Queries.FinishLesson(ctx, finish)
	})
}

func (r *PlanningRunner) generateLesson(ctx context.Context, row sqlc.GetPlanTaskRow) (string, error) {
	task := row.PlanTask
	profile, err := r.profile(ctx, task.UserID)
	if err != nil {
		return "", err
	}
	input := planning.LessonInput{
		Goal: row.ProjectGoal, Profile: profile,
		PhaseTitle: row.PhaseTitle.String, StepTitle: row.StepTitle,
		StepSummary: row.StepSummary, TaskTitle: task.Title,
		TargetMinutes: int(task.Minutes), Focus: task.Focus.String,
	}
	if rm, rmErr := r.loadRoadmap(ctx, task.UserID, row.ProjectID, row.ProjectGoal); rmErr == nil && rm != nil && rm.HasStructure {
		var approachParts []string
		if rm.Intro != "" {
			approachParts = append(approachParts, rm.Intro)
		}
		if len(rm.PracticeLoop) > 0 {
			approachParts = append(approachParts, "Practice workflow: "+strings.Join(rm.PracticeLoop, " → "))
		}
		input.Approach = planning.Clip(strings.Join(approachParts, "\n"), 1200)
		if row.PhaseIndex.Valid {
			pi := int(row.PhaseIndex.Int32)
			for _, ph := range rm.Phases {
				if ph.Index == pi && len(ph.ReviewQuestions) > 0 {
					input.PhaseQuestions = ph.ReviewQuestions
					break
				}
			}
		}
	}
	assessment, err := r.Queries.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{ProjectID: row.ProjectID, UserID: task.UserID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if assessment.Status == "completed" {
		var result resultJSON
		if err := json.Unmarshal(assessment.Result, &result); err != nil {
			return "", err
		}
		input.Level = result.Level
	}
	if query := lessonSearchQuery(task.Title, task.Focus.String); query != "" {
		rows, err := r.Queries.SearchChunks(ctx, sqlc.SearchChunksParams{
			UserID: task.UserID, ProjectID: row.ProjectID, Query: query, MaxResults: 20,
		})
		if err != nil {
			return "", err
		}
		remaining := planning.LessonBudget
		for _, chunk := range rows {
			title, heading := planning.Clip(chunk.DocumentTitle, 180), planning.Clip(chunk.HeadingPath, 180)
			overhead := utf8.RuneCountInString(title) + utf8.RuneCountInString(heading) + 50
			if remaining <= overhead {
				break
			}
			content := planning.Clip(chunk.Content, remaining-overhead)
			input.Excerpts = append(input.Excerpts, planning.Excerpt{Document: title, Heading: heading, Content: content})
			remaining -= overhead + utf8.RuneCountInString(content)
		}
	}
	input.RecentStepFeedback, err = planning.LoadRecentFeedback(ctx, r.Queries, task.UserID, row.ProjectID)
	if err != nil {
		return "", err
	}
	req := ai.Request{Kind: "lesson", SubjectID: task.ID, Title: "درس: " + task.Title, ProjectID: row.ProjectID, System: planning.LessonSystem, User: planning.LessonPrompt(input), MaxTokens: planning.LessonTokens}
	for range 2 {
		callCtx, cancel := context.WithTimeout(ctx, ai.JSONCallTimeout)
		res, err := r.AI.Complete(callCtx, task.UserID, ai.Medium, req)
		cancel()
		if err != nil {
			return "", err
		}
		if res.Truncated {
			req.MaxTokens *= 2
			continue
		}
		if lesson := strings.TrimSpace(textnorm.UnwrapEscapedMarkdown(res.Text)); lesson != "" {
			return lesson, nil
		}
		return "", &ai.InvalidOutputError{Reason: "the lesson was empty"}
	}
	return "", &ai.InvalidOutputError{Reason: "the lesson was cut off at the token limit"}
}

func lessonSearchQuery(title, focus string) string {
	words := strings.FieldsFunc(strings.ToLower(title+" "+focus), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) && r != '_'
	})
	seen := make(map[string]bool)
	terms := make([]string, 0, 32)
	for _, word := range words {
		if utf8.RuneCountInString(word) < 2 || seen[word] {
			continue
		}
		seen[word] = true
		terms = append(terms, `"`+planning.Clip(word, 64)+`"`)
		if len(terms) == cap(terms) {
			break
		}
	}
	return strings.Join(terms, " OR ")
}

func (r *PlanningRunner) profile(ctx context.Context, userID uuid.UUID) (planning.Profile, error) {
	p, err := r.Queries.GetLearnerProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return planning.Profile{DailyMinutes: 30}, nil
	}
	if err != nil {
		return planning.Profile{}, err
	}
	out := planning.Profile{
		DailyMinutes: int(p.DailyMinutes), KnownTopics: p.KnownTopics, PreferredTimes: p.PreferredTimes,
		StudyHabit: p.StudyHabit, Seriousness: p.Seriousness, Structure: p.Structure, Methods: p.Methods,
	}
	if p.Deadline != nil {
		out.Deadline = p.Deadline.Format(time.DateOnly)
	}
	return out, nil
}

func currentGeneration(status string, registered, queued time.Time) bool {
	return status == "generating" && registered.Equal(queued)
}

func (r *PlanningRunner) generationResult(ctx context.Context, tier ai.Tier, id uuid.UUID, attempt, maxAttempts int, err error, fail func(context.Context, string) error) error {
	if parked := ParkForAgent(err); parked != nil {
		return parked
	}
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return ctx.Err()
	}
	msg, cause, aiErr := assessFailureMessage(err)
	if tier == ai.Medium {
		switch {
		case errors.Is(err, ai.ErrNotConfigured):
			msg = "برای مدل متوسط هنوز کلیدی تنظیم نشده است؛ کلید API خودتان را وارد کنید."
		case errors.Is(err, ai.ErrQuotaExceeded):
			msg = "سهمیه‌ی رایگان امروز برای مدل متوسط تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید."
		}
	}
	if errors.Is(err, errAssessmentChanged) {
		msg, cause, aiErr = "سنجش سطح تغییر کرده است؛ پس از تکمیل سنجش دوباره تلاش کنید.", "assessment_changed", true
	}
	if !aiErr {
		if attempt < maxAttempts {
			return err
		}
		msg, cause = "ساخت برنامه یا درس ناموفق بود؛ دوباره تلاش کنید.", "worker_error"
	}
	saveCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if saveErr := fail(saveCtx, msg); saveErr != nil {
		return saveErr
	}
	r.Log.Warn("learning generation failed", "id", id, "tier", tier, "cause", cause)
	if !aiErr {
		return err
	}
	return nil
}
