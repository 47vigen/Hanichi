package jobs

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/planning"
)

const planReply = `{"overview":"آموزش کش","steps":[{"title":"کش", "summary":"کار با کش", "conceptKeys":["c1","missing"], "tasks":[
{"kind":"read","title":"QueryClient","minutes":8,"documentPosition":1,"focus":"ساختار کش","prompt":"","hint":"","solution":""},
{"kind":"lesson","title":"QueryClient","minutes":10,"documentPosition":-1,"focus":"cache","prompt":"","hint":"","solution":""},
{"kind":"recap","title":"مرور","minutes":3,"documentPosition":-1,"focus":"","prompt":"مرور کنید","hint":"","solution":""}
]}]}`

func seedPlan(t *testing.T, e *assessEnv) (sqlc.Plan, *PlanningRunner) {
	t.Helper()
	ctx := context.Background()
	id := e.newAssessment("grading")
	e.addConcepts(id, "some")
	n, err := e.q.CompleteAssessment(ctx, sqlc.CompleteAssessmentParams{
		ID: id, UserID: e.user, Result: []byte(`{"level":"intermediate","summary":"سطح","gaps":["کش"]}`),
	})
	if err != nil || n != 1 {
		t.Fatalf("complete assessment: %d %v", n, err)
	}
	p, err := e.q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: e.project, UserID: e.user})
	if err != nil {
		t.Fatal(err)
	}
	inserter, err := NewInserter(e.runner.Pool, discard)
	if err != nil {
		t.Fatal(err)
	}
	return p, &PlanningRunner{Pool: e.runner.Pool, Queries: e.q, AI: e.fake, Log: discard, Jobs: inserter}
}

func TestPlanPrefetchesFirstStepLessons(t *testing.T) {
	for _, tc := range []struct {
		name, firstStepTasks string
		want                 []string
	}{
		{"caps the window", `, {"kind":"lesson","title":"Second","minutes":10}, {"kind":"lesson","title":"Third","minutes":10}`, []string{"First", "Second"}},
		{"stays in the first step", "", []string{"First"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			reply := `{"overview":"Plan","steps":[
				{"title":"Start","tasks":[{"kind":"recap","title":"Recap","minutes":5},{"kind":"lesson","title":"First","minutes":10}` + tc.firstStepTasks + `]},
				{"title":"Next","tasks":[{"kind":"lesson","title":"Later","minutes":10}]}
			]}`
			e := newAssessEnv(t, reply)
			p, runner := seedPlan(t, e)
			args := PlanGenerateArgs{PlanID: p.ID, UserID: e.user, Generation: p.UpdatedAt}
			worker := &PlanGenerateWorker{R: runner}
			for range 2 {
				if err := worker.Work(ctx, job(args)); err != nil {
					t.Fatal(err)
				}
			}

			rows, err := runner.Pool.Query(ctx, "SELECT args FROM river_job WHERE kind = 'lesson_generate' ORDER BY id")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var titles []string
			for rows.Next() {
				var raw []byte
				var lesson LessonGenerateArgs
				if err := rows.Scan(&raw); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(raw, &lesson); err != nil {
					t.Fatal(err)
				}
				task, err := e.q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: lesson.TaskID, UserID: lesson.UserID})
				if err != nil {
					t.Fatal(err)
				}
				if !lesson.Prefetch || !currentGeneration(task.PlanTask.LessonStatus, task.PlanTask.LessonUpdatedAt, lesson.Generation) {
					t.Fatalf("queued lesson=%+v task=%+v", lesson, task.PlanTask)
				}
				titles = append(titles, task.PlanTask.Title)
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(titles, tc.want) {
				t.Fatalf("queued lessons=%v want %v", titles, tc.want)
			}
		})
	}
}

