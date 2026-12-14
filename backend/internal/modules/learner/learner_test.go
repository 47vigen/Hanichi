package learner

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/plan"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/projects"
)

type preflightFunc func(context.Context, uuid.UUID, ai.Tier) error

func (f preflightFunc) Preflight(ctx context.Context, userID uuid.UUID, tier ai.Tier) error {
	return f(ctx, userID, tier)
}

type completerFunc func(ai.Tier, ai.Request) (ai.Response, error)

func (f completerFunc) Complete(_ context.Context, _ uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
	return f(tier, req)
}

func fixture(t *testing.T) (*Service, uuid.UUID, uuid.UUID) {
	t.Helper()
	pool := dbtest.New(t)
	inserter, err := jobs.NewInserter(pool, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(pool, inserter, preflightFunc(func(context.Context, uuid.UUID, ai.Tier) error { return nil }))
	return s, dbtest.User(t, s.q, "one@example.com"), dbtest.User(t, s.q, "two@example.com")
}

func must[T any](t *testing.T) func(T, error) T {
	t.Helper()
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](value T) *T { return &value }

func testProject(t *testing.T, s *Service, userID uuid.UUID) sqlc.Project {
	t.Helper()
	return must[sqlc.Project](t)(s.q.CreateProject(context.Background(),
		sqlc.CreateProjectParams{UserID: userID, Title: "یادگیری", Goal: "تمرین برنامه‌نویسی"}))
}

func job[T river.JobArgs](args T) *river.Job[T] {
	return &river.Job[T]{Args: args, JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3}}
}

