package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/config"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichishi/backend/internal/server"
)

const readyExerciseJSON = `{
	"notApplicable":false,"title":"تابع دو برابر","prompt":"عدد ورودی را دو برابر کنید.",
	"language":"typescript","starterCode":"function twice(n: number) { /* TODO */ }",
	"tests":[{"name":"عدد مثبت","code":"assertEqual(twice(2), 4)"},{"name":"صفر","code":"assertEqual(twice(0), 0)"}],
	"hints":["از ضرب استفاده کنید."],"solution":"function twice(n: number) { return n * 2; }","conceptKey":"c1"
}`

type exerciseAI func(ai.Tier, ai.Request) ai.Response

func (f exerciseAI) Complete(_ context.Context, _ uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
	return f(tier, req), nil
}

func TestCodeExercisesAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	log := slog.New(slog.DiscardHandler)
	cfg := config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
		AI: ai.Config{
			Defaults: map[ai.Tier]ai.Default{
				ai.Medium: {Kind: ai.OpenAI, APIKey: "stub", Model: "medium-test"},
				ai.Strong: {Kind: ai.OpenAI, APIKey: "stub", Model: "strong-test"},
			},
			DailyLimits: map[ai.Tier]int{ai.Medium: 10, ai.Strong: 10},
		},
	}
	srv, err := server.New(cfg, pool, log)
	if err != nil {
		t.Fatal(err)
	}
	alice, bob := newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("alice-exercise@example.com")
	bob.register("bob-exercise@example.com")
	user, err := q.GetUserByEmail(ctx, "alice-exercise@example.com")
	if err != nil {
		t.Fatal(err)
	}
	check := func(c *client, method, path string, body any, status int) map[string]any {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status {
			t.Fatalf("%s %s: %d %s, want %d", method, path, rec.Code, rec.Body, status)
		}
		return got
	}
	insertID := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, query+" RETURNING id::text", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	assertHidden := func(out map[string]any) {
		t.Helper()
		if out["solution"] != nil || out["solutionRevealed"] != false {
			t.Fatalf("solution visibility: %v", out)
		}
	}

	pid := check(alice, "POST", "/api/projects", map[string]string{"goal": "مبانی TypeScript"}, 201)["id"].(string)
	projectPath := "/api/projects/" + pid + "/exercises"
	assessment := insertID(`INSERT INTO assessments (project_id,user_id,status,result) VALUES ($1,$2,'completed','{"level":"beginner"}')`, pid, user.ID)
	concept := insertID(`INSERT INTO assessment_concepts (assessment_id,user_id,position,title,summary,mastery)
		VALUES ($1,$2,1,'تابع خالص','مفهوم ارزیابی','weak')`, assessment, user.ID)
	plan := insertID("INSERT INTO plans (project_id,user_id,status) VALUES ($1,$2,'ready')", pid, user.ID)
	step := insertID(`INSERT INTO plan_steps (plan_id,user_id,position,title,summary,concept_ids)
		VALUES ($1,$2,1,'مرحلهٔ تابع','کدنویسی تابع',ARRAY[$3::uuid])`, plan, user.ID, concept)
	check(alice, "PUT", "/api/steps/"+step+"/feedback", map[string]any{"rating": 3, "comment": "نمونه‌های کاربردی بیشتر"}, 200)
	lesson := insertID(`INSERT INTO plan_tasks (step_id,plan_id,user_id,position,kind,title,minutes,lesson_status,lesson_content)
		VALUES ($1,$2,$3,1,'lesson','درس',10,'ready','متن درس آماده')`, step, plan, user.ID)
	task := insertID(`INSERT INTO plan_tasks (step_id,plan_id,user_id,position,kind,title,minutes,prompt)
		VALUES ($1,$2,$3,2,'exercise','تمرین کاربر',10,'دستور تمرین کاربر')`, step, plan, user.ID)
	_, err = q.UpsertLearnerProfile(ctx, sqlc.UpsertLearnerProfileParams{
		UserID: user.ID, StudyHabit: "moderate", PreferredTimes: []string{"morning"}, DailyMinutes: 30,
		Seriousness: "career", Structure: "structured", Methods: []string{"practice"}, KnownTopics: []string{"آرایه‌ها"},
	})
	if err != nil {
		t.Fatal(err)
	}

	taskPath := "/api/tasks/" + task + "/exercise"
	check(alice, "POST", "/api/tasks/"+lesson+"/exercise", nil, 400)
	check(bob, "POST", "/api/tasks/"+lesson+"/exercise", nil, 404)
	check(bob, "GET", taskPath, nil, 404)
	check(bob, "POST", taskPath, nil, 404)
	check(bob, "GET", projectPath, nil, 404)
	check(bob, "POST", projectPath, map[string]string{"topic": "TypeScript"}, 404)
	check(alice, "POST", projectPath, map[string]any{}, 400)
	check(alice, "POST", projectPath, map[string]any{"conceptKeys": []string{uuid.NewString()}}, 404)
	if none := check(alice, "GET", taskPath, nil, 200); none["status"] != "none" || none["taskId"] != task {
		t.Fatalf("unstarted task exercise: %v", none)
	}

	runner := &jobs.PracticeRunner{Pool: pool, Queries: q}
	generator := &jobs.ExerciseGenerateWorker{R: runner}
	reviewer := &jobs.CodeReviewWorker{R: runner}
	pending := check(alice, "POST", taskPath, nil, 202)
	id := pending["id"].(string)
	path := "/api/exercises/" + id
	assertHidden(pending)
	check(alice, "POST", path+"/solution", nil, 400)
	if dup := check(alice, "POST", taskPath, nil, 202); dup["id"] != id || dup["status"] != "pending" {
		t.Fatalf("duplicate task exercise: %v", dup)
	}
	readExerciseJob := func(id string) *jobs.ExerciseGenerateArgs {
		t.Helper()
		job := queuedPracticeJob[jobs.ExerciseGenerateArgs](t, pool.QueryRow(ctx, `SELECT args FROM river_job
			WHERE kind = 'exercise_generate' AND args->>'exercise_id' = $1 AND args->>'user_id' = $2 ORDER BY id DESC LIMIT 1`, id, user.ID.String()))
		return &job.Args
	}
	runExercise := func(id string) {
		t.Helper()
		job := queuedPracticeJob[jobs.ExerciseGenerateArgs](t, pool.QueryRow(ctx, `SELECT args FROM river_job
			WHERE kind = 'exercise_generate' AND args->>'exercise_id' = $1 AND args->>'user_id' = $2 ORDER BY id DESC LIMIT 1`, id, user.ID.String()))
		if err := generator.Work(ctx, job); err != nil {
			t.Fatal(err)
		}
	}

	calls := 0
	runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
		calls++
		checkPracticePrompt(t, tier, ai.Medium, req, "code_exercise", "دستور تمرین کاربر", "تمرین کاربر",
			"مرحلهٔ تابع", "متن درس آماده", "مبانی TypeScript", "تابع خالص", "beginner", "آرایه‌ها", "نمونه‌های کاربردی بیشتر", `"rating":3`)
		return strings.Replace(readyExerciseJSON, `"language":"typescript"`, `"language":"ruby"`, 1)
	})
	stale := readExerciseJob(id)
	runExercise(id)
	if failed := check(alice, "GET", taskPath, nil, 200); failed["status"] != "failed" || failed["error"] == nil || calls != 2 {
		t.Fatalf("invalid generation: %v, model calls %d", failed, calls)
	}
	if retry := check(alice, "POST", taskPath, nil, 202); retry["id"] != id || retry["status"] != "pending" {
		t.Fatalf("retry: %v", retry)
	}
	if stale.AttemptAt.Equal(readExerciseJob(id).AttemptAt) {
		t.Fatal("retry reused the attempt timestamp")
	}
	calls = 0
	runner.AI = exerciseAI(func(tier ai.Tier, req ai.Request) ai.Response {
		calls++
		checkPracticePrompt(t, tier, ai.Medium, req, "code_exercise", "assertEqual", "React", "تابع خالص")
		if calls == 1 {
			return ai.Response{Text: `{"notApplicable":`, Truncated: true}
		}
		if req.MaxTokens != 2*ai.JSONMaxTokens || strings.Contains(req.User, "Your previous reply") {
			t.Errorf("truncated retry token budget = %d", req.MaxTokens)
		}
		return ai.Response{Text: readyExerciseJSON}
	})
	runExercise(id)
	if ready := check(alice, "GET", taskPath, nil, 200); ready["status"] != "ready" ||
		ready["conceptKey"] != "c1" || ready["language"] != "typescript" || calls != 2 {
		t.Fatalf("generated task exercise: %v, model calls %d", ready, calls)
	}
	assertHidden(check(alice, "GET", path, nil, 200))
	check(alice, "DELETE", path, nil, 400)
	for _, route := range [][2]string{{"GET", path}, {"DELETE", path}, {"POST", path + "/solution"}, {"GET", path + "/submissions"}} {
		check(bob, route[0], route[1], nil, 404)
	}

	badRun := api.CodeRunResult{Total: 1, Passed: 2, Results: []api.CodeTestResult{}, DurationMs: 1}
	run := api.CodeRunResult{Total: 2, Passed: 1, Results: []api.CodeTestResult{
		{Name: "عدد مثبت", Passed: false}, {Name: "صفر", Passed: true},
	}, DurationMs: 1}
	submissions := path + "/submissions"
	for _, bad := range []api.SubmissionCreate{
		{Code: "", Language: api.Typescript, Run: run},
		{Code: strings.Repeat("x", 50001), Language: api.Typescript, Run: run},
		{Code: "x", Language: "ruby", Run: run},
		{Code: "x", Language: api.Python, Run: run},
		{Code: "x", Language: api.Typescript, Run: badRun},
	} {
		check(alice, "POST", submissions, bad, 400)
	}
	input := api.SubmissionCreate{Code: "function twice(n: number) { return n; }", Language: api.Typescript, Run: run}
	check(bob, "POST", submissions, input, 404)

	runReview := func(subID string) {
		t.Helper()
		job := queuedPracticeJob[jobs.CodeReviewArgs](t, pool.QueryRow(ctx, `SELECT args FROM river_job
			WHERE kind = 'code_review' AND args->>'submission_id' = $1 AND args->>'user_id' = $2`, subID, user.ID.String()))
		if err := reviewer.Work(ctx, job); err != nil {
			t.Fatal(err)
		}
	}
	const mistake = "به جای برگرداندن ورودی، آن را در دو ضرب کنید."
	runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
		checkPracticePrompt(t, tier, ai.Strong, req, "code_review", "clientReportedRun", input.Code, "عدد ورودی را دو برابر کنید.", "assertEqual", `"passed":1`)
		if strings.Contains(req.User, "return n * 2;") {
			t.Error("review prompt exposed the reference solution")
		}
		return `{"score":0.2,"review":"` + mistake + `\n\nگام بعدی: آزمون عدد منفی اضافه کنید."}`
	})
	first := check(alice, "POST", submissions, input, 202)["id"].(string)
	second := check(alice, "POST", submissions, input, 202)["id"].(string)
	check(bob, "GET", "/api/submissions/"+second, nil, 404)
	// Complete in reverse order to verify that latest is by submission time.
	runReview(second)
	runReview(first)
	runReview(first)
	graded := check(alice, "GET", "/api/submissions/"+second, nil, 200)
	if graded["status"] != "ready" || graded["score"] != 0.2 || graded["code"] != input.Code || graded["run"].(map[string]any)["passed"] != float64(1) {
		t.Fatalf("reviewed submission: %v", graded)
	}
	for _, get := range []string{taskPath, path} {
		out := check(alice, "GET", get, nil, 200)
		assertHidden(out)
		if out["latestSubmission"].(map[string]any)["id"] != second {
			t.Fatalf("latest submission: %v", out)
		}
	}
	rec, _ := alice.json("GET", submissions, nil)
	var history []api.CodeSubmission
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &history) != nil || len(history) != 2 ||
		history[0].Id.String() != second || history[1].Id.String() != first {
		t.Fatalf("submission history: %d %s", rec.Code, rec.Body)
	}
	cards, err := q.ListCards(ctx, sqlc.ListCardsParams{ProjectID: uuid.MustParse(pid), UserID: user.ID})
	if err != nil || len(cards) != 1 || cards[0].Source != "concept" || cards[0].ConceptKey.String != "c1" || cards[0].Back != mistake {
		t.Fatalf("low-score flashcards: %v, %v", cards, err)
	}
	unchanged, err := q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: uuid.MustParse(task), UserID: user.ID})
	if err != nil || unchanged.PlanTask.DoneAt != nil || unchanged.PlanTask.Prompt.String != "دستور تمرین کاربر" {
		t.Fatalf("task changed after submission: %v", err)
	}
	solution := check(alice, "POST", path+"/solution", nil, 200)
	if solution["solution"] != "function twice(n: number) { return n * 2; }" || solution["solutionRevealed"] != true {
		t.Fatalf("revealed solution: %v", solution)
	}
	row, err := q.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: uuid.MustParse(id), UserID: user.ID})
	if err != nil || row.SolutionRevealedAt == nil {
		t.Fatalf("missing reveal timestamp: %v", err)
	}
	check(alice, "POST", path+"/solution", nil, 200)
	rowAgain, err := q.GetCodeExercise(ctx, sqlc.GetCodeExerciseParams{ID: uuid.MustParse(id), UserID: user.ID})
	if err != nil || rowAgain.SolutionRevealedAt == nil || !row.SolutionRevealedAt.Equal(*rowAgain.SolutionRevealedAt) {
		t.Fatalf("repeat reveal changed timestamp: %v", err)
	}
	if got := check(alice, "GET", taskPath, nil, 200); got["solution"] != solution["solution"] {
		t.Fatalf("task read after reveal: %v", got)
	}

	standalone := check(alice, "POST", projectPath, map[string]any{
		"conceptKeys": []string{concept, "c1"}, "topic": "TypeScript functions", "language": "typescript",
	}, 202)["id"].(string)
	runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
		checkPracticePrompt(t, tier, ai.Medium, req, "code_exercise", "تابع خالص", "TypeScript functions", `"requestedLanguage":"typescript"`)
		return readyExerciseJSON
	})
	runExercise(standalone)
	standalonePath := "/api/exercises/" + standalone
	assertHidden(check(alice, "GET", standalonePath, nil, 200))
	rec, _ = alice.json("GET", projectPath, nil)
	var listed []api.CodeExercise
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &listed) != nil || len(listed) != 2 ||
		listed[0].Id.String() != standalone || listed[0].Solution != nil || listed[1].Solution == nil {
		t.Fatalf("project exercises: %d %s", rec.Code, rec.Body)
	}
	check(alice, "DELETE", standalonePath, nil, 204)
	check(alice, "GET", standalonePath, nil, 404)
	check(alice, "GET", standalonePath+"/submissions", nil, 404)

	nonProgramming := check(alice, "POST", projectPath, map[string]string{"topic": "تاریخ معماری"}, 202)["id"].(string)
	runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
		checkPracticePrompt(t, tier, ai.Medium, req, "code_exercise", "تاریخ معماری")
		return `{"notApplicable":true,"title":"","prompt":"","language":"","starterCode":"","tests":[],"hints":[],"solution":"","conceptKey":""}`
	})
	runExercise(nonProgramming)
	if out := check(alice, "GET", "/api/exercises/"+nonProgramming, nil, 200); out["status"] != "not_applicable" || out["error"] != nil {
		t.Fatalf("non-programming subject: %v", out)
	}
}