func TestPlanGenerateWorker(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replies []any
		budgets []int
		status  string
		stale   bool
	}{
		{"success", []any{planReply}, []int{32768}, "ready", false},
		{"repair", []any{`{"overview":" ","steps":[]}`, planReply}, []int{32768, 32768}, "ready", false},
		{"truncation", []any{ai.Response{Text: `{"overview":`, Truncated: true}, planReply}, []int{32768, 65536}, "ready", false},
		{"invalid", []any{"garbage", "still garbage"}, []int{32768, 32768}, "failed", false},
		{"quota", []any{ai.ErrQuotaExceeded}, []int{32768}, "failed", false},
		{"stale", nil, nil, "generating", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			e := newAssessEnv(t, tc.replies...)
			p, runner := seedPlan(t, e)
			src := e.source(t, "text", "QueryClient docs", "# QueryClient\n\nThe QueryClient manages the cache. This excerpt appears in the lesson.")
			if err := (&IngestWorker{Pool: runner.Pool, Queries: e.q, Log: discard}).Work(ctx, job(IngestArgs{SourceID: src, UserID: e.user})); err != nil {
				t.Fatal(err)
			}
			args := PlanGenerateArgs{PlanID: p.ID, UserID: e.user, Generation: p.UpdatedAt}
			if tc.stale {
				args.Generation = args.Generation.Add(-time.Minute)
			}
			worker := &PlanGenerateWorker{R: runner}
			if err := worker.Work(ctx, job(args)); err != nil {
				t.Fatal(err)
			}
			got, err := e.q.GetPlan(ctx, sqlc.GetPlanParams{ID: p.ID, UserID: e.user})
			if err != nil || got.Status != tc.status || got.Error.Valid != (tc.status == "failed") {
				t.Fatalf("plan=%+v err=%v", got, err)
			}
			if len(e.fake.reqs) != len(tc.budgets) {
				t.Fatalf("calls=%d want %d", len(e.fake.reqs), len(tc.budgets))
			}
			for i, want := range tc.budgets {
				if req := e.fake.reqs[i]; req.MaxTokens != want || req.JSON == nil || e.fake.tiers[i] != ai.Strong {
					t.Errorf("call %d: tokens=%d tier=%s schema=%v", i, req.MaxTokens, e.fake.tiers[i], req.JSON != nil)
				}
			}
			if tc.status == "ready" {
				if !strings.Contains(e.fake.reqs[0].User, "QueryClient docs") || !strings.Contains(e.fake.reqs[0].User, "intermediate") {
					t.Error("plan prompt is missing document or assessment")
				}
				if tc.name == "repair" && !strings.Contains(e.fake.reqs[1].User, "overview must contain") {
					t.Error("repair omitted the validation reason")
				}
				steps, err := e.q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: e.user, PlanIds: []uuid.UUID{p.ID}})
				if err != nil || len(steps) != 1 || len(steps[0].ConceptIds) != 1 {
					t.Fatalf("steps=%+v err=%v", steps, err)
				}
				tasks, err := e.q.ListPlanTasks(ctx, sqlc.ListPlanTasksParams{UserID: e.user, PlanIds: []uuid.UUID{p.ID}})
				if err != nil || len(tasks) != 3 || tasks[0].Kind != "read" || !tasks[0].DocumentID.Valid {
					t.Fatalf("tasks=%+v err=%v", tasks, err)
				}
				project, err := e.q.GetProject(ctx, sqlc.GetProjectParams{ID: e.project, UserID: e.user})
				if err != nil || project.Status != "planned" {
					t.Fatalf("project status=%s err=%v", project.Status, err)
				}
				if err := worker.Work(ctx, job(args)); err != nil || len(e.fake.reqs) != len(tc.budgets) {
					t.Fatalf("replayed ready plan called model or errored: %v", err)
				}
			}
		})
	}
}

