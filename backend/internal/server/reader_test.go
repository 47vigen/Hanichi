package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestReaderAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	cfg := config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
		AI: ai.Config{
			Defaults:    map[ai.Tier]ai.Default{ai.Medium: {Kind: ai.OpenAI, APIKey: "test-key", Model: "test-medium"}},
			DailyLimits: map[ai.Tier]int{ai.Medium: 0},
		},
	}
	srv, err := server.New(cfg, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	alice, bob, anon := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("alice@example.com")
	bob.register("bob@example.com")
	check := func(c *client, method, path string, body any, status int, code string) map[string]any {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status || (code != "" && got["code"] != code) {
			t.Fatalf("%s %s: got %d %s, want %d %s", method, path, rec.Code, rec.Body, status, code)
		}
		return got
	}
	list := func(path string) []map[string]any {
		t.Helper()
		rec, _ := alice.do("GET", path, "", nil)
		var out []map[string]any
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out == nil {
			t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
		}
		return out
	}

	// Exercise the server-only configuration and quota errors.
	check(alice, "PUT", "/api/mcp/settings", map[string]string{"mode": "server"}, 200, "")

	const settings = "/api/me/reader-settings"
	check(anon, "GET", settings, nil, 401, "")
	defaults := map[string]any{"theme": "sepia", "faFont": "iranyekanx", "latinFont": "inter", "fontSize": float64(18), "lineHeight": 1.9, "width": "medium", "ruled": false, "translateTo": "fa"}
	if got := check(alice, "GET", settings, nil, 200, ""); !reflect.DeepEqual(got, defaults) {
		t.Fatalf("settings = %v", got)
	}
	preferences := map[string]any{"theme": "night", "faFont": "vazirmatn", "latinFont": "literata", "fontSize": float64(29), "lineHeight": 1.4, "width": "wide"}
	check(alice, "PUT", settings, preferences, 400, "invalid_request")
	preferences["fontSize"], preferences["lineHeight"] = float64(14), 2.5
	check(alice, "PUT", settings, preferences, 400, "invalid_request")
	preferences["lineHeight"], preferences["ruled"], preferences["translateTo"] = 2.4, true, "en"
	for _, method := range []string{"PUT", "GET"} {
		got := check(alice, method, settings, preferences, 200, "")
		if !reflect.DeepEqual(got, preferences) {
			t.Fatalf("saved settings = %v", got)
		}
	}
	if got := check(bob, "GET", settings, nil, 200, ""); !reflect.DeepEqual(got, defaults) {
		t.Fatalf("other user's settings = %v", got)
	}

	delete(preferences, "ruled")
	delete(preferences, "translateTo")
	for _, method := range []string{"PUT", "GET"} {
		if got := check(alice, method, settings, preferences, 200, ""); got["ruled"] != false || got["translateTo"] != "fa" {
			t.Fatalf("omitted ruled setting = %v", got)
		}
	}

	project := check(alice, "POST", "/api/projects", map[string]string{"goal": "یادگیری"}, 201, "")
	projectID := project["id"].(string)
	projectPath := "/api/projects/" + projectID
	source := check(alice, "POST", projectPath+"/sources", map[string]string{"kind": "text", "title": "متن", "text": "متن برای آزمون"}, 201, "")
	owner, err := sqlc.New(pool).GetUserByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE reader_settings SET settings = settings - 'ruled' - 'translateTo' WHERE user_id = $1", owner.ID); err != nil {
		t.Fatal(err)
	}
	if got := check(alice, "GET", settings, nil, 200, ""); got["ruled"] != false || got["translateTo"] != "fa" || got["theme"] != preferences["theme"] {
		t.Fatalf("legacy settings = %v", got)
	}
	var docID string
	err = pool.QueryRow(ctx, `INSERT INTO documents (user_id, project_id, source_id, title, position, content, char_count)
VALUES ($1,$2,$3,'سند',1,'متن برای آزمون',14) RETURNING id::text`, owner.ID, projectID, source["id"]).Scan(&docID)
	if err != nil {
		t.Fatal(err)
	}

	docPath := "/api/documents/" + docID
	{
		path := docPath + "/translation"
		fa, en := map[string]string{"lang": "fa"}, map[string]string{"lang": "en"}
		check(anon, "GET", path+"?lang=fa", nil, 401, "unauthorized")
		check(alice, "GET", path+"?lang=de", nil, 400, "invalid_request")
		check(alice, "GET", path, nil, 400, "")
		check(alice, "POST", path, map[string]string{"lang": "de"}, 400, "invalid_request")
		check(alice, "POST", path, map[string]string{}, 400, "invalid_request")
		check(bob, "GET", path+"?lang=fa", nil, 404, "document_not_found")
		check(bob, "POST", path, fa, 404, "document_not_found")
		none := map[string]any{"documentId": docID, "lang": "fa", "status": "none"}
		if got := check(alice, "GET", path+"?lang=fa", nil, 200, ""); !reflect.DeepEqual(got, none) {
			t.Fatalf("new translation = %v", got)
		}
		check(alice, "POST", path, fa, 409, "ai_not_configured")

		quotaCfg := cfg
		quotaCfg.AI = ai.Config{
			Defaults:    map[ai.Tier]ai.Default{ai.Weak: {Kind: ai.OpenAI, APIKey: "test-key", Model: "test-weak"}},
			DailyLimits: map[ai.Tier]int{ai.Weak: 0},
		}
		quotaServer, err := server.New(quotaCfg, pool, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		quotaClient := &client{t: t, h: quotaServer.Handler, cookie: alice.cookie}
		check(quotaClient, "POST", path, fa, 429, "quota_exceeded")

		const weak = "/api/settings/ai/weak"
		weakSettings := map[string]string{"provider": "openai", "model": "test", "apiKey": "placeholder"}
		check(alice, "PUT", weak, weakSettings, 200, "")
		pending := check(alice, "POST", path, fa, 202, "")
		if pending["status"] != "pending" || pending["progress"] != float64(0) {
			t.Fatalf("pending translation = %v", pending)
		}
		check(alice, "DELETE", weak, nil, 204, "")
		if got := check(alice, "POST", path, fa, 202, ""); !reflect.DeepEqual(got, pending) {
			t.Fatalf("repeated pending translation = %v", got)
		}
		if got := check(alice, "GET", path+"?lang=fa", nil, 200, ""); !reflect.DeepEqual(got, pending) {
			t.Fatalf("polled pending translation = %v", got)
		}
		check(alice, "POST", path, en, 409, "ai_not_configured")

		if _, err := pool.Exec(ctx, "UPDATE doc_translations SET status = 'ready', content = 'ترجمه', progress = 100 WHERE user_id = $1 AND document_id = $2 AND lang = 'fa'", owner.ID, docID); err != nil {
			t.Fatal(err)
		}
		ready := check(alice, "POST", path, fa, 202, "")
		if ready["status"] != "ready" || ready["content"] != "ترجمه" || ready["progress"] != nil {
			t.Fatalf("ready translation = %v", ready)
		}

		assertJobs := func(want int) {
			t.Helper()
			var n int
			err := pool.QueryRow(ctx, `SELECT count(*) FROM river_job
				WHERE kind = 'doc_translate' AND args->>'user_id' = $1 AND queue = 'ai'`, owner.ID.String()).Scan(&n)
			if err != nil || n != want {
				t.Fatalf("translation jobs = %d, want %d, error = %v", n, want, err)
			}
		}
		assertJobs(1)
		if _, err := pool.Exec(ctx, "UPDATE doc_translations SET status = 'failed', content = NULL, error = 'خطا' WHERE user_id = $1 AND document_id = $2 AND lang = 'fa'", owner.ID, docID); err != nil {
			t.Fatal(err)
		}
		check(alice, "PUT", weak, weakSettings, 200, "")
		type result struct {
			status int
			body   map[string]any
		}
		retries := make(chan result, 2)
		for range 2 {
			go func() {
				rec, body := alice.json("POST", path, fa)
				retries <- result{rec.Code, body}
			}()
		}
		retry, repeated := <-retries, <-retries
		if retry.status != 202 || !reflect.DeepEqual(retry, repeated) || retry.body["status"] != "pending" ||
			retry.body["progress"] != float64(0) || retry.body["content"] != nil || retry.body["error"] != nil {
			t.Fatalf("retried translation = %v and %v", retry, repeated)
		}
		assertJobs(2)
		check(alice, "DELETE", weak, nil, 204, "")
	}
	annotations := docPath + "/annotations"
	notebook := projectPath + "/annotations"
	questions := docPath + "/questions"
	sel := func(exact string, start, end int) map[string]any {
		return map[string]any{"exact": exact, "start": start, "end": end}
	}
	passage := sel("متن", 0, 3)
	for _, path := range []string{annotations, notebook, questions} {
		check(bob, "GET", path, nil, 404, "")
		if got := list(path); len(got) != 0 {
			t.Fatalf("expected empty list for %s", path)
		}
	}
	annotation := func(kind string, selector map[string]any) map[string]any {
		return map[string]any{"kind": kind, "selector": selector}
	}
	check(bob, "POST", annotations, annotation("highlight", passage), 404, "document_not_found")
	check(alice, "POST", annotations, annotation("highlight", sel("متن", 3, 3)), 400, "")
	check(alice, "POST", annotations, annotation("highlight", sel(" ", 0, 1)), 400, "")
	check(alice, "POST", annotations, annotation("note", passage), 400, "")
	color := annotation("weak", passage)
	color["color"] = "blue"
	check(alice, "POST", annotations, color, 400, "")
	read := check(alice, "POST", annotations, annotation("reread", sel("آزمون", 9, 14)), 201, "")
	highlight := check(alice, "POST", annotations, annotation("highlight", passage), 201, "")
	if highlight["color"] != "yellow" || read["color"] != nil {
		t.Fatalf("annotation colors = %v and %v", highlight["color"], read["color"])
	}
	noteInput := annotation("note", passage)
	noteInput["body"] = "یادداشت"
	note := check(alice, "POST", annotations, noteInput, 201, "")
	if got := list(annotations); len(got) != 3 || got[2]["id"] != read["id"] {
		t.Fatalf("document annotations = %v", got)
	}
	if got := list(notebook); len(got) != 3 || got[0]["id"] != note["id"] || got[0]["documentTitle"] != "سند" {
		t.Fatalf("notebook = %v", got)
	}
	if got := list(notebook + "?kind=highlight"); len(got) != 1 || got[0]["id"] != highlight["id"] {
		t.Fatalf("filtered notebook = %v", got)
	}

	highlightPath := "/api/annotations/" + highlight["id"].(string)
	change := map[string]string{"color": "blue", "body": "توضیح"}
	check(bob, "PATCH", highlightPath, change, 404, "annotation_not_found")
	check(bob, "DELETE", highlightPath, nil, 404, "annotation_not_found")
	check(alice, "PATCH", highlightPath, map[string]bool{"resolved": false}, 400, "")
	if got := check(alice, "PATCH", highlightPath, change, 200, ""); got["color"] != "blue" || got["body"] != "توضیح" {
		t.Fatalf("updated highlight = %v", got)
	}
	if got := check(alice, "PATCH", highlightPath, map[string]any{"body": nil}, 200, ""); got["body"] != nil || got["color"] != "blue" {
		t.Fatalf("cleared highlight = %v", got)
	}
	notePath := "/api/annotations/" + note["id"].(string)
	if got := check(alice, "PATCH", notePath, map[string]string{"color": "green"}, 200, ""); got["body"] != "یادداشت" || got["color"] != "green" {
		t.Fatalf("updated note = %v", got)
	}
	check(alice, "PATCH", notePath, map[string]any{"body": nil}, 400, "")
	rereadPath := "/api/annotations/" + read["id"].(string)
	check(alice, "PATCH", rereadPath, map[string]string{"color": "pink"}, 400, "")
	for _, resolved := range []bool{true, false} {
		got := check(alice, "PATCH", rereadPath, map[string]bool{"resolved": resolved}, 200, "")
		if (got["resolvedAt"] != nil) != resolved {
			t.Fatalf("resolved=%t, annotation = %v", resolved, got)
		}
	}
	check(alice, "DELETE", highlightPath, nil, 204, "")
	check(alice, "DELETE", highlightPath, nil, 404, "annotation_not_found")

	check(alice, "POST", questions, map[string]any{"mode": "ask", "question": " "}, 400, "")
	check(alice, "POST", questions, map[string]any{"mode": "simplify"}, 400, "")
	check(alice, "POST", questions, map[string]any{"mode": "translate", "selector": sel("متن", 3, 2)}, 400, "")
	check(alice, "POST", questions, map[string]any{"mode": "translate", "selector": passage}, 409, "ai_not_configured")
	ask := map[string]any{"mode": "ask", "question": "چرا؟", "selector": nil}
	check(bob, "POST", questions, ask, 404, "document_not_found")
	check(alice, "POST", questions, ask, 429, "quota_exceeded")
	check(alice, "PUT", "/api/settings/ai/medium", map[string]string{"provider": "openai", "model": "test", "apiKey": "placeholder"}, 200, "")
	question := check(alice, "POST", questions, ask, 202, "")
	second := check(alice, "POST", questions, map[string]any{"mode": "explain", "selector": passage}, 202, "")
	if got := list(questions); len(got) != 2 || got[0]["id"] != second["id"] {
		t.Fatalf("question list = %v", got)
	}
	questionPath := "/api/questions/" + question["id"].(string)
	check(bob, "GET", questionPath, nil, 404, "question_not_found")
	check(bob, "DELETE", questionPath, nil, 404, "question_not_found")
	if got := check(alice, "GET", questionPath, nil, 200, ""); got["status"] != "pending" || got["selector"] != nil || got["answer"] != nil {
		t.Fatalf("pending question = %v", got)
	}
	var jobsCount int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = 'doc_question' AND args->>'user_id' = $1 AND queue = 'ai'`, owner.ID.String()).Scan(&jobsCount)
	if err != nil || jobsCount != 2 {
		t.Fatalf("enqueued jobs = %d, error = %v", jobsCount, err)
	}
	check(alice, "DELETE", questionPath, nil, 204, "")
	check(alice, "GET", questionPath, nil, 404, "question_not_found")

	insertID := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, query+" RETURNING id::text", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	planID := insertID("INSERT INTO plans (project_id, user_id, status) VALUES ($1, $2, 'ready')", projectID, owner.ID)
	stepID := insertID("INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1, $2, 1, 'قدم', 'خلاصه')", planID, owner.ID)
	insertTask := func(position int, kind, status string) string {
		t.Helper()
		return insertID(`INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes, lesson_status, lesson_content)
VALUES ($1, $2, $3, $4, $5, 'درس', 10, $6, '# متن درس')`, planID, stepID, owner.ID, position, kind, status)
	}
	lesson := insertTask(1, "lesson", "ready")
	unreadyLesson := insertTask(2, "lesson", "generating")
	nonLesson := insertTask(3, "recap", "ready")
	taskPath := "/api/tasks/" + lesson
	lessonAnnotations, lessonQuestions := taskPath+"/annotations", taskPath+"/questions"
	for _, tc := range []struct {
		client *client
		taskID string
	}{
		{bob, lesson}, {alice, unreadyLesson}, {alice, nonLesson},
	} {
		path := "/api/tasks/" + tc.taskID
		check(tc.client, "GET", path+"/annotations", nil, 404, "task_not_found")
		check(tc.client, "POST", path+"/annotations", noteInput, 404, "task_not_found")
		check(tc.client, "GET", path+"/questions", nil, 404, "task_not_found")
		check(tc.client, "POST", path+"/questions", ask, 404, "task_not_found")
	}
	check(anon, "GET", lessonAnnotations, nil, 401, "")
	check(anon, "POST", lessonQuestions, ask, 401, "")
	if len(list(lessonAnnotations)) != 0 || len(list(lessonQuestions)) != 0 {
		t.Fatal("a new lesson should have empty annotation and question lists")
	}
	check(alice, "POST", lessonAnnotations, annotation("note", passage), 400, "invalid_request")
	lessonNote := check(alice, "POST", lessonAnnotations, noteInput, 201, "")
	if lessonNote["taskId"] != lesson || lessonNote["documentId"] != nil || lessonNote["projectId"] != projectID {
		t.Fatalf("lesson note = %v", lessonNote)
	}
	if got := list(lessonAnnotations); len(got) != 1 || got[0]["id"] != lessonNote["id"] {
		t.Fatalf("lesson annotations = %v", got)
	}
	if got := list(annotations); len(got) != 2 {
		t.Fatalf("document annotations = %v", got)
	}
	if got := list(notebook); len(got) != 3 {
		t.Fatalf("mixed notebook = %v", got)
	}
	if got := list(notebook + "?kind=note"); len(got) != 2 ||
		got[0]["taskTitle"] != "درس" || got[0]["taskId"] != lesson || got[0]["documentTitle"] != nil ||
		got[1]["documentTitle"] != "سند" || got[1]["documentId"] != docID || got[1]["taskTitle"] != nil {
		t.Fatalf("filtered mixed notebook = %v", got)
	}
	lessonNotePath := "/api/annotations/" + lessonNote["id"].(string)
	check(bob, "PATCH", lessonNotePath, change, 404, "annotation_not_found")
	check(bob, "DELETE", lessonNotePath, nil, 404, "annotation_not_found")
	if got := check(alice, "PATCH", lessonNotePath, change, 200, ""); got["body"] != change["body"] || got["taskId"] != lesson {
		t.Fatalf("updated lesson note = %v", got)
	}
	if _, err := pool.Exec(ctx, "UPDATE plan_tasks SET lesson_content = '# متن جدید' WHERE id = $1", lesson); err != nil {
		t.Fatal(err)
	}
	if got := list(lessonAnnotations); len(got) != 1 || got[0]["id"] != lessonNote["id"] {
		t.Fatalf("lesson annotations after regeneration = %v", got)
	}
	check(alice, "DELETE", lessonNotePath, nil, 204, "")
	if got := list(lessonAnnotations); len(got) != 0 {
		t.Fatalf("lesson annotations after delete = %v", got)
	}

	check(alice, "POST", lessonQuestions, map[string]any{"mode": "simplify"}, 400, "invalid_request")
	check(alice, "POST", lessonQuestions, map[string]any{"mode": "translate", "selector": passage}, 409, "ai_not_configured")
	const medium = "/api/settings/ai/medium"
	check(alice, "DELETE", medium, nil, 204, "")
	check(alice, "POST", lessonQuestions, ask, 429, "quota_exceeded")
	check(alice, "PUT", medium, map[string]string{"provider": "openai", "model": "test", "apiKey": "placeholder"}, 200, "")
	lessonQuestion := check(alice, "POST", lessonQuestions, ask, 202, "")
	if lessonQuestion["taskId"] != lesson || lessonQuestion["documentId"] != nil || lessonQuestion["status"] != "pending" {
		t.Fatalf("lesson question = %v", lessonQuestion)
	}
	if got := list(lessonQuestions); len(got) != 1 || !reflect.DeepEqual(got[0], lessonQuestion) {
		t.Fatalf("lesson questions = %v", got)
	}
	if got := list(questions); len(got) != 1 || got[0]["id"] != second["id"] {
		t.Fatalf("document questions = %v", got)
	}
	err = pool.QueryRow(ctx, `SELECT count(*) FROM river_job
WHERE kind = 'doc_question' AND queue = 'ai' AND args->>'question_id' = $1`, lessonQuestion["id"]).Scan(&jobsCount)
	if err != nil || jobsCount != 1 {
		t.Fatalf("enqueued lesson question jobs = %d, error = %v", jobsCount, err)
	}
	lessonQuestionPath := "/api/questions/" + lessonQuestion["id"].(string)
	check(bob, "GET", lessonQuestionPath, nil, 404, "question_not_found")
	check(bob, "DELETE", lessonQuestionPath, nil, 404, "question_not_found")
	if got := check(alice, "GET", lessonQuestionPath, nil, 200, ""); !reflect.DeepEqual(got, lessonQuestion) {
		t.Fatalf("polled lesson question = %v", got)
	}
	check(alice, "DELETE", lessonQuestionPath, nil, 204, "")
	check(alice, "GET", lessonQuestionPath, nil, 404, "question_not_found")

	translated := map[string]any{"kind": "reread", "selector": sel("translated passage", 40, 58), "translationLang": "fa"}
	translatedQuestion := map[string]any{"mode": "explain", "selector": translated["selector"], "translationLang": "fa"}
	check(alice, "POST", lessonAnnotations, translated, 400, "invalid_request")
	check(alice, "POST", lessonQuestions, translatedQuestion, 400, "invalid_request")
	check(alice, "POST", annotations, translated, 400, "invalid_request") // Pending retry.
	check(alice, "POST", questions, translatedQuestion, 400, "invalid_request")
	check(alice, "POST", annotations, map[string]any{"kind": "note", "body": " "}, 400, "invalid_request")
	check(alice, "POST", annotations, map[string]any{"kind": "highlight", "selector": nil}, 400, "invalid_request")
	if _, err := pool.Exec(ctx, `UPDATE doc_translations SET status = 'ready',
		content = 'translated passage', progress = 100 WHERE user_id = $1 AND document_id = $2 AND lang = 'fa'`, owner.ID, docID); err != nil {
		t.Fatal(err)
	}

	free := check(alice, "POST", annotations, map[string]any{"kind": "note", "body": "Document thought"}, 201, "")
	freeLesson := check(alice, "POST", lessonAnnotations, map[string]any{"kind": "note", "selector": nil, "body": "Lesson thought"}, 201, "")
	for _, note := range []map[string]any{free, freeLesson} {
		if value, present := note["selector"]; !present || value != nil || note["translationLang"] != nil {
			t.Fatalf("free note = %v", note)
		}
	}
	translationMark := check(alice, "POST", annotations, translated, 201, "")
	translationID := translationMark["id"].(string)
	anchoredLesson := check(alice, "POST", lessonAnnotations, noteInput, 201, "")
	if got := list(annotations); len(got) != 4 || got[2]["id"] != translationID || got[2]["translationLang"] != "fa" ||
		!reflect.DeepEqual(got[2]["selector"], translationMark["selector"]) || got[3]["id"] != free["id"] || got[0]["translationLang"] != nil {
		t.Fatalf("document annotations with translated mark and free note = %v", got)
	}
	if got := list(lessonAnnotations); len(got) != 2 || got[0]["id"] != anchoredLesson["id"] || got[1]["id"] != freeLesson["id"] {
		t.Fatalf("lesson annotations with free note = %v", got)
	}
	notebookByID := make(map[any]map[string]any)
	for _, row := range list(notebook) {
		notebookByID[row["id"]] = row
	}
	if notebookByID[translationID]["translationLang"] != "fa" || notebookByID[free["id"]]["body"] != "Document thought" ||
		notebookByID[freeLesson["id"]]["body"] != "Lesson thought" {
		t.Fatalf("notebook with translated mark and free notes = %v", notebookByID)
	}

	if _, err := pool.Exec(ctx, "UPDATE annotations SET created_at = now() - interval '2 days' WHERE id IN ($1, $2, $3, $4)",
		translationID, free["id"], freeLesson["id"], read["id"]); err != nil {
		t.Fatal(err)
	}
	today := check(alice, "GET", "/api/today?tz=UTC", nil, 200, "")
	rereads := today["rereads"].([]any)
	quotes := make(map[any]any)
	for _, entry := range rereads {
		item := entry.(map[string]any)
		quotes[item["annotationId"]] = item["quote"]
	}
	if len(rereads) != 2 || quotes[translationID] != "translated passage" || quotes[read["id"]] != "آزمون" {
		t.Fatalf("Today rereads = %v", rereads)
	}
	freePath := "/api/annotations/" + free["id"].(string)
	if got := check(alice, "PATCH", freePath, map[string]string{"body": "Updated thought"}, 200, ""); got["body"] != "Updated thought" || got["selector"] != nil {
		t.Fatalf("updated free note = %v", got)
	}
	check(alice, "DELETE", freePath, nil, 204, "")

	queued := check(alice, "POST", questions, translatedQuestion, 202, "")
	if queued["translationLang"] != "fa" || queued["status"] != "pending" {
		t.Fatalf("queued translation question = %v", queued)
	}
	if got := check(alice, "GET", "/api/questions/"+queued["id"].(string), nil, 200, ""); !reflect.DeepEqual(got, queued) {
		t.Fatalf("saved translation question = %v", got)
	}
	if _, err := pool.Exec(ctx, "UPDATE doc_translations SET status = 'failed', content = NULL WHERE document_id = $1 AND lang = 'fa'", docID); err != nil {
		t.Fatal(err)
	}
	check(alice, "PUT", "/api/settings/ai/weak", map[string]string{"provider": "openai", "model": "test", "apiKey": "placeholder"}, 200, "")
	check(alice, "POST", docPath+"/translation", map[string]string{"lang": "fa"}, 202, "")
	translationPath := "/api/annotations/" + translationID
	if got := check(alice, "PATCH", translationPath, map[string]bool{"resolved": true}, 200, ""); got["resolvedAt"] == nil ||
		got["translationLang"] != "fa" || !reflect.DeepEqual(got["selector"], translationMark["selector"]) {
		t.Fatalf("updated mark after translation retry = %v", got)
	}
	check(alice, "DELETE", translationPath, nil, 204, "")
	if got := list(annotations); len(got) != 2 {
		t.Fatalf("document annotations after deletion = %v", got)
	}
}
