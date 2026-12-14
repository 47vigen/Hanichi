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
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

type practiceAI func(ai.Tier, ai.Request) string

func (f practiceAI) Complete(_ context.Context, _ uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
	return ai.Response{Text: f(tier, req)}, nil
}

func TestPracticeAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	cfg := config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
		AI: ai.Config{
			Defaults: map[ai.Tier]ai.Default{
				ai.Weak:   {Kind: ai.OpenAI, APIKey: "stub", Model: "weak-test"},
				ai.Medium: {Kind: ai.OpenAI, APIKey: "stub", Model: "medium-test"},
			},
			DailyLimits: map[ai.Tier]int{ai.Weak: 0, ai.Medium: 0},
		},
	}
	log := slog.New(slog.DiscardHandler)
	srv, err := server.New(cfg, pool, log)
	if err != nil {
		t.Fatal(err)
	}
	alice, bob := newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("alice-practice@example.com")
	bob.register("bob-practice@example.com")
	user, err := q.GetUserByEmail(ctx, "alice-practice@example.com")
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
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}

	pid := check(alice, "POST", "/api/projects", map[string]string{"goal": "تمرین کش"}, 201)["id"].(string)
	other := check(alice, "POST", "/api/projects", map[string]string{"goal": "پروژهٔ دیگر"}, 201)["id"].(string)
	base := "/api/projects/" + pid
	quizPath := base + "/quiz/today?tz=Asia%2FTehran"
	generatePath := base + "/cards/generate"
	src := insertID("INSERT INTO sources (project_id,user_id,kind,status,title) VALUES ($1,$2,'text','ready','کتاب')", pid, user.ID)
	doc := insertID("INSERT INTO documents (source_id,project_id,user_id,title,position,content,char_count) VALUES ($1,$2,$3,'کتاب',0,$4,length($4))",
		src, pid, user.ID, "مقدمه. **عمر کش** قابل تنظیم است. بخش پایانی.")
	mark := check(alice, "POST", "/api/documents/"+doc+"/annotations", map[string]any{
		"kind": "weak", "selector": map[string]any{"exact": "عمر کش", "start": 7, "end": 13}, "body": "یادداشت ضعف",
	}, 201)["id"].(string)
	planID := insertID("INSERT INTO plans (project_id,user_id,status) VALUES ($1,$2,'ready')", pid, user.ID)
	stepID := insertID("INSERT INTO plan_steps (plan_id,user_id,position,title,summary,completed_at) VALUES ($1,$2,1,'قدم اخیر','خلاصه',now())",
		planID, user.ID)
	check(alice, "PUT", "/api/steps/"+stepID+"/feedback", map[string]any{"rating": 4, "comment": "مرور با مثال مفید بود"}, 200)
	taskID := insertID(`INSERT INTO plan_tasks (step_id,plan_id,user_id,position,kind,title,minutes,lesson_status,lesson_content,done_at)
		VALUES ($1,$2,$3,1,'lesson','درس اخیر',10,'ready','متن درس اخیر',now())`, stepID, planID, user.ID)
	assessment := insertID("INSERT INTO assessments (project_id,user_id,status,result) VALUES ($1,$2,'completed','{}')", pid, user.ID)
	exec(`INSERT INTO assessment_concepts (assessment_id,user_id,position,title,summary,mastery)
		VALUES ($1,$2,1,'کش مرورگر','مفهوم آزمون','weak')`, assessment, user.ID)

	check(alice, "POST", base+"/cards", map[string]any{"kind": "basic", "front": "پرسش", "back": " "}, 400)
	check(alice, "POST", base+"/cards", map[string]any{"kind": "cloze", "front": "پرسش [[ ]]"}, 400)
	check(alice, "POST", base+"/cards", map[string]any{"kind": "basic", "front": "پرسش", "back": "پاسخ", "annotationId": uuid.New()}, 404)
	manual := check(alice, "POST", base+"/cards", map[string]any{"kind": "cloze", "front": "زمان [[انقضا]]", "annotationId": mark}, 201)
	if manual["annotationId"] != mark || manual["documentId"] != doc || manual["source"] != "manual" {
		t.Fatalf("manual provenance: %v", manual)
	}
	manualPath := "/api/cards/" + manual["id"].(string)
	check(alice, "PATCH", manualPath, map[string]string{"front": "دیگر جای خالی ندارد"}, 400)
	check(alice, "PATCH", manualPath, map[string]bool{"suspended": true}, 200)
	check(alice, "POST", manualPath+"/review", map[string]string{"rating": "good"}, 400)
	check(alice, "PATCH", manualPath, map[string]bool{"suspended": false}, 200)
	exec("UPDATE cards SET state = 'review', due = now() - interval '1 hour', lapses = 3 WHERE id = $1 AND user_id = $2", manual["id"], user.ID)
	check(bob, "GET", base+"/cards", nil, 404)
	check(bob, "PATCH", manualPath, map[string]bool{"suspended": true}, 404)
	check(bob, "POST", manualPath+"/review", map[string]string{"rating": "good"}, 404)
	check(bob, "DELETE", manualPath, nil, 404)
	check(bob, "GET", "/api/review?projectId="+pid, nil, 404)
	check(bob, "GET", quizPath, nil, 404)
	check(bob, "POST", quizPath, nil, 404)
	check(bob, "POST", generatePath, map[string]any{"documentId": doc}, 404)

	check(alice, "POST", generatePath, map[string]any{}, 400)
	check(alice, "POST", generatePath, map[string]any{"taskId": taskID, "documentId": doc}, 400)
	check(alice, "POST", generatePath, map[string]any{"annotationIds": []string{mark, uuid.NewString()}}, 404)
	check(alice, "POST", generatePath, map[string]any{"conceptKeys": []string{"c999"}}, 404)
	check(alice, "POST", "/api/projects/"+other+"/cards/generate", map[string]any{"documentId": doc}, 404)
	check(alice, "POST", generatePath, map[string]any{"documentId": doc,
		"selector": map[string]any{"exact": "بخش ناموجود", "start": 1, "end": 10}}, 400)
	// Exercise the server-only configuration and quota errors.
	check(alice, "PUT", "/api/mcp/settings", map[string]string{"mode": "server"}, 200)
	check(alice, "POST", generatePath, map[string]any{"documentId": doc}, 429)
	check(alice, "POST", quizPath, nil, 429)
	cfg.AI = ai.Config{}
	unconfigured, err := server.New(cfg, pool, log)
	if err != nil {
		t.Fatal(err)
	}
	noAI := newClient(t, unconfigured.Handler)
	noAI.cookie = alice.cookie
	check(noAI, "POST", generatePath, map[string]any{"documentId": doc}, 409)
	check(noAI, "POST", quizPath, nil, 409)

	setting := map[string]string{"provider": "openai", "model": "test", "apiKey": "placeholder"}
	check(alice, "PUT", "/api/settings/ai/weak", setting, 200)
	check(alice, "PUT", "/api/settings/ai/medium", setting, 200)

	runner := &jobs.PracticeRunner{Pool: pool, Queries: q}
	batches := []struct {
		name    string
		data    map[string]any
		phrases []string
		link    string
		value   string
		res     string
		want    string
	}{
		{"annotation", map[string]any{"annotationIds": []string{mark}}, []string{"عمر کش", "یادداشت ضعف", "بخش پایانی"},
			"annotationId", mark, `{"cards":[{"kind":"basic","front":"زمان؟","back":"پاسخ"},{"kind":"cloze","front":"نامعتبر","back":""}]}`, "ready"},
		{"lesson", map[string]any{"taskId": taskID}, []string{"متن درس اخیر"},
			"taskId", taskID, `{"cards":[{"kind":"cloze","front":"یک [[درس]]","back":""}]}`, "ready"},
		{"document", map[string]any{"documentId": doc, "selector": map[string]any{"exact": "عمر کش", "start": 7, "end": 13}},
			[]string{"عمر کش", "بخش پایانی"}, "documentId", doc, `{"cards":[{"kind":"basic","front":"چیست؟","back":"پاسخ"}]}`, "ready"},
		{"concept", map[string]any{"conceptKeys": []string{"c1"}}, []string{"کش مرورگر", "مفهوم آزمون"},
			"conceptTitle", "کش مرورگر", `{"cards":[{"kind":"basic","front":"c1 چیست؟","back":"پاسخ","conceptKey":"c1"}]}`, "ready"},
		{"invalid", map[string]any{"documentId": doc}, []string{"بخش پایانی"},
			"", "", `{"cards":[{"kind":"basic","front":"متن بدون پاسخ","back":""}]}`, "failed"},
	}
	for _, tc := range batches {
		t.Run(tc.name, func(t *testing.T) {
			b := check(alice, "POST", generatePath, tc.data, 202)
			batchID := b["id"].(string)
			path := "/api/card-batches/" + batchID
			check(bob, "GET", path, nil, 404)
			if pending := check(alice, "GET", path, nil, 200); pending["status"] != "pending" || len(pending["cards"].([]any)) != 0 {
				t.Fatalf("pending batch: %v", pending)
			}
			calls := 0
			runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
				calls++
				checkPracticePrompt(t, tier, ai.Weak, req, "practice_cards", tc.phrases...)
				return tc.res
			})
			job := queuedPracticeJob[jobs.CardGenerateArgs](t, pool.QueryRow(ctx,
				"SELECT args FROM river_job WHERE kind = 'card_generate' AND args->>'batch_id' = $1 AND args->>'user_id' = $2", batchID, user.ID.String()))
			worker := &jobs.CardGenerateWorker{R: runner}
			if err := worker.Work(ctx, job); err != nil {
				t.Fatal(err)
			}
			if err := worker.Work(ctx, job); err != nil {
				t.Fatal(err)
			}
			got := check(alice, "GET", path, nil, 200)
			cards := got["cards"].([]any)
			if got["status"] != tc.want {
				t.Fatalf("batch status: %v", got)
			}
			if tc.want == "failed" {
				if len(cards) != 0 || got["error"] == nil || calls != 2 {
					t.Fatalf("invalid batch: %v (%d calls)", got, calls)
				}
			} else {
				if len(cards) != 1 || calls != 1 || cards[0].(map[string]any)[tc.link] != tc.value {
					t.Fatalf("generated cards: %v (%d calls)", cards, calls)
				}
			}
		})
	}

	none := check(alice, "GET", quizPath, nil, 200)
	if none["status"] != "none" || none["id"] != nil {
		t.Fatalf("quiz before start: %v", none)
	}
	started := check(alice, "POST", quizPath, nil, 202)
	qid := started["id"].(string)
	if existing := check(noAI, "POST", quizPath, nil, 202); existing["id"] != qid || existing["status"] != "pending" {
		t.Fatalf("pending quiz should be idempotent before preflight: %v", existing)
	}
	var attempts int
	countAttempts := func(want int) {
		t.Helper()
		err := pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'quiz_generate' AND args->>'quiz_id' = $1 AND args->>'user_id' = $2",
			qid, user.ID.String()).Scan(&attempts)
		if err != nil || attempts != want {
			t.Fatalf("quiz jobs = %d, want %d: %v", attempts, want, err)
		}
	}
	countAttempts(1)
	quizJob := func() *river.Job[jobs.QuizGenerateArgs] {
		return queuedPracticeJob[jobs.QuizGenerateArgs](t, pool.QueryRow(ctx,
			"SELECT args FROM river_job WHERE kind = 'quiz_generate' AND args->>'quiz_id' = $1 AND args->>'user_id' = $2 ORDER BY id DESC LIMIT 1",
			qid, user.ID.String()))
	}
	stale := quizJob()
	runner.AI = practiceAI(func(ai.Tier, ai.Request) string { return `{"items":[]}` })
	quizWorker := &jobs.QuizGenerateWorker{R: runner}
	if err := quizWorker.Work(ctx, stale); err != nil {
		t.Fatal(err)
	}
	if failed := check(alice, "GET", quizPath, nil, 200); failed["status"] != "failed" || failed["error"] == nil {
		t.Fatalf("failed quiz: %v", failed)
	}
	if retried := check(alice, "POST", quizPath, nil, 202); retried["id"] != qid || retried["status"] != "pending" {
		t.Fatalf("quiz retry: %v", retried)
	}
	countAttempts(2)
	calls := 0
	runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
		calls++
		checkPracticePrompt(t, tier, ai.Medium, req, "practice_quiz", "MOST", "یادداشت ضعف", "عمر کش",
			"کش مرورگر", `"mastery":"weak"`, "قدم اخیر", "متن درس اخیر", "زمان [[انقضا]]", "مرور با مثال مفید بود", `"rating":4`)
		return `{"items":[
			{"kind":"choice","prompt":"c1 چیست؟","correctChoiceIndex":1,"choices":["الف","ب"],"explanation":"توضیح انتخاب","conceptKey":"c1"},
			{"kind":"cloze","prompt":"پاسخ: ____ و ____","answers":["يك ۱۲","کش"],"acceptedVariants":[[],["Cache"]],"fromWeakMark":true},
			{"kind":"short","prompt":"چرا باید زمان انقضا تنظیم شود؟","modelAnswer":"برای تازه ماندن","rubric":"معیار محرمانه"}
		]}`
	})
	if err := quizWorker.Work(ctx, stale); err != nil || calls != 0 {
		t.Fatalf("a stale quiz job ran: %v (%d calls)", err, calls)
	}
	if err := quizWorker.Work(ctx, quizJob()); err != nil {
		t.Fatal(err)
	}
	ready := check(alice, "GET", quizPath, nil, 200)
	items := ready["items"].([]any)
	if ready["status"] != "ready" || len(items) != 3 {
		t.Fatalf("ready quiz: %v", ready)
	}
	for _, raw := range items {
		item := raw.(map[string]any)
		if item["correctChoiceIndex"] != nil || item["expectedAnswer"] != nil || item["feedback"] != nil ||
			item["rubric"] != nil || item["explanation"] != nil || item["gradingStatus"] != "unanswered" {
			t.Fatalf("unanswered item reveals grading material: %v", item)
		}
	}
	if first := items[0].(map[string]any); first["prompt"] != "«کش مرورگر» چیست؟" || first["conceptTitle"] != "کش مرورگر" {
		t.Fatalf("concept key not humanized: %v", first)
	}

	itemPath := func(i int) string { return "/api/quiz-items/" + items[i].(map[string]any)["id"].(string) + "/answer" }
	check(bob, "POST", itemPath(0), map[string]int{"choiceIndex": 0}, 404)
	check(alice, "POST", itemPath(0), map[string]string{"text": "wrong input"}, 400)
	choice := check(alice, "POST", itemPath(0), map[string]int{"choiceIndex": 0}, 200)
	if choice["correct"] != false || choice["correctChoiceIndex"] != float64(1) || choice["feedback"] != "توضیح انتخاب" {
		t.Fatalf("choice grade: %v", choice)
	}
	check(alice, "POST", itemPath(0), map[string]int{"choiceIndex": 1}, 409)
	check(alice, "POST", itemPath(1), map[string]any{"texts": []string{"یک 12"}}, 400)
	cloze := check(alice, "POST", itemPath(1), map[string]any{"texts": []string{" یك   ١٢ ", "CACHE"}}, 200)
	if cloze["correct"] != true || cloze["fromWeakMark"] != true || cloze["expectedAnswer"] != "يك ۱۲، کش" {
		t.Fatalf("cloze grade: %v", cloze)
	}
	markRow, err := q.LockAnnotation(ctx, sqlc.LockAnnotationParams{ID: uuid.MustParse(mark), UserID: user.ID})
	if err != nil || markRow.ResolvedAt != nil {
		t.Fatalf("weak mark changed: %v, %v", markRow.ResolvedAt, err)
	}
	short := check(alice, "POST", itemPath(2), map[string]string{"text": "بخشی از پاسخ"}, 200)
	if short["gradingStatus"] != "pending" || short["score"] != nil || short["rubric"] != nil {
		t.Fatalf("short answer state: %v", short)
	}
	check(alice, "POST", itemPath(2), map[string]string{"text": "پاسخ دوم"}, 409)
	runner.AI = practiceAI(func(tier ai.Tier, req ai.Request) string {
		checkPracticePrompt(t, tier, ai.Medium, req, "practice_grade", "معیار محرمانه", "بخشی از پاسخ")
		return `{"score":0.8,"feedback":"**درست**؛ کمی جزئیات کم بود."}`
	})
	gradeJob := queuedPracticeJob[jobs.QuizGradeArgs](t, pool.QueryRow(ctx,
		"SELECT args FROM river_job WHERE kind = 'quiz_grade' AND args->>'item_id' = $1 AND args->>'user_id' = $2", short["id"], user.ID.String()))
	grader := &jobs.QuizGradeWorker{R: runner}
	if err := grader.Work(ctx, gradeJob); err != nil {
		t.Fatal(err)
	}
	if err := grader.Work(ctx, gradeJob); err != nil {
		t.Fatal(err)
	}
	completed := check(alice, "GET", quizPath, nil, 200)
	if completed["status"] != "completed" || completed["score"] != 0.6 || completed["summary"] == nil || completed["completedAt"] == nil {
		t.Fatalf("completion: %v", completed)
	}
	graded := completed["items"].([]any)[2].(map[string]any)
	if graded["correct"] != true || graded["score"] != 0.8 || graded["feedback"] != "**درست**؛ کمی جزئیات کم بود." || graded["rubric"] != nil {
		t.Fatalf("short grade: %v", graded)
	}
	var cards int
	err = pool.QueryRow(ctx, "SELECT count(*) FROM cards WHERE user_id = $1 AND project_id = $2 AND source = 'quiz' AND back <> ''",
		user.ID, pid).Scan(&cards)
	if err != nil || cards != 2 {
		t.Fatalf("cards generated by wrong and partial answers: %d, %v", cards, err)
	}
	today := check(alice, "GET", "/api/today?tz=Asia%2FTehran", nil, 200)["practice"].([]any)
	if len(today) != 1 {
		t.Fatalf("Today practice: %v", today)
	}
	row := today[0].(map[string]any)
	if row["projectId"] != pid || row["dueCards"] != float64(1) || row["newCards"] != float64(6) || row["quizStatus"] != "completed" {
		t.Fatalf("Today practice counts: %v", row)
	}
	if got := check(bob, "GET", "/api/today?tz=Asia%2FTehran", nil, 200)["practice"].([]any); len(got) != 0 {
		t.Fatalf("foreign Today practice: %v", got)
	}
	check(alice, "DELETE", manualPath, nil, 204)
	check(alice, "DELETE", manualPath, nil, 404)
}

func checkPracticePrompt(t *testing.T, got, want ai.Tier, req ai.Request, schema string, phrases ...string) {
	t.Helper()
	if got != want || req.JSON == nil || req.JSON.Name != schema || req.MaxTokens < 16384 {
		t.Fatalf("AI request has tier %s, token budget %d, expected schema %s", got, req.MaxTokens, schema)
	}
	for _, phrase := range phrases {
		if !strings.Contains(req.User, phrase) {
			t.Errorf("AI prompt did not include %q", phrase)
		}
	}
}

func queuedPracticeJob[A river.JobArgs](t *testing.T, row interface{ Scan(...any) error }) *river.Job[A] {
	t.Helper()
	var args A
	var raw []byte
	if err := row.Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		t.Fatal(err)
	}
	return &river.Job[A]{Args: args, JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3}}
}
