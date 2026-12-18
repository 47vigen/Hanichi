package plan

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

func TestTodayAndEstimatedFinish(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	svc := NewService(pool, nil, nil)
	user := dbtest.User(t, svc.q, "today@example.com")
	other := dbtest.User(t, svc.q, "other@example.com")
	now := time.Date(2026, 12, 14, 23, 40, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	tehranYesterday := time.Date(2026, 12, 14, 19, 30, 0, 0, time.UTC)
	tehranToday := now.Add(-time.Hour)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	project := func(owner uuid.UUID, title string) uuid.UUID {
		t.Helper()
		p, err := svc.q.CreateProject(ctx, sqlc.CreateProjectParams{UserID: owner, Title: title, Goal: title})
		if err != nil {
			t.Fatal(err)
		}
		return p.ID
	}
	makePlan := func(projectID uuid.UUID, status string) uuid.UUID {
		t.Helper()
		p, err := svc.q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: projectID, UserID: user})
		if err != nil {
			t.Fatal(err)
		}
		exec("UPDATE plans SET status = $3, created_at = $4 WHERE id = $1 AND user_id = $2", p.ID, user, status, now.Add(-24*time.Hour))
		return p.ID
	}
	step := func(planID, projectID uuid.UUID, pos, minutes int32, done *time.Time) uuid.UUID {
		t.Helper()
		id, err := svc.q.InsertPlanStep(ctx, sqlc.InsertPlanStepParams{
			PlanID: planID, UserID: user, Position: pos, Title: "قدم", Summary: "مرور", ConceptIds: []uuid.UUID{},
		})
		if err != nil {
			t.Fatal(err)
		}
		err = svc.q.InsertPlanTask(ctx, sqlc.InsertPlanTaskParams{
			PlanID: planID, StepID: id, UserID: user, ProjectID: projectID, Position: 1,
			Kind: "recap", Title: "مرور", Minutes: minutes,
		})
		if err != nil {
			t.Fatal(err)
		}
		if done != nil {
			exec("UPDATE plan_tasks SET done_at = $3 WHERE step_id = $1 AND user_id = $2", id, user, done)
			if err := svc.q.RefreshStepCompletion(ctx, sqlc.RefreshStepCompletionParams{ID: id, UserID: user}); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}

	empty, err := svc.Today(ctx, user, defaultZone)
	if err != nil || empty.DailyMinutes != 30 || empty.Date.Format(time.DateOnly) != "2026-12-15" {
		t.Fatalf("default Today=%+v err=%v", empty, err)
	}
	if _, err := svc.q.UpsertLearnerProfile(ctx, sqlc.UpsertLearnerProfileParams{
		UserID: user, DailyMinutes: 60, StudyHabit: "moderate", PreferredTimes: []string{"night"},
		Seriousness: "career", Structure: "flexible", Methods: []string{"practice"}, KnownTopics: []string{},
	}); err != nil {
		t.Fatal(err)
	}

	main := project(user, "main")
	mainPlan := makePlan(main, "ready")
	doneStep := step(mainPlan, main, 1, 7, &tehranYesterday)
	nextStep := step(mainPlan, main, 2, 20, nil)
	extraStep := step(mainPlan, main, 3, 41, nil)
	second := project(user, "second")
	secondPlan := makePlan(second, "ready")
	secondNext := step(secondPlan, second, 1, 12, nil)
	step(secondPlan, second, 2, 12, nil)

	finished := project(user, "finished")
	step(makePlan(finished, "ready"), finished, 1, 5, &tehranToday)
	failed := project(user, "failed")
	makePlan(failed, "failed")
	generating := project(user, "generating")
	makePlan(generating, "generating")
	draft := project(user, "draft")
	processing := project(user, "processing")
	if _, err := svc.q.CreateSource(ctx, sqlc.CreateSourceParams{
		ProjectID: processing, UserID: user, Kind: "text", Title: "منبع", RawText: pgtype.Text{String: "متن", Valid: true},
	}); err != nil {
		t.Fatal(err)
	}
	assessing, assessed := project(user, "assessing"), project(user, "assessed")
	exec("INSERT INTO assessments (project_id, user_id, status) VALUES ($1,$3,'mapping'), ($2,$3,'completed')", assessing, assessed, user)
	project(other, "invisible")

	wantReasons := map[uuid.UUID]api.AttentionReason{
		finished: api.Finished, failed: api.PlanFailed, generating: api.PlanGenerating,
		draft: api.NeedsAssessment, processing: api.SourcesProcessing, assessing: api.AssessmentInProgress, assessed: api.NeedsPlan,
	}
	for _, tc := range []struct {
		zone, date    string
		items         []uuid.UUID
		planned, done int
	}{
		{defaultZone, "2026-12-15", []uuid.UUID{nextStep, secondNext, extraStep}, 73, 5},
		{"UTC", "2026-12-14", []uuid.UUID{doneStep, nextStep, secondNext, extraStep}, 80, 12},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			got, err := svc.Today(ctx, user, tc.zone)
			if err != nil || got.Date.Format(time.DateOnly) != tc.date || got.DailyMinutes != 60 || got.PlannedMinutes != tc.planned || got.DoneMinutes != tc.done {
				t.Fatalf("Today=%+v err=%v", got, err)
			}
			var items []uuid.UUID
			for _, item := range got.Items {
				items = append(items, item.Step.Id)
				if item.Step.Id == doneStep && (item.Step.Status != api.Done || item.CompletedSteps != 1) {
					t.Errorf("done item=%+v", item)
				}
			}
			if !reflect.DeepEqual(items, tc.items) {
				t.Errorf("items=%v want %v", items, tc.items)
			}
			reasons := make(map[uuid.UUID]api.AttentionReason)
			for _, row := range got.Attention {
				reasons[row.ProjectId] = row.Reason
			}
			if !reflect.DeepEqual(reasons, wantReasons) || len(got.Attention) != len(wantReasons) {
				t.Errorf("attention=%v want %v", reasons, wantReasons)
			}
		})
	}

	got, err := svc.Get(ctx, user, main)
	if err != nil || got.RemainingMinutes != 61 || got.TotalMinutes != 68 || got.CompletedSteps != 1 ||
		got.EstimatedFinish == nil || got.EstimatedFinish.Format(time.DateOnly) != "2026-12-16" {
		t.Fatalf("plan=%+v err=%v", got, err)
	}
	for _, id := range []uuid.UUID{finished, failed, generating} {
		got, err := svc.Get(ctx, user, id)
		if err != nil || got.EstimatedFinish != nil {
			t.Errorf("no estimated finish for plan %s: %+v %v", id, got, err)
		}
	}
}

func TestTodayProjectPriorities(t *testing.T) {
	pool := dbtest.New(t)
	svc := NewService(pool, nil, nil)
	user := dbtest.User(t, svc.q, "today-priorities@example.com")
	now := time.Now()
	svc.now = func() time.Time { return now }

	// Lower priorities are more recent (and some are pinned). Only the
	// top-priority project should fill the remaining five minutes.
	projects := []struct {
		urgency, importance api.PriorityLevel
		pinned              bool
	}{
		{api.PriorityLevelHigh, api.PriorityLevelHigh, false},
		{api.PriorityLevelHigh, api.PriorityLevelLow, false},
		{api.PriorityLevelNormal, api.PriorityLevelNormal, true},
		{api.PriorityLevelNormal, api.PriorityLevelNormal, false},
		{api.PriorityLevelLow, api.PriorityLevelLow, true},
	}
	var wantProjects []uuid.UUID
	for i, p := range projects {
		var id uuid.UUID
		err := pool.QueryRow(t.Context(), `
WITH project AS (
    INSERT INTO projects (user_id, title, goal, urgency, importance, created_at, pinned_at)
    VALUES ($1, 'Title', 'Goal', $2, $3, $4::timestamptz, CASE WHEN $5::boolean THEN $4::timestamptz END)
    RETURNING id
), plan AS (
    INSERT INTO plans (project_id, user_id, status, created_at)
    SELECT id, $1, 'ready', $4::timestamptz FROM project RETURNING id
), steps AS (
    INSERT INTO plan_steps (plan_id, user_id, position, title, summary)
    SELECT plan.id, $1, pos, 'Step', 'Summary' FROM plan CROSS JOIN generate_series(1, 2) pos
    RETURNING id, plan_id
), tasks AS (
    INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes)
    SELECT plan_id, id, $1, 1, 'recap', 'Recap', 5 FROM steps
)
SELECT id FROM project`, user, p.urgency, p.importance, now.Add(time.Duration(i-5)*time.Hour), p.pinned).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		wantProjects = append(wantProjects, id)
	}
	wantProjects = append(wantProjects, wantProjects[0])
	today, err := svc.Today(t.Context(), user, "UTC")
	if err != nil {
		t.Fatal(err)
	}
	var gotProjects []uuid.UUID
	for _, item := range today.Items {
		gotProjects = append(gotProjects, item.ProjectId)
		i := slices.Index(wantProjects, item.ProjectId)
		if i < 0 {
			t.Fatalf("unexpected Today project %s", item.ProjectId)
		}
		p := projects[i]
		if item.Urgency != p.urgency || item.Importance != p.importance {
			t.Errorf("Today priority = %s/%s, want %s/%s", item.Urgency, item.Importance, p.urgency, p.importance)
		}
	}
	if today.PlannedMinutes != 30 || !slices.Equal(gotProjects, wantProjects) || today.Items[len(today.Items)-1].Step.Position != 2 {
		t.Fatalf("Today projects = %v, want %v, planned minutes = %d", gotProjects, wantProjects, today.PlannedMinutes)
	}
}