func TestPlanAndLessonWorkersUseRecentFeedback(t *testing.T) {
	ctx := t.Context()
	e := newAssessEnv(t, planReply, "# درس بعدی")
	old, runner := seedPlan(t, e)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := runner.Pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	insertFeedback := func(plan sqlc.Plan, count int, comment string) {
		t.Helper()
		exec(`
WITH steps AS (
    INSERT INTO plan_steps (plan_id, user_id, position, title, summary)
    SELECT $1, $2, pos, 'Prior step', 'Summary' FROM generate_series(1, $3::int) pos
    RETURNING id, user_id, position
)
INSERT INTO step_feedback (user_id, project_id, step_id, rating, comment, updated_at)
SELECT user_id, $4, id, 2, $5, now() + position * interval '1 second' FROM steps`,
			plan.ID, plan.UserID, count, plan.ProjectID, comment)
	}
	otherPlan := func(user uuid.UUID, title string) sqlc.Plan {
		t.Helper()
		project, err := e.q.CreateProject(ctx, sqlc.CreateProjectParams{UserID: user, Title: title, Goal: title})
		if err != nil {
			t.Fatal(err)
		}
		p, err := e.q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: project.ID, UserID: user})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	insertFeedback(old, 12, "وقت بیشتری برای مثال‌ها")
	insertFeedback(otherPlan(e.user, "Old project"), 1, "تمرین عملی بیشتر")
	otherUser := dbtest.User(t, e.q, "private-feedback@example.com")
	insertFeedback(otherPlan(otherUser, "Private project"), 1, "Private feedback")

	if err := e.q.ArchivePlanStepFeedback(ctx, sqlc.ArchivePlanStepFeedbackParams{PlanID: old.ID, UserID: e.user}); err != nil {
		t.Fatal(err)
	}
	if err := e.q.DeletePlan(ctx, sqlc.DeletePlanParams{ID: old.ID, UserID: e.user}); err != nil {
		t.Fatal(err)
	}
	exec("UPDATE projects SET urgency = 'high', importance = 'low' WHERE id = $1", e.project)
	p, err := e.q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: e.project, UserID: e.user})
	if err != nil {
		t.Fatal(err)
	}
	if err := (&PlanGenerateWorker{R: runner}).Work(ctx, job(PlanGenerateArgs{PlanID: p.ID, UserID: e.user, Generation: p.UpdatedAt})); err != nil {
		t.Fatal(err)
	}
	readPrompt := func(index int) planning.PlanPreferences {
		t.Helper()
		if len(e.fake.reqs) <= index {
			t.Fatalf("missing model call %d", index)
		}
		req := e.fake.reqs[index]
		_, data, ok := strings.Cut(req.User, "\n\nDATA\n")
		var out planning.PlanPreferences
		if !ok || strings.Contains(data, "Private feedback") {
			t.Fatal("invalid feedback data boundary or private feedback leaked")
		}
		if err := json.Unmarshal([]byte(data), &out); err != nil {
			t.Fatal(err)
		}
		if n := len(out.RecentStepFeedback); n != 12 {
			t.Fatalf("feedback count = %d, want 12", n)
		}
		other := out.RecentStepFeedback[11]
		if other.Project != "Old project" || other.Scope != "در پروژه‌های دیگر کاربر" || other.Comment != "تمرین عملی بیشتر" || other.Rating != 2 {
			t.Fatalf("other-project feedback = %+v", other)
		}
		return out
	}
	planPrompt := readPrompt(0)
	if planPrompt.Urgency != "high" || planPrompt.Importance != "low" {
		t.Fatalf("plan priority = %s/%s", planPrompt.Urgency, planPrompt.Importance)
	}
	if first := planPrompt.RecentStepFeedback[0]; first.Scope != "در همین پروژه" || first.Comment != "وقت بیشتری برای مثال‌ها" {
		t.Fatalf("archived feedback = %+v", first)
	}

	steps, err := e.q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: e.user, PlanIds: []uuid.UUID{p.ID}})
	if err != nil || len(steps) != 1 {
		t.Fatalf("generated steps = %+v, error %v", steps, err)
	}
	if _, err := e.q.UpsertStepFeedback(ctx, sqlc.UpsertStepFeedbackParams{
		UserID: e.user, ProjectID: e.project, StepID: steps[0].ID, Rating: 5, Comment: "نمونهٔ واقعی مفید بود",
	}); err != nil {
		t.Fatal(err)
	}
	// Make the live feedback newest even if the test finishes before the seeded timestamps.
	exec("UPDATE step_feedback SET updated_at = now() + interval '1 minute' WHERE step_id = $1", steps[0].ID)
	var nextLesson uuid.UUID
	if err := runner.Pool.QueryRow(ctx, `
WITH step AS (
    INSERT INTO plan_steps (plan_id, user_id, position, title, summary)
    VALUES ($1, $2, 2, 'Next step', 'Summary') RETURNING id
)
INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes)
SELECT $1, id, $2, 1, 'lesson', 'Next lesson', 10 FROM step RETURNING id`, p.ID, e.user).Scan(&nextLesson); err != nil {
		t.Fatal(err)
	}
	task, err := e.q.BeginLesson(ctx, sqlc.BeginLessonParams{ID: nextLesson, UserID: e.user})
	if err != nil {
		t.Fatal(err)
	}
	if err := (&LessonGenerateWorker{R: runner}).Work(ctx, job(LessonGenerateArgs{
		TaskID: task.ID, UserID: e.user, Generation: task.LessonUpdatedAt,
	})); err != nil {
		t.Fatal(err)
	}
	lessonPrompt := readPrompt(1)
	if first := lessonPrompt.RecentStepFeedback[0]; first.Scope != "در همین پروژه" || first.Comment != "نمونهٔ واقعی مفید بود" || first.Rating != 5 {
		t.Fatalf("next lesson feedback = %+v", first)
	}
}