func TestMemoryAndReflections(t *testing.T) {
	s, uid, other := fixture(t)
	ctx := context.Background()
	p := testProject(t, s, uid)
	foreign := testProject(t, s, other)

	out := must[api.LearnerMemory](t)(s.Memory(ctx, uid))
	if out.Status != "empty" || out.Items == nil || out.StudyPattern.PreferredHours == nil {
		t.Fatalf("initial memory: %+v", out)
	}
	if _, err := s.AddMemoryItem(ctx, uid, api.MemoryItemCreate{Kind: "note", Text: "test", ProjectId: &foreign.ID}); err != errMissing {
		t.Fatalf("foreign project: %v", err)
	}
	item := must[api.MemoryItem](t)(s.AddMemoryItem(ctx, uid, api.MemoryItemCreate{Kind: "goal", Text: "هدف من", ProjectId: &p.ID}))
	if item.Source != "user" || item.ProjectTitle == nil {
		t.Fatalf("create memory item: %+v", item)
	}
	_, err := s.EditMemoryItem(ctx, other, item.Id, api.MemoryItemUpdate{Text: ptr("cross-user")})
	if err != errMissing || s.ForgetMemoryItem(ctx, other, item.Id) != errMissing {
		t.Fatal("foreign memory item was accessible")
	}
	for _, fact := range []string{"تمرین تصویری", "آموخته قدیمی", "Forget me", "اصلاح نیاز دارد"} {
		_, err := s.pool.Exec(ctx, `INSERT INTO learner_memory_items (user_id, kind, text, source, pinned)
			VALUES ($1, 'note', $2, 'ai', $2 = 'تمرین تصویری')`, uid, fact)
		check(t, err)
	}
	items := must[[]api.MemoryItem](t)(memoryItems(ctx, s.pool, uid))
	for _, i := range items {
		switch i.Text {
		case "Forget me":
			check(t, s.ForgetMemoryItem(ctx, uid, i.Id))
		case "اصلاح نیاز دارد":
			edited := must[api.MemoryItem](t)(s.EditMemoryItem(ctx, uid, i.Id, api.MemoryItemUpdate{Text: ptr("متن اصلاح شد")}))
			if edited.Source != "user" {
				t.Fatal("edited AI fact was not converted")
			}
		}
	}
	s.ai = preflightFunc(func(_ context.Context, _ uuid.UUID, tier ai.Tier) error {
		if tier == ai.Strong {
			return ai.ErrNotConfigured
		}
		return nil
	})
	first := must[api.Reflection](t)(s.SaveReflection(ctx, uid, api.ReflectionInput{Text: "نوشتهٔ اول", ProjectId: &p.ID}))
	second := must[api.Reflection](t)(s.SaveReflection(ctx, uid, api.ReflectionInput{Text: "نوشتهٔ دوم", ProjectId: &p.ID}))
	global := must[api.Reflection](t)(s.SaveReflection(ctx, uid, api.ReflectionInput{Text: "بدون پروژه"}))
	if first.Id != second.Id || second.Id == global.Id || second.Text != "نوشتهٔ دوم" || second.ProjectTitle == nil {
		t.Fatalf("reflection upsert: %+v %+v %+v", first, second, global)
	}
	list := must[api.ReflectionList](t)(s.Reflections(ctx, uid, api.ListReflectionsParams{From: &first.Date, To: &first.Date, ProjectId: &p.ID}))
	if len(list.Items) != 1 || list.Items[0].Id != second.Id {
		t.Fatalf("filtered reflections: %+v", list)
	}
	if list := must[api.ReflectionList](t)(s.Reflections(ctx, other, api.ListReflectionsParams{})); len(list.Items) != 0 {
		t.Fatal("foreign reflections were exposed")
	}
	var attempt uuid.UUID
	var jobCount int
	check(t, s.pool.QueryRow(ctx, "SELECT attempt_id FROM learner_memories WHERE user_id = $1", uid).Scan(&attempt))
	check(t, s.pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'learner_memory_refresh'").Scan(&jobCount))
	if jobCount != 1 {
		t.Fatalf("reflection refresh was not deduplicated: %d jobs", jobCount)
	}
	if _, err := s.Refresh(ctx, uid); err != errUpdating {
		t.Fatalf("refresh conflict: %v", err)
	}
	worker := memoryWorker{s: s, model: completerFunc(func(tier ai.Tier, req ai.Request) (ai.Response, error) {
		if tier != ai.Medium || !strings.Contains(req.User, "نوشتهٔ دوم") || req.MaxTokens < 16384 || req.JSON == nil {
			t.Fatalf("memory request tier=%s, request=%+v", tier, req)
		}
		return ai.Response{Text: `{"summary":"خلاصهٔ یادگیری","items":[
			{"kind":"note","text":"Forget  ME."},
			{"kind":"note","text":"تمرین تصویری"},
			{"kind":"strength","text":"تمرین تازه","evidence":"از بازتاب"}]}`}, nil
	})}
	check(t, worker.Work(ctx, job(jobs.MemoryRefreshArgs{UserID: uid, AttemptID: attempt, Tier: ai.Medium})))
	out = must[api.LearnerMemory](t)(s.Memory(ctx, uid))
	if out.Version != 1 || out.Status != "ready" || len(out.Items) != 4 || !out.Items[0].Pinned {
		t.Fatalf("rebuild: %+v", out)
	}
	for _, i := range out.Items {
		if strings.Contains(i.Text, "Forget") || i.Text == "آموخته قدیمی" {
			t.Fatalf("unexpected memory item: %+v", i)
		}
	}
	isolated := must[api.LearnerMemory](t)(s.Memory(ctx, other))
	if len(isolated.Items) != 0 || isolated.Summary != nil {
		t.Fatal("foreign memory was exposed")
	}
}

func readyPlan(t *testing.T, s *Service, uid, pid uuid.UUID) sqlc.Plan {
	t.Helper()
	ctx := context.Background()
	p := must[sqlc.Plan](t)(s.q.CreatePlan(ctx, sqlc.CreatePlanParams{UserID: uid, ProjectID: pid}))
	check(t, s.q.CompletePlan(ctx, sqlc.CompletePlanParams{ID: p.ID, UserID: uid}))
	return p
}

func addStep(t *testing.T, s *Service, p sqlc.Plan, position int32, title string, done bool) (uuid.UUID, uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	id := must[uuid.UUID](t)(s.q.InsertPlanStep(ctx, sqlc.InsertPlanStepParams{
		UserID: p.UserID, PlanID: p.ID, Position: position, Title: title, Summary: title, ConceptIds: []uuid.UUID{},
	}))
	check(t, insertReviewTask(ctx, s.q, p, id, 1, api.PlanChangeTask{Kind: "recap", Title: title, Minutes: 12}))
	rows := must[[]sqlc.ListPlanTasksRow](t)(s.q.ListPlanTasks(ctx, sqlc.ListPlanTasksParams{UserID: p.UserID, PlanIds: []uuid.UUID{p.ID}}))
	for _, row := range rows {
		if row.StepID != id {
			continue
		}
		if done {
			must[sqlc.PlanTask](t)(s.q.SetPlanTaskDone(ctx, sqlc.SetPlanTaskDoneParams{ID: row.ID, UserID: p.UserID, Done: true}))
			check(t, s.q.RefreshStepCompletion(ctx, sqlc.RefreshStepCompletionParams{ID: id, UserID: p.UserID}))
		}
		return id, row.ID
	}
	t.Fatal("missing test task")
	return uuid.Nil, uuid.Nil
}

func TestReviewGenerateApplyDismissAndRebuild(t *testing.T) {
	s, uid, other := fixture(t)
	ctx := context.Background()
	project := testProject(t, s, uid)
	plan := readyPlan(t, s, uid, project.ID)
	doneID, doneTask := addStep(t, s, plan, 1, "انجام‌شده", true)
	pendingID, _ := addStep(t, s, plan, 2, "در انتظار", false)
	lastID, _ := addStep(t, s, plan, 3, "پایانی", false)
	today := must[time.Time](t)(localDate(s.now(), nil))
	_, err := s.pool.Exec(ctx, "INSERT INTO activity_days (user_id, project_id, local_date, active_seconds) VALUES ($1,$2,$3,4200)", uid, project.ID, today)
	check(t, err)
	worker := reviewWorker{s: s, model: completerFunc(func(tier ai.Tier, req ai.Request) (ai.Response, error) {
		if tier != ai.Strong || req.ProjectID != project.ID || !strings.Contains(req.User, "PaceMinutesPerDay") {
			t.Fatalf("review request: %+v", req)
		}
		return ai.Response{Text: fmt.Sprintf(`{"summary":"مرور","insights":["تمرین بیشتر"],"changes":[
			{"kind":"remove_step","title":"حذف نامعتبر","reason":"دلیل","stepId":%q},
			{"kind":"add_step","title":"قدم تازه","reason":"دلیل","newTitle":"درس تازه","newSummary":"شرح","tasks":[{"kind":"read","title":"بخوان","minutes":7}]},
			{"kind":"remove_step","title":"حذف قدم","reason":"دلیل","stepId":%q},
			{"kind":"edit_step","title":"ویرایش قدم","reason":"دلیل","stepId":%q,"newTitle":"تغییر"}]}`, doneID, lastID, pendingID)}, nil
	})}
	generate := func() api.PlanReview {
		t.Helper()
		r := must[api.PlanReview](t)(s.CreateReview(ctx, uid, project.ID, false))
		if r.Status != "generating" || r.WeekStart.Time.Weekday() != time.Saturday {
			t.Fatalf("initial review: %+v", r)
		}
		if _, err := s.CreateReview(ctx, uid, project.ID, false); err != errReviewGenerating {
			t.Fatalf("duplicate review: %v", err)
		}
		check(t, worker.Work(ctx, job(jobs.PlanReviewArgs{UserID: uid, ReviewID: r.Id})))
		return must[api.PlanReview](t)(s.Review(ctx, uid, r.Id))
	}
	r := generate()
	if r.Status != "ready" || len(r.Changes) != 3 || r.PaceMinutesPerDay == nil || *r.PaceMinutesPerDay <= 0 {
		t.Fatalf("ready review: %+v", r)
	}
	list := must[api.PlanReviewList](t)(s.Reviews(ctx, uid, nil))
	if len(list.Items) != 1 || list.Items[0].ProjectTitle != project.Title {
		t.Fatalf("pending review list: %+v", list)
	}
	if _, err := s.Review(ctx, other, r.Id); err != errMissing {
		t.Fatalf("foreign review: %v", err)
	}
	applied := must[api.PlanReview](t)(s.ApplyReview(ctx, uid, r.Id, []uuid.UUID{r.Changes[0].Id, r.Changes[1].Id}))
	if applied.Status != "applied" || applied.Changes[0].Status != "applied" || applied.Changes[1].Status != "applied" ||
		applied.Changes[2].Status != "rejected" || applied.DecidedAt == nil {
		t.Fatalf("applied review: %+v", applied)
	}
	steps := must[[]reviewStep](t)(loadReviewPlan(ctx, s.q, uid, plan.ID))
	if len(steps) != 3 || steps[0].ID != doneID || steps[0].CompletedAt == nil || steps[0].Tasks[0].ID != doneTask ||
		steps[0].Tasks[0].DoneAt == nil || steps[1].Position != 2 || steps[1].Tasks[0].Kind != "lesson" ||
		steps[1].Minutes != 7 || steps[2].ID != pendingID || steps[2].Position != 3 || steps[2].Title != "در انتظار" {
		t.Fatalf("updated plan: %+v", steps)
	}
	newLesson := must[sqlc.GetPlanTaskRow](t)(s.q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: steps[1].Tasks[0].ID, UserID: uid}))
	if newLesson.PlanTask.LessonStatus != "generating" {
		t.Fatalf("new read did not get lesson prefetch: %+v", newLesson.PlanTask)
	}
	if _, err := s.ApplyReview(ctx, uid, r.Id, nil); err != errReviewNotReady {
		t.Fatalf("reapply: %v", err)
	}
	r = generate()
	dismissed := must[api.PlanReview](t)(s.DismissReview(ctx, uid, r.Id))
	if dismissed.Status != "dismissed" || dismissed.DecidedAt == nil {
		t.Fatalf("dismissed review: %+v", dismissed)
	}
	r = generate()
	check(t, s.q.DeletePlan(ctx, sqlc.DeletePlanParams{ID: plan.ID, UserID: uid}))
	readyPlan(t, s, uid, project.ID)
	if _, err := s.ApplyReview(ctx, uid, r.Id, nil); err != errPlanChanged {
		t.Fatalf("old review after rebuild: %v", err)
	}
}