func TestTodayRereads(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	svc := NewService(pool, nil, nil)
	svc.now = func() time.Time { return time.Date(2026, 12, 14, 23, 40, 0, 0, time.UTC) }
	user := dbtest.User(t, svc.q, "rereads@example.com")
	other := dbtest.User(t, svc.q, "other@example.com")
	quote := strings.Repeat("آ", 310)
	makeDoc := func(owner uuid.UUID) uuid.UUID {
		t.Helper()
		p, err := svc.q.CreateProject(ctx, sqlc.CreateProjectParams{UserID: owner, Title: "پروژه", Goal: "یادگیری"})
		if err != nil {
			t.Fatal(err)
		}
		source, err := svc.q.CreateSource(ctx, sqlc.CreateSourceParams{ProjectID: p.ID, UserID: owner, Kind: "text", Title: "منبع"})
		if err != nil {
			t.Fatal(err)
		}
		id, err := svc.q.InsertDocument(ctx, sqlc.InsertDocumentParams{
			UserID: owner, ProjectID: p.ID, SourceID: source, Position: 1, Title: "سند", Content: quote, CharCount: 310,
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	doc, otherDoc := makeDoc(user), makeDoc(other)
	insert := func(owner, document uuid.UUID, when time.Time, kind string, resolved bool) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		err := pool.QueryRow(ctx, `INSERT INTO annotations (user_id, project_id, document_id, kind, exact, start_offset, end_offset, created_at, resolved_at)
SELECT user_id, project_id, id, $3, $4, 0, 310, $5, CASE WHEN $6 THEN now() END
FROM documents WHERE id = $1 AND user_id = $2 RETURNING id`, document, owner, kind, quote, when, resolved).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	tehranMidnight := time.Date(2026, 12, 14, 20, 30, 0, 0, time.UTC)
	oldest := insert(user, doc, time.Date(2026, 12, 13, 23, 59, 0, 0, time.UTC), "reread", false)
	before := insert(user, doc, tehranMidnight.Add(-time.Microsecond), "reread", false)
	insert(user, doc, tehranMidnight, "reread", false)
	insert(user, doc, tehranMidnight.Add(-time.Hour), "reread", true)
	insert(user, doc, tehranMidnight.Add(-time.Hour), "weak", false)
	insert(other, otherDoc, tehranMidnight.Add(-48*time.Hour), "reread", false)

	var lesson, lessonReread uuid.UUID
	err := pool.QueryRow(ctx, `WITH plan AS (
	INSERT INTO plans (project_id, user_id) SELECT project_id, user_id FROM documents WHERE id = $1 RETURNING *
), step AS (
	INSERT INTO plan_steps (plan_id, user_id, position, title, summary)
	SELECT id, user_id, 1, 'قدم', 'خلاصه' FROM plan RETURNING *
)
INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes, lesson_status, lesson_content)
SELECT plan_id, id, user_id, 1, 'lesson', 'درس', 10, 'ready', $2 FROM step RETURNING id`, doc, quote).Scan(&lesson)
	if err != nil {
		t.Fatal(err)
	}
	err = pool.QueryRow(ctx, `INSERT INTO annotations (user_id, project_id, task_id, kind, exact, start_offset, end_offset, created_at)
SELECT t.user_id, p.project_id, t.id, 'reread', $2, 0, 310, $3
FROM plan_tasks t JOIN plans p ON p.id = t.plan_id WHERE t.id = $1 RETURNING annotations.id`,
		lesson, quote, tehranMidnight.Add(-time.Hour)).Scan(&lessonReread)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		zone string
		want []uuid.UUID
	}{
		{"UTC", []uuid.UUID{oldest}},
		{"Asia/Tehran", []uuid.UUID{oldest, lessonReread, before}},
	} {
		got, err := svc.Today(ctx, user, tc.zone)
		if err != nil || len(got.Rereads) != len(tc.want) {
			t.Fatalf("rereads for %s = %d, error = %v", tc.zone, len(got.Rereads), err)
		}
		for i, reread := range got.Rereads {
			if reread.AnnotationId != tc.want[i] || reread.Quote != strings.Repeat("آ", 300) || reread.ProjectTitle != "پروژه" {
				t.Fatalf("reread %d in %s = %+v", i, tc.zone, reread)
			}
			if reread.AnnotationId == lessonReread {
				if reread.TaskId == nil || *reread.TaskId != lesson || reread.TaskTitle == nil || *reread.TaskTitle != "درس" ||
					reread.DocumentId != nil || reread.DocumentTitle != nil {
					t.Fatalf("lesson reread = %+v", reread)
				}
			} else if reread.DocumentId == nil || *reread.DocumentId != doc || reread.DocumentTitle == nil || *reread.DocumentTitle != "سند" ||
				reread.TaskId != nil || reread.TaskTitle != nil {
				t.Fatalf("document reread = %+v", reread)
			}
		}
	}
	for i := range 10 {
		insert(user, doc, tehranMidnight.Add(-time.Duration(i+1)*time.Minute), "reread", false)
	}
	got, err := svc.Today(ctx, user, "Asia/Tehran")
	if err != nil || len(got.Rereads) != 10 || got.Rereads[0].AnnotationId != oldest {
		t.Fatalf("reread limit = %d, error = %v", len(got.Rereads), err)
	}
}