func TestPlanJobCannotCommitAfterRebuild(t *testing.T) {
	ctx := context.Background()
	e := newAssessEnv(t, planReply)
	p, runner := seedPlan(t, e)
	e.fake.hook = func(int) {
		if err := e.q.DeletePlan(ctx, sqlc.DeletePlanParams{ID: p.ID, UserID: e.user}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: e.project, UserID: e.user}); err != nil {
			t.Fatal(err)
		}
	}
	if err := (&PlanGenerateWorker{R: runner}).Work(ctx, job(PlanGenerateArgs{PlanID: p.ID, UserID: e.user, Generation: p.UpdatedAt})); err != nil {
		t.Fatal(err)
	}
	got, err := e.q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: e.project, UserID: e.user})
	if err != nil || got.ID == p.ID || got.Status != "generating" {
		t.Fatalf("replacement plan=%+v err=%v", got, err)
	}
}

func TestLessonGenerateWorker(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replies []any
		status  string
	}{
		{"success", []any{planReply, "# آموزش\nدرس کش"}, "ready"},
		{"truncation", []any{planReply, ai.Response{Text: "ناقص", Truncated: true}, "# آموزش\nدرس کش"}, "ready"},
		{"double truncation", []any{planReply, ai.Response{Truncated: true}, ai.Response{Truncated: true}}, "failed"},
		{"empty", []any{planReply, " \n"}, "failed"},
		{"on-demand quota", []any{planReply, ai.ErrQuotaExceeded}, "failed"},
		{"on-demand not configured", []any{planReply, ai.ErrNotConfigured}, "failed"},
		{"prefetch quota", []any{planReply, ai.ErrQuotaExceeded}, "none"},
		{"prefetch not configured", []any{planReply, ai.ErrNotConfigured}, "none"},
		{"stale", []any{planReply}, "generating"},
		{"superseded while running", []any{planReply, "# درس قدیمی"}, "generating"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			e := newAssessEnv(t, tc.replies...)
			p, runner := seedPlan(t, e)
			src := e.source(t, "text", "Guide", "# QueryClient\n\nThe QueryClient keeps the cache of every query.")
			if err := (&IngestWorker{Pool: runner.Pool, Queries: e.q, Log: discard}).Work(ctx, job(IngestArgs{SourceID: src, UserID: e.user})); err != nil {
				t.Fatal(err)
			}
			if err := (&PlanGenerateWorker{R: runner}).Work(ctx, job(PlanGenerateArgs{PlanID: p.ID, UserID: e.user, Generation: p.UpdatedAt})); err != nil {
				t.Fatal(err)
			}
			tasks, err := e.q.ListPlanTasks(ctx, sqlc.ListPlanTasksParams{UserID: e.user, PlanIds: []uuid.UUID{p.ID}})
			if err != nil || len(tasks) < 2 {
				t.Fatalf("tasks=%+v err=%v", tasks, err)
			}
			taskID := tasks[1].ID
			begin := sqlc.BeginLessonParams{ID: taskID, UserID: e.user}
			task, err := e.q.BeginLesson(ctx, begin)
			if err != nil {
				t.Fatal(err)
			}
			args := LessonGenerateArgs{
				TaskID: taskID, UserID: e.user, Generation: task.LessonUpdatedAt,
				Prefetch: strings.HasPrefix(tc.name, "prefetch "),
			}
			if tc.name == "stale" {
				args.Generation = args.Generation.Add(-time.Minute)
			}
			if tc.name == "superseded while running" {
				e.fake.hook = func(int) {
					if _, err := e.q.BeginLesson(ctx, begin); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := (&LessonGenerateWorker{R: runner}).Work(ctx, job(args)); err != nil {
				t.Fatal(err)
			}
			row, err := e.q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: e.user})
			got := row.PlanTask
			if err != nil || got.LessonStatus != tc.status || got.LessonContent.Valid != (tc.status == "ready") || got.LessonError.Valid != (tc.status == "failed") {
				t.Fatalf("task=%+v err=%v", got, err)
			}
			if len(e.fake.reqs) != len(tc.replies) {
				t.Fatalf("calls=%d want %d", len(e.fake.reqs), len(tc.replies))
			}
			for i, req := range e.fake.reqs[1:] {
				if req.MaxTokens != 16384<<i || req.JSON != nil || e.fake.tiers[i+1] != ai.Medium || !strings.Contains(req.User, "keeps the cache") {
					t.Errorf("lesson call %d: tokens=%d tier=%s schema=%v grounded=%v", i, req.MaxTokens, e.fake.tiers[i+1], req.JSON != nil, strings.Contains(req.User, "keeps the cache"))
				}
			}
		})
	}
}
