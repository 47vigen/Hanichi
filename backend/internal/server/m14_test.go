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
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

// Group content is generated once by the creator: readiness gates sharing, member copies receive the
// creator's lessons and exercises, later generations propagate, and members never generate on their own.
func TestGroupContentSharing(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("g", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
		AI: ai.Config{
			Defaults:    map[ai.Tier]ai.Default{ai.Medium: {Kind: ai.OpenAI, APIKey: "stub", Model: "medium-test"}},
			DailyLimits: map[ai.Tier]int{ai.Medium: 100},
		},
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	alice, bob, carol := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("alice-m14@example.com")
	bob.register("bob-m14@example.com")
	carol.register("carol-m14@example.com")

	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	lookup := func(query string, args ...any) string {
		t.Helper()
		var out string
		if err := pool.QueryRow(ctx, query, args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	check := func(c *client, method, path string, body any, status int, code string) map[string]any {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status || (code != "" && got["code"] != code) {
			t.Fatalf("%s %s: got %d %s, want %d %s", method, path, rec.Code, rec.Body, status, code)
		}
		return got
	}
	id := func(query string, args ...any) string { return lookup(query+" RETURNING id::text", args...) }
	aliceID := lookup("SELECT id::text FROM users WHERE email = 'alice-m14@example.com'")
	bobID := lookup("SELECT id::text FROM users WHERE email = 'bob-m14@example.com'")
	jobs := func(kind string) string {
		return lookup("SELECT count(*)::text FROM river_job WHERE kind = $1", kind)
	}
	readiness := func(c *client, project string) api.ShareReadiness {
		t.Helper()
		var out api.ShareReadiness
		rec, _ := c.json("GET", "/api/projects/"+project+"/share-readiness", nil)
		if rec.Code != 200 {
			t.Fatalf("readiness: %d %s", rec.Code, rec.Body)
		}
		decode(t, rec.Body.Bytes(), &out)
		return out
	}

	// A plan with three lessons (ready, none, failed) and three exercises (not applicable, no row, pending).
	project := id(`INSERT INTO projects (user_id, title, goal, status) VALUES ($1, 'گروه', 'هدف', 'planned')`, aliceID)
	plan := id(`INSERT INTO plans (project_id, user_id, status, overview) VALUES ($1, $2, 'ready', 'طرح')`, project, aliceID)
	step1 := id(`INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1, $2, 1, 'اول', 'خ')`, plan, aliceID)
	step2 := id(`INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1, $2, 2, 'دوم', 'خ')`, plan, aliceID)
	task := func(step string, pos int, kind, status string, content any) string {
		return id(`INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes, lesson_status, lesson_content)
			VALUES ($1, $2, $3, $4, $5, $6, 10, $7, $8)`, plan, step, aliceID, pos, kind, kind+status, status, content)
	}
	lessonNone := task(step1, 1, "lesson", "none", nil)
	lessonFailed := task(step1, 2, "lesson", "failed", nil)
	exerciseNone := task(step1, 3, "exercise", "none", nil)
	task(step1, 4, "recap", "none", nil)
	exerciseNA := task(step2, 1, "exercise", "none", nil)
	exercisePending := task(step2, 2, "exercise", "none", nil)
	lessonReady := task(step2, 3, "lesson", "ready", "درس آماده")
	exec(`INSERT INTO code_exercises (user_id, project_id, task_id, status) VALUES ($1, $2, $3, 'not_applicable'), ($1, $2, $4, 'pending')`,
		aliceID, project, exerciseNA, exercisePending)

	r := readiness(alice, project)
	if r.Ready || !r.PlanReady || r.Lessons != (api.ContentProgress{Total: 3, Ready: 1, Failed: 1}) ||
		r.Exercises != (api.ContentProgress{Total: 3, Ready: 1, Generating: 1}) || len(r.Missing) != 4 {
		t.Fatalf("readiness = %+v", r)
	}
	wantMissing := []struct {
		task  string
		state string
	}{{lessonNone, "none"}, {lessonFailed, "failed"}, {exerciseNone, "none"}, {exercisePending, "generating"}}
	for i, want := range wantMissing {
		if got := r.Missing[i]; got.TaskId.String() != want.task || got.State != want.state {
			t.Fatalf("missing[%d] = %+v, want %+v", i, got, want)
		}
	}
	check(bob, "GET", "/api/projects/"+project+"/share-readiness", nil, 404, "project_not_found")
	check(bob, "POST", "/api/projects/"+project+"/generate-all", nil, 404, "project_not_found")

	// Not ready: neither a group nor a team project.
	groupInput := api.ProjectToGroupInput{Name: "گروه", Access: api.Public, Category: api.GroupCategoryOther}
	check(alice, "POST", "/api/projects/"+project+"/to-group", groupInput, 409, "content_not_ready")
	var teamBody api.Team
	rec, _ := alice.json("POST", "/api/teams", api.TeamCreate{Name: "تیم", Access: ptr(api.Public)})
	decode(t, rec.Body.Bytes(), &teamBody)
	teamPath := "/api/teams/" + teamBody.Id.String()
	check(alice, "POST", teamPath+"/projects", map[string]string{"projectId": project}, 409, "content_not_ready")
	if lookup("SELECT count(*)::text FROM teams") != "1" {
		t.Fatal("failed conversion left a group behind")
	}

	// generate-all queues only what is missing, and only once.
	if jobs("lesson_generate") != "0" || jobs("exercise_generate") != "0" {
		t.Fatal("unexpected jobs before generate-all")
	}
	check(alice, "POST", "/api/projects/"+project+"/generate-all", nil, 202, "")
	if got := jobs("lesson_generate") + "/" + jobs("exercise_generate"); got != "2/1" {
		t.Fatalf("queued lesson/exercise jobs = %s", got)
	}
	check(alice, "POST", "/api/projects/"+project+"/generate-all", nil, 202, "")
	if got := jobs("lesson_generate") + "/" + jobs("exercise_generate"); got != "2/1" {
		t.Fatalf("generate-all is not idempotent: %s", got)
	}
	r = readiness(alice, project)
	if r.Lessons.Generating != 2 || r.Exercises.Generating != 2 || r.Ready {
		t.Fatalf("readiness after generate-all = %+v", r)
	}
	empty := id(`INSERT INTO projects (user_id, title, goal) VALUES ($1, 'بی‌برنامه', 'هدف')`, aliceID)
	check(alice, "POST", "/api/projects/"+empty+"/generate-all", nil, 409, "plan_not_ready")

	// The creator's generation finishes (as the workers would).
	finishLesson := func(taskID, content string) {
		t.Helper()
		taskUUID, userUUID := uuid.MustParse(taskID), uuid.MustParse(aliceID)
		row, err := q.BeginLesson(ctx, sqlc.BeginLessonParams{ID: taskUUID, UserID: userUUID})
		if err != nil {
			t.Fatal(err)
		}
		if err := q.FinishLesson(ctx, sqlc.FinishLessonParams{
			ID: taskUUID, UserID: userUUID, LessonUpdatedAt: row.LessonUpdatedAt, LessonStatus: "ready",
			LessonContent: pgText(content),
		}); err != nil {
			t.Fatal(err)
		}
	}
	finishLesson(lessonNone, "درس اول")
	finishLesson(lessonFailed, "درس دوم")
	exec(`UPDATE code_exercises SET status = 'ready', title = 'تمرین', prompt = 'صورت', language = 'python',
		starter_code = 'pass', tests = '[{"name":"t","code":"x"}]', hints = '["راهنما"]', solution = 'sol'
		WHERE task_id = ANY($1)`, []string{exerciseNone, exercisePending})
	r = readiness(alice, project)
	if !r.Ready || len(r.Missing) != 0 {
		t.Fatalf("readiness when generated = %+v", r)
	}

	// Sharing works now; a member gets copies of everything, nothing personal.
	check(alice, "POST", teamPath+"/projects", map[string]string{"projectId": project}, 201, "")
	check(bob, "POST", "/api/groups/"+teamBody.Id.String()+"/join", nil, 200, "")
	bobProject := lookup("SELECT project_id::text FROM team_project_copies WHERE user_id = $1", bobID)
	bobTask := func(sourceTask string) string {
		return lookup("SELECT id::text FROM plan_tasks WHERE team_task_id = $1 AND user_id = $2", sourceTask, bobID)
	}
	if got := lookup(`SELECT count(*)::text FROM plan_tasks t JOIN plans p ON p.id = t.plan_id
		WHERE p.project_id = $1 AND t.kind = 'lesson' AND t.lesson_status = 'ready' AND t.lesson_content IS NOT NULL`, bobProject); got != "3" {
		t.Fatalf("member ready lessons = %s", got)
	}
	if got := lookup("SELECT lesson_content FROM plan_tasks WHERE id = $1", bobTask(lessonReady)); got != "درس آماده" {
		t.Fatalf("member lesson content = %s", got)
	}
	if got := lookup(`SELECT string_agg(e.status || ':' || coalesce(e.solution, '-') || ':' || (e.solution_revealed_at IS NULL)::text, ',' ORDER BY e.status, e.solution)
		FROM code_exercises e WHERE e.user_id = $1`, bobID); got != "not_applicable:-:true,ready:sol:true,ready:sol:true" {
		t.Fatalf("member exercises = %s", got)
	}
	if lookup("SELECT count(*)::text FROM code_exercises e JOIN plan_tasks t ON t.id = e.task_id WHERE e.user_id = $1 AND e.project_id = $2 AND t.team_task_id IS NOT NULL", bobID, bobProject) != "3" {
		t.Fatal("member exercises are not re-pointed to the member's tasks and project")
	}
	if lookup("SELECT count(*)::text FROM river_job WHERE args->>'user_id' = $1", bobID) != "0" {
		t.Fatal("joining a group queued lesson generation")
	}

	// Members never generate on a linked task that has no content yet.
	check(bob, "POST", "/api/tasks/"+bobTask(lessonReady)+"/lesson", nil, 202, "") // already ready: returned as is
	var added api.Plan
	rec, _ = alice.json("POST", "/api/projects/"+project+"/plan/steps", map[string]any{
		"title": "قدم تازه", "summary": "خ", "tasks": []map[string]any{
			{"kind": "read", "title": "درس تازه", "minutes": 5}, {"kind": "exercise", "title": "تمرین تازه", "minutes": 5}},
	})
	if rec.Code != 201 {
		t.Fatalf("add step: %d %s", rec.Code, rec.Body)
	}
	decode(t, rec.Body.Bytes(), &added)
	newLesson := lookup("SELECT id::text FROM plan_tasks WHERE step_id = (SELECT id FROM plan_steps WHERE plan_id = $1 AND title = 'قدم تازه') AND kind = 'lesson'", plan)
	newExercise := lookup("SELECT id::text FROM plan_tasks WHERE step_id = (SELECT id FROM plan_steps WHERE plan_id = $1 AND title = 'قدم تازه') AND kind = 'exercise'", plan)
	check(bob, "POST", "/api/tasks/"+bobTask(newLesson)+"/lesson", nil, 409, "group_content_pending")
	check(bob, "POST", "/api/tasks/"+bobTask(newExercise)+"/exercise", nil, 409, "group_content_pending")
	if lookup("SELECT lesson_status FROM plan_tasks WHERE id = $1", bobTask(newLesson)) != "none" ||
		lookup("SELECT count(*)::text FROM code_exercises WHERE task_id = $1", bobTask(newExercise)) != "0" {
		t.Fatal("a refused member request changed the copy")
	}
	if lookup("SELECT count(*)::text FROM river_job WHERE args->>'user_id' = $1", bobID) != "0" {
		t.Fatal("member requests queued generation")
	}

	// The creator generates the new content and the regenerated lesson: members follow.
	finishLesson(newLesson, "درس تازه")
	finishLesson(lessonNone, "درس اول، نسخهٔ دوم")
	exec(`INSERT INTO code_exercises (user_id, project_id, task_id, status, title, prompt, language, starter_code, tests, hints, solution)
		VALUES ($1, $2, $3, 'ready', 'تازه', 'صورت', 'python', 'pass', '[]', '[]', 'new solution')`, aliceID, project, newExercise)
	if got := lookup("SELECT lesson_status || ':' || lesson_content FROM plan_tasks WHERE id = $1", bobTask(newLesson)); got != "ready:درس تازه" {
		t.Fatalf("propagated new lesson = %s", got)
	}
	if got := lookup("SELECT lesson_content FROM plan_tasks WHERE id = $1", bobTask(lessonNone)); got != "درس اول، نسخهٔ دوم" {
		t.Fatalf("propagated regenerated lesson = %s", got)
	}
	if got := lookup("SELECT status || ':' || solution FROM code_exercises WHERE task_id = $1 AND user_id = $2", bobTask(newExercise), bobID); got != "ready:new solution" {
		t.Fatalf("propagated exercise = %s", got)
	}
	exec(`UPDATE code_exercises SET solution = 'better', attempt_at = clock_timestamp(), status = 'ready' WHERE task_id = $1`, newExercise)
	if got := lookup("SELECT solution FROM code_exercises WHERE task_id = $1 AND user_id = $2", bobTask(newExercise), bobID); got != "better" {
		t.Fatalf("exercise update did not propagate: %s", got)
	}
	// A manager's own project is never rewritten by a member's content, and members cannot affect each other.
	if lookup("SELECT lesson_content FROM plan_tasks WHERE id = $1", lessonNone) != "درس اول، نسخهٔ دوم" {
		t.Fatal("manager lesson changed")
	}

	// Cloning copies the content but the clone is an independent personal project.
	var cloned struct {
		ProjectID string `json:"projectId"`
	}
	rec, _ = carol.json("POST", "/api/groups/"+teamBody.Id.String()+"/projects/"+lookup("SELECT id::text FROM team_projects")+"/clone", nil)
	if rec.Code != 201 {
		t.Fatalf("clone: %d %s", rec.Code, rec.Body)
	}
	decode(t, rec.Body.Bytes(), &cloned)
	if got := lookup(`SELECT count(*)::text FROM plan_tasks t JOIN plans p ON p.id = t.plan_id
		WHERE p.project_id = $1 AND t.kind = 'lesson' AND t.lesson_status = 'ready' AND t.lesson_content IS NOT NULL AND t.team_task_id IS NULL`, cloned.ProjectID); got != "4" {
		t.Fatalf("cloned ready lessons = %s", got)
	}
	if got := lookup(`SELECT count(*)::text FROM code_exercises WHERE project_id = $1 AND task_id IS NOT NULL
		AND status IN ('ready', 'not_applicable') AND solution_revealed_at IS NULL`, cloned.ProjectID); got != "4" {
		t.Fatalf("cloned exercises = %s", got)
	}
	r = readiness(carol, cloned.ProjectID)
	if !r.Ready {
		t.Fatalf("clone readiness = %+v", r)
	}
	finishLesson(lessonReady, "پس از کلون")
	if lookup("SELECT count(*)::text FROM plan_tasks t JOIN plans p ON p.id = t.plan_id WHERE p.project_id = $1 AND t.lesson_content = 'پس از کلون'", cloned.ProjectID) != "0" {
		t.Fatal("clone follows the group's source")
	}
	// A clone's lessons are personal: regenerating one is allowed (a ready lesson is returned as is, no 409).
	check(carol, "POST", "/api/tasks/"+lookup("SELECT t.id::text FROM plan_tasks t JOIN plans p ON p.id = t.plan_id WHERE p.project_id = $1 AND t.title = 'lessonnone' LIMIT 1", cloned.ProjectID)+"/lesson", nil, 202, "")
	// Once everything is generated the same project converts to a group.
	check(alice, "POST", "/api/projects/"+project+"/to-group", groupInput, 201, "")
}

func decode(t *testing.T, body []byte, out any) {
	t.Helper()
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }
