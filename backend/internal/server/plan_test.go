package server_test

import (
	"context"
	"encoding/base64"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestPlanAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
		AI: ai.Config{
			Defaults:    map[ai.Tier]ai.Default{ai.Medium: {Kind: ai.OpenAI, APIKey: "test-key", Model: "test-medium"}},
			DailyLimits: map[ai.Tier]int{ai.Medium: 0},
		},
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	alice, bob, anon := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("alice@example.com")
	bob.register("bob@example.com")
	if rec, _ := anon.do("GET", "/api/today", "", nil); rec.Code != 401 {
		t.Fatalf("anonymous Today = %d", rec.Code)
	}
	check := func(c *client, method, path string, body any, status int, code string) map[string]any {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status || (code != "" && got["code"] != code) {
			t.Fatalf("%s %s: got %d %s, want %d %s", method, path, rec.Code, rec.Body, status, code)
		}
		return got
	}

	// Exercise the server-only configuration and quota errors.
	check(alice, "PUT", "/api/mcp/settings", map[string]string{"mode": "server"}, 200, "")

	p := check(alice, "POST", "/api/projects", map[string]string{"goal": "یادگیری"}, 201, "")
	pid := p["id"].(string)
	projectPath := "/api/projects/" + pid
	planPath := projectPath + "/plan"
	check(alice, "GET", "/api/today?tz=Mars%2FOlympus", nil, 400, "invalid_timezone")
	check(alice, "GET", planPath, nil, 404, "plan_not_found")
	check(alice, "POST", planPath, nil, 409, "assessment_incomplete")

	u, err := q.GetUserByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO assessments (project_id, user_id, status, result) VALUES ($1, $2, 'completed', '{\"level\":\"beginner\"}')", pid, u.ID)
	check(alice, "POST", planPath, nil, 409, "ai_not_configured")
	var planID, step1, step2, recap, lesson, last string
	insert := func(dst *string, query string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, query+" RETURNING id::text", args...).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	insert(&planID, "INSERT INTO plans (project_id,user_id) VALUES ($1,$2)", pid, u.ID)
	check(alice, "POST", planPath, nil, 409, "plan_generating")
	check(alice, "POST", planPath+"/retry", nil, 409, "wrong_stage")
	exec("UPDATE plans SET status = 'failed' WHERE id = $1 AND user_id = $2", planID, u.ID)
	check(alice, "POST", planPath+"/retry", nil, 409, "ai_not_configured")
	setting := map[string]string{"provider": "openai", "model": "test", "apiKey": "placeholder"}
	check(alice, "PUT", "/api/settings/ai/strong", setting, 200, "")
	retried := check(alice, "POST", planPath+"/retry", nil, 202, "")
	if retried["id"] != planID || retried["status"] != "generating" || retried["error"] != nil {
		t.Fatalf("retry=%v", retried)
	}
	exec("UPDATE plans SET status = 'ready' WHERE id = $1 AND user_id = $2", planID, u.ID)
	exec("UPDATE projects SET status = 'planned' WHERE id = $1 AND user_id = $2", pid, u.ID)
	const stepSQL = "INSERT INTO plan_steps (plan_id,user_id,position,title,summary) VALUES ($1,$2,$3,'قدم','خلاصه')"
	insert(&step1, stepSQL, planID, u.ID, 1)
	insert(&step2, stepSQL, planID, u.ID, 2)
	const taskSQL = "INSERT INTO plan_tasks (plan_id,step_id,user_id,position,kind,title,minutes) VALUES ($1,$2,$3,$4,$5,'کار',$6)"
	insert(&recap, taskSQL, planID, step1, u.ID, 1, "recap", 8)
	insert(&lesson, taskSQL, planID, step1, u.ID, 2, "lesson", 12)
	insert(&last, taskSQL, planID, step2, u.ID, 1, "exercise", 15)

	taskPath := "/api/tasks/" + lesson
	feedbackPath := "/api/steps/" + step1 + "/feedback"
	rating := map[string]any{"rating": 5, "comment": "مثال‌ها روشن بودند."}
	check(anon, "PUT", feedbackPath, rating, 401, "unauthorized")
	check(bob, "PUT", feedbackPath, rating, 404, "step_not_found")
	check(alice, "PUT", "/api/steps/00000000-0000-0000-0000-000000000001/feedback", rating, 404, "step_not_found")
	for _, invalid := range []map[string]any{
		{"rating": 0}, {"rating": 6}, {"comment": "missing rating"},
		{"rating": 5, "comment": strings.Repeat("آ", 2001)}, {"rating": 5, "comment": "\x00"},
	} {
		check(alice, "PUT", feedbackPath, invalid, 400, "invalid_request")
	}
	if got := check(alice, "GET", taskPath, nil, 200, ""); got["stepFeedback"] != nil {
		t.Fatalf("task initially has feedback: %v", got)
	}
	feedback := check(alice, "PUT", feedbackPath, rating, 200, "")
	if feedback["rating"] != float64(5) || feedback["comment"] != rating["comment"] {
		t.Fatalf("saved feedback = %v", feedback)
	}
	firstUpdated, err := time.Parse(time.RFC3339Nano, feedback["updatedAt"].(string))
	if err != nil {
		t.Fatal(err)
	}
	feedback = check(alice, "PUT", feedbackPath, map[string]int{"rating": 1}, 200, "")
	secondUpdated, err := time.Parse(time.RFC3339Nano, feedback["updatedAt"].(string))
	if err != nil || !secondUpdated.After(firstUpdated) || feedback["rating"] != float64(1) || feedback["comment"] != "" {
		t.Fatalf("updated feedback = %v, first updated at %v, error %v", feedback, firstUpdated, err)
	}
	feedback = check(alice, "PUT", feedbackPath, map[string]any{"rating": 2, "comment": strings.Repeat("آ", 2000)}, 200, "")
	var feedbackCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM step_feedback WHERE step_id = $1", step1).Scan(&feedbackCount); err != nil || feedbackCount != 1 {
		t.Fatalf("feedback count = %d, error %v", feedbackCount, err)
	}
	planSteps := check(alice, "GET", planPath, nil, 200, "")["steps"].([]any)
	todayItems := check(alice, "GET", "/api/today", nil, 200, "")["items"].([]any)
	todayStep := todayItems[0].(map[string]any)["step"].(map[string]any)
	for label, got := range map[string]any{
		"plan":  planSteps[0].(map[string]any)["feedback"],
		"task":  check(alice, "GET", taskPath, nil, 200, "")["stepFeedback"],
		"today": todayStep["feedback"],
	} {
		if !reflect.DeepEqual(got, feedback) {
			t.Errorf("%s feedback = %v, want saved feedback", label, got)
		}
	}
	if got := planSteps[1].(map[string]any)["feedback"]; got != nil {
		t.Fatalf("second step has feedback: %v", got)
	}
	done := map[string]bool{"done": true}
	for _, path := range []string{planPath, taskPath} {
		check(bob, "GET", path, nil, 404, "")
	}
	check(bob, "POST", planPath, nil, 404, "project_not_found")
	check(bob, "POST", planPath+"/retry", nil, 404, "project_not_found")
	check(bob, "POST", taskPath+"/lesson", nil, 404, "task_not_found")
	check(bob, "PUT", taskPath+"/done", done, 404, "task_not_found")
	notePath := taskPath + "/note"
	note := "این پاسخ من است."
	check(bob, "PUT", notePath, map[string]string{"body": note}, 404, "task_not_found")
	check(alice, "PUT", notePath, map[string]string{"body": strings.Repeat("آ", 20001)}, 400, "invalid_request")
	check(alice, "PUT", notePath, map[string]string{"body": note}, 200, "")
	if got := check(alice, "GET", taskPath, nil, 200, ""); got["note"] != note {
		t.Fatalf("task note = %v", got["note"])
	}
	check(alice, "PUT", notePath, map[string]string{"body": ""}, 200, "")
	if got := check(alice, "GET", taskPath, nil, 200, ""); got["note"] != nil {
		t.Fatalf("cleared task note = %v", got["note"])
	}

	check(alice, "POST", "/api/tasks/"+recap+"/lesson", nil, 409, "not_a_lesson")
	check(alice, "POST", taskPath+"/lesson", nil, 429, "quota_exceeded")
	check(alice, "PUT", "/api/settings/ai/medium", setting, 200, "")
	got := check(alice, "POST", taskPath+"/lesson", nil, 202, "")
	if got["lessonStatus"] != "generating" || got["prevTaskId"] != recap || got["nextTaskId"] != last || got["totalSteps"] != float64(2) {
		t.Fatalf("lesson detail=%v", got)
	}
	check(alice, "DELETE", "/api/settings/ai/medium", nil, 204, "")
	check(alice, "POST", taskPath+"/lesson", nil, 202, "")
	exec("UPDATE plan_tasks SET lesson_status = 'ready', lesson_content = 'درس' WHERE id = $1 AND user_id = $2", lesson, u.ID)
	if got := check(alice, "POST", taskPath+"/lesson", nil, 202, ""); got["lessonStatus"] != "ready" || got["lessonContent"] != "درس" {
		t.Fatalf("ready lesson=%v", got)
	}
	first := check(alice, "PUT", taskPath+"/done", done, 200, "")
	again := check(alice, "PUT", taskPath+"/done", done, 200, "")
	if first["doneAt"] == nil || first["doneAt"] != again["doneAt"] {
		t.Fatalf("done timestamp changed: %v / %v", first, again)
	}
	progress := check(alice, "GET", planPath, nil, 200, "")
	if progress["remainingMinutes"] != float64(23) || progress["steps"].([]any)[0].(map[string]any)["status"] != "in_progress" {
		t.Fatalf("partial progress=%v", progress)
	}
	check(alice, "PUT", "/api/tasks/"+recap+"/done", done, 200, "")
	progress = check(alice, "GET", planPath, nil, 200, "")
	if progress["completedSteps"] != float64(1) || progress["steps"].([]any)[0].(map[string]any)["completedAt"] == nil {
		t.Fatalf("step completion=%v", progress)
	}
	if got := check(alice, "GET", projectPath, nil, 200, ""); got["status"] != "active" {
		t.Fatalf("project did not become active: %v", got)
	}
	check(alice, "PUT", taskPath+"/done", map[string]bool{"done": false}, 200, "")
	progress = check(alice, "GET", planPath, nil, 200, "")
	if progress["completedSteps"] != float64(0) || progress["steps"].([]any)[0].(map[string]any)["completedAt"] != nil {
		t.Fatalf("step completion did not clear: %v", progress)
	}

	var failedLesson, nextLesson, laterLesson string
	insert(&failedLesson, taskSQL, planID, step1, u.ID, 3, "lesson", 10)
	insert(&nextLesson, taskSQL, planID, step2, u.ID, 2, "lesson", 10)
	insert(&laterLesson, taskSQL, planID, step2, u.ID, 3, "lesson", 10)
	exec("UPDATE plan_tasks SET lesson_status = 'failed', lesson_error = 'old failure' WHERE id = $1", failedLesson)
	checkLesson := func(id, want string) {
		t.Helper()
		got := check(alice, "GET", "/api/tasks/"+id, nil, 200, "")
		if got["lessonStatus"] != want || (want != "failed" && got["lessonError"] != nil) {
			t.Fatalf("lesson %s = %v, want status %s", id, got, want)
		}
	}
	check(alice, "PUT", "/api/tasks/"+last+"/done", map[string]bool{"done": false}, 200, "")
	checkLesson(failedLesson, "failed")
	checkLesson(nextLesson, "none")

	// The earlier ready lesson uses one slot even when a later task is completed.
	check(alice, "PUT", "/api/tasks/"+last+"/done", done, 200, "")
	checkLesson(failedLesson, "generating")
	checkLesson(nextLesson, "none")
	check(alice, "PUT", taskPath+"/done", done, 200, "")
	check(alice, "PUT", taskPath+"/done", done, 200, "")
	checkLesson(nextLesson, "generating")
	checkLesson(laterLesson, "none")
	if got := check(alice, "POST", "/api/tasks/"+nextLesson+"/lesson", nil, 202, ""); got["lessonStatus"] != "generating" {
		t.Fatalf("on-demand request for prefetched lesson = %v", got)
	}
	var prefetched []string
	if err := pool.QueryRow(ctx, `SELECT array_agg(args->>'task_id' ORDER BY id) FROM river_job
		WHERE kind = 'lesson_generate' AND args->>'task_id' != $1 AND args->>'prefetch' = 'true'`, lesson).Scan(&prefetched); err != nil {
		t.Fatal(err)
	}
	if len(prefetched) != 2 || prefetched[0] != failedLesson || prefetched[1] != nextLesson {
		t.Fatalf("prefetch jobs = %v, want [%s %s]", prefetched, failedLesson, nextLesson)
	}
	var jobCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'lesson_generate'").Scan(&jobCount); err != nil || jobCount != 3 {
		t.Fatalf("lesson job count = %d, want 3: %v", jobCount, err)
	}

	rebuilt := check(alice, "POST", planPath, nil, 202, "")
	if rebuilt["id"] == planID {
		t.Fatalf("plan was not replaced: %v", rebuilt)
	}
	check(alice, "PUT", feedbackPath, rating, 404, "step_not_found")
	recent, err := q.ListRecentStepFeedback(ctx, sqlc.ListRecentStepFeedbackParams{UserID: u.ID, ProjectID: uuid.MustParse(pid)})
	if err != nil || len(recent) != 1 || !recent[0].SameProject || recent[0].Rating != 2 || recent[0].Comment != feedback["comment"] || recent[0].StepTitle != "قدم" {
		t.Fatalf("feedback after rebuild = %+v, error %v", recent, err)
	}
}