func TestExamplesVerifiedWebAndGeneratedFallback(t *testing.T) {
	s, uid, other := fixture(t)
	ctx := context.Background()
	project := testProject(t, s, uid)
	plan := readyPlan(t, s, uid, project.ID)
	_, taskID := addStep(t, s, plan, 1, "تمرین واقعی", false)
	var base string
	searchServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/search":
			fmt.Fprintf(w, `<div class="result"><a class="result__a" href="%s/verified">Worked example</a><span class="result__snippet">A runnable example</span></div>
				<a class="result__a" href="%s/dead">Broken link</a>`, base, base)
		case "/verified":
			fmt.Fprintln(w, "<html><title>Verified</title><p>A worked example.</p></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer searchServer.Close()
	base = searchServer.URL

	worker := examplesWorker{s: s, search: projects.VerifiedSearch(searchServer.Client(), base+"/search"),
		model: completerFunc(func(tier ai.Tier, req ai.Request) (ai.Response, error) {
			if tier != ai.Medium || !strings.Contains(req.User, "تمرین واقعی") || !strings.Contains(req.User, base+"/verified") ||
				strings.Contains(req.User, base+"/dead") {
				t.Fatalf("unverified or missing links in prompt: %+v", req)
			}
			return ai.Response{Text: `{"items":[
				{"kind":"web","index":90,"title":"جعلی","summary":"نشانی نامعتبر"},
				{"kind":"web","index":0,"title":"مثال وب","summary":"نمونهٔ واقعی"},
				{"kind":"generated","title":"مثال تمرینی","summary":"روش حل","body":"حل گام به گام"}]}`}, nil
		})}
	idle := must[api.ExampleSet](t)(s.Examples(ctx, uid, taskID))
	if idle.Status != "idle" || idle.Items == nil {
		t.Fatalf("example set before generation: %+v", idle)
	}
	started := must[api.ExampleSet](t)(s.FindExamples(ctx, uid, taskID, api.ExampleFindInput{}))
	if started.Status != "generating" {
		t.Fatalf("started examples: %+v", started)
	}
	if _, err := s.FindExamples(ctx, uid, taskID, api.ExampleFindInput{}); err != errExamplesGenerating {
		t.Fatalf("duplicate example search: %v", err)
	}
	var attempt uuid.UUID
	check(t, s.pool.QueryRow(ctx, "SELECT attempt_id FROM task_example_sets WHERE user_id = $1 AND task_id = $2", uid, taskID).Scan(&attempt))
	check(t, worker.Work(ctx, job(jobs.TaskExamplesArgs{UserID: uid, TaskID: taskID, AttemptID: attempt})))
	out := must[api.ExampleSet](t)(s.Examples(ctx, uid, taskID))
	if out.Status != "ready" || len(out.Items) != 2 {
		t.Fatalf("ready examples: %+v", out)
	}
	for _, item := range out.Items {
		if item.Kind == "web" {
			if item.Url == nil || *item.Url != base+"/verified" {
				t.Fatalf("unverified result: %+v", item)
			}
		} else if item.Body == nil || item.Url != nil {
			t.Fatalf("generated example: %+v", item)
		}
		if err := s.DeleteExample(ctx, other, item.Id); err != errMissing {
			t.Fatalf("foreign example deletion: %v", err)
		}
		check(t, s.DeleteExample(ctx, uid, item.Id))
	}
	count := must[int](t)(func() (int, error) {
		var count int
		err := s.pool.QueryRow(ctx, "SELECT count(*) FROM deleted_task_examples WHERE user_id = $1 AND task_id = $2", uid, taskID).Scan(&count)
		return count, err
	}())
	if count != 2 {
		t.Fatalf("missing dislike records: %d", count)
	}
	if _, err := s.Examples(ctx, other, taskID); err != errMissing {
		t.Fatalf("foreign task examples: %v", err)
	}
}

func TestEndedSessionSweepQueuesMemory(t *testing.T) {
	s, uid, _ := fixture(t)
	ctx := context.Background()
	_, err := s.pool.Exec(ctx, `INSERT INTO study_sessions (id,user_id,kind,started_at,last_seen_at,active_seconds)
		VALUES (gen_random_uuid(),$1,'read',now()-interval '8 minutes',now()-interval '6 minutes',10),
		       (gen_random_uuid(),$1,'read',now(),now(),10)`, uid)
	check(t, err)
	w := sweepWorker{s: s}
	check(t, w.Work(ctx, job(sweepArgs{})))
	check(t, w.Work(ctx, job(sweepArgs{})))
	out := must[api.LearnerMemory](t)(s.Memory(ctx, uid))
	if out.Status != "updating" {
		t.Fatalf("ended session: %+v", out)
	}
	var count int
	check(t, s.pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'learner_memory_refresh'").Scan(&count))
	if count != 1 {
		t.Fatalf("queued %d memory jobs", count)
	}
}

func TestStepAndNightlyTriggers(t *testing.T) {
	s, uid, _ := fixture(t)
	ctx := context.Background()
	active := testProject(t, s, uid)
	idle := testProject(t, s, uid)
	p := readyPlan(t, s, uid, active.ID)
	readyPlan(t, s, uid, idle.ID)
	_, taskID := addStep(t, s, p, 1, "مرور", false)
	planning := plan.NewService(s.pool, s.jobs, s.ai)
	must[api.PlanTask](t)(planning.SetDone(ctx, uid, taskID, true))
	out := must[api.LearnerMemory](t)(s.Memory(ctx, uid))
	if out.Status != "updating" {
		t.Fatalf("step completion did not enqueue refresh: %+v", out)
	}
	today := must[time.Time](t)(localDate(s.now(), nil))
	_, err := s.pool.Exec(ctx, "INSERT INTO activity_days (user_id, project_id, local_date, active_seconds) VALUES ($1,$2,$3,60)", uid, active.ID, today)
	check(t, err)
	w := sweepWorker{s: s}
	check(t, w.Work(ctx, job(sweepArgs{Nightly: true})))
	check(t, w.Work(ctx, job(sweepArgs{Nightly: true})))
	activeReviews := must[api.PlanReviewList](t)(s.Reviews(ctx, uid, &active.ID))
	idleReviews := must[api.PlanReviewList](t)(s.Reviews(ctx, uid, &idle.ID))
	if len(idleReviews.Items) != 0 || len(activeReviews.Items) != 1 || activeReviews.Items[0].Trigger == nil ||
		*activeReviews.Items[0].Trigger != "weekly" {
		t.Fatalf("weekly review scheduling: active=%+v idle=%+v", activeReviews, idleReviews)
	}
}

func TestExampleQueriesUseLatinTerms(t *testing.T) {
	got := exampleQueries("یادگیری TanStack Query", "مطالعه‌ی `FetchStatus` در مستند `Queries`", []string{"status و fetchStatus"}, "")
	if len(got) == 0 || got[0] != "TanStack Query FetchStatus Queries status example" {
		t.Fatalf("queries = %#v", got)
	}
	if fallback := exampleQueries("یادگیری آشپزی", "پختن نان", []string{"خمیر"}, ""); len(fallback) == 0 || !strings.Contains(fallback[0], "پختن نان") {
		t.Fatalf("fallback = %#v", fallback)
	}
}
