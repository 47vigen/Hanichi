package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestTeamsAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("t", 32))),
		SessionTTL:  time.Hour, UploadDir: t.TempDir(), PublicBaseURL: "https://hanichi.example/",
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	owner, manager := newClient(t, srv.Handler), newClient(t, srv.Handler)
	member, late, anon := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	owner.register("owner@example.com")
	manager.register("manager@example.com")
	member.register("member@example.com")
	late.register("late@example.com")

	check := func(c *client, method, path string, body any, status int, code string, out any) {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status || (code != "" && got["code"] != code) {
			t.Fatalf("%s %s: got %d %s, want %d %s", method, path, rec.Code, rec.Body, status, code)
		}
		if out != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}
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
	ownerID := lookup("SELECT id::text FROM users WHERE email = 'owner@example.com'")
	managerID := lookup("SELECT id::text FROM users WHERE email = 'manager@example.com'")
	memberID := lookup("SELECT id::text FROM users WHERE email = 'member@example.com'")
	lateID := lookup("SELECT id::text FROM users WHERE email = 'late@example.com'")

	var team api.Team
	check(anon, "POST", "/api/teams", api.TeamCreate{Name: "تیم"}, 401, "unauthorized", nil)
	check(owner, "POST", "/api/teams", api.TeamCreate{Name: " تیم یادگیری "}, 201, "", &team)
	if team.Name != "تیم یادگیری" || team.MyRole != api.Owner || team.Visibility != api.TeamVisibilityManagers ||
		len(team.Members) != 1 || team.Members[0].Email == nil || team.Invites == nil || len(*team.Invites) != 0 {
		t.Fatalf("team on create = %+v", team)
	}
	teamPath := "/api/teams/" + team.Id.String()
	ownerPath := teamPath + "/members/" + ownerID
	memberPath := teamPath + "/members/" + memberID
	invitesPath := teamPath + "/invites"
	check(owner, "PATCH", ownerPath, api.TeamMemberUpdate{Role: api.Member}, 409, "last_owner", nil)
	check(owner, "DELETE", ownerPath, nil, 409, "last_owner", nil)
	check(member, "GET", teamPath, nil, 404, "team_not_found", nil)

	invite := func(by *client, role api.TeamRole) (api.TeamInvite, string) {
		t.Helper()
		label := "دعوت"
		var created api.TeamInvite
		check(by, "POST", invitesPath, api.TeamInviteCreate{Role: role, Label: &label}, 201, "", &created)
		const prefix = "https://hanichi.example/invites/"
		if created.Url == nil || !strings.HasPrefix(*created.Url, prefix) ||
			created.Label == nil || *created.Label != label || created.UsedAt != nil ||
			created.ExpiresAt.Sub(created.CreatedAt) < 7*24*time.Hour-time.Minute {
			t.Fatalf("invite = %+v", created)
		}
		token := strings.TrimPrefix(*created.Url, prefix)
		raw, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || len(raw) != 32 {
			t.Fatalf("token length = %d, err = %v", len(raw), err)
		}
		return created, "/api/invites/" + token
	}
	_, managerInvite := invite(owner, api.Manager)
	var preview api.InvitePreview
	check(anon, "GET", managerInvite, nil, 401, "unauthorized", nil)
	check(manager, "GET", managerInvite, nil, 200, "", &preview)
	if preview.TeamName != team.Name || preview.InviterName != "T" || preview.Role != api.Manager ||
		preview.AlreadyMember == nil || *preview.AlreadyMember {
		t.Fatalf("preview = %+v", preview)
	}
	var joining api.Team
	check(manager, "POST", managerInvite+"/accept", nil, 200, "", &joining)
	if joining.MyRole != api.Manager || joining.Invites == nil || len(*joining.Invites) != 1 ||
		(*joining.Invites)[0].Url != nil || (*joining.Invites)[0].UsedAt == nil {
		t.Fatalf("manager invite view = %+v", joining)
	}
	check(member, "POST", managerInvite+"/accept", nil, 409, "invite_used", nil)
	check(member, "GET", managerInvite, nil, 404, "invite_not_found", nil)

	_, memberInvite := invite(manager, api.Member)
	joining = api.Team{}
	check(member, "POST", memberInvite+"/accept", nil, 200, "", &joining)
	if joining.MyRole != api.Member || joining.Invites != nil {
		t.Fatalf("member invite view = %+v", joining)
	}
	for _, m := range joining.Members {
		if m.Email != nil {
			t.Fatalf("member can see email for %s", m.UserId)
		}
	}
	_, duplicate := invite(owner, api.Member)
	check(member, "GET", duplicate, nil, 200, "", &preview)
	if preview.AlreadyMember == nil || !*preview.AlreadyMember {
		t.Fatalf("member preview = %+v", preview)
	}
	check(member, "POST", duplicate+"/accept", nil, 409, "already_member", nil)
	expired, expiredPath := invite(owner, api.Member)
	exec("UPDATE team_invites SET expires_at = now() - interval '1 second' WHERE id = $1", expired.Id)
	check(late, "POST", expiredPath+"/accept", nil, 409, "invite_expired", nil)
	revoked, revokedPath := invite(owner, api.Member)
	check(manager, "DELETE", invitesPath+"/"+revoked.Id.String(), nil, 204, "", nil)
	check(late, "POST", revokedPath+"/accept", nil, 404, "invite_not_found", nil)

	check(member, "POST", invitesPath, api.TeamInviteCreate{Role: api.Member}, 403, "forbidden", nil)
	check(manager, "POST", invitesPath, api.TeamInviteCreate{Role: api.Owner}, 403, "forbidden", nil)
	check(manager, "PATCH", memberPath, api.TeamMemberUpdate{Role: api.Owner}, 403, "forbidden", nil)
	check(manager, "DELETE", ownerPath, nil, 403, "forbidden", nil)
	check(manager, "DELETE", teamPath, nil, 403, "forbidden", nil)
	check(member, "PATCH", teamPath, map[string]string{"visibility": "team"}, 403, "forbidden", nil)

	projectID := lookup(`INSERT INTO projects (user_id, title, goal, status, urgency, importance)
		VALUES ($1, 'پروژه', 'هدف', 'planned', 'high', 'low') RETURNING id::text`, managerID)
	ownerProjectID := lookup(`INSERT INTO projects (user_id, title, goal) VALUES ($1, 'مالک', 'هدف') RETURNING id::text`, ownerID)
	projectPath := teamPath + "/projects"
	check(member, "POST", projectPath, map[string]string{"projectId": projectID}, 403, "forbidden", nil)
	check(manager, "POST", projectPath, map[string]string{"projectId": ownerProjectID}, 404, "project_not_found", nil)
	check(owner, "POST", projectPath, map[string]string{"projectId": ownerProjectID}, 409, "plan_not_ready", nil)
	check(owner, "POST", "/api/projects/"+ownerProjectID+"/plan/steps",
		map[string]any{"title": "قدم", "tasks": []map[string]any{{"kind": "recap", "title": "مرور", "minutes": 7}}},
		409, "plan_not_ready", nil)

	source := lookup(`INSERT INTO sources (project_id, user_id, kind, title, status, file_path)
		VALUES ($1, $2, 'pdf', 'منبع', 'ready', 'private.pdf') RETURNING id::text`, projectID, managerID)
	doc := lookup(`INSERT INTO documents (source_id, project_id, user_id, title, position, content, char_count)
		VALUES ($1, $2, $3, 'مستند', 1, 'content', 7) RETURNING id::text`, source, projectID, managerID)
	exec("INSERT INTO chunks (document_id, project_id, user_id, ord, content) VALUES ($1, $2, $3, 1, 'content')",
		doc, projectID, managerID)
	assessment := lookup(`INSERT INTO assessments (project_id, user_id, status, result)
		VALUES ($1, $2, 'completed', '{"summary":"private"}') RETURNING id::text`, projectID, managerID)
	concept := lookup(`INSERT INTO assessment_concepts (assessment_id, user_id, position, title, summary, mastery)
		VALUES ($1, $2, 1, 'مفهوم', 'خلاصه', 'weak') RETURNING id::text`, assessment, managerID)
	sourcePlan := lookup(`INSERT INTO plans (project_id, user_id, status, overview)
		VALUES ($1, $2, 'ready', 'طرح') RETURNING id::text`, projectID, managerID)
	first := lookup(`INSERT INTO plan_steps (plan_id, user_id, position, title, summary, concept_ids)
		VALUES ($1, $2, 1, 'اول', 'خلاصه', ARRAY[$3]::uuid[]) RETURNING id::text`, sourcePlan, managerID, concept)
	second := lookup(`INSERT INTO plan_steps (plan_id, user_id, position, title, summary)
		VALUES ($1, $2, 2, 'دوم', 'خلاصه') RETURNING id::text`, sourcePlan, managerID)
	exec(`INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes, document_id, note)
		VALUES ($1, $2, $3, 1, 'read', 'خواندن', 8, $4, 'private task note')`, sourcePlan, first, managerID, doc)
	exec(`INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes, lesson_status, lesson_content)
		VALUES ($1, $2, $3, 1, 'lesson', 'درس', 10, 'ready', 'shared lesson content'),
		       ($1, $2, $3, 2, 'recap', 'مرور', 5, 'none', NULL)`, sourcePlan, second, managerID)

	var shared api.TeamProject
	check(manager, "POST", projectPath, map[string]string{"projectId": projectID}, 201, "", &shared)
	if shared.TotalSteps != 2 || shared.MyProjectId == nil || shared.MyProjectId.String() != projectID {
		t.Fatalf("shared = %+v", shared)
	}
	check(manager, "POST", projectPath, map[string]string{"projectId": projectID}, 409, "already_shared", nil)
	sharedPath := projectPath + "/" + shared.Id.String()
	check(member, "DELETE", sharedPath, nil, 403, "forbidden", nil)
	check(member, "GET", teamPath, nil, 200, "", &joining)
	memberCopy := joining.Projects[0].MyProjectId.String()
	ownerCopy := lookup("SELECT project_id::text FROM team_project_copies WHERE team_project_id = $1 AND user_id = $2",
		shared.Id, ownerID)
	if memberCopy == projectID || memberCopy == ownerCopy {
		t.Fatalf("member project id = %s", memberCopy)
	}

	getPlan := func(c *client, pid string) api.Plan {
		t.Helper()
		var p api.Plan
		check(c, "GET", "/api/projects/"+pid+"/plan", nil, 200, "", &p)
		return p
	}
	copied := getPlan(member, memberCopy)
	copiedFirst, copiedSecond := copied.Steps[0], copied.Steps[1]
	if copied.Status != api.PlanStatusReady || copied.TotalSteps != 2 || copied.TotalMinutes != 23 ||
		copiedFirst.Tasks[0].DocumentId == nil || copiedFirst.Tasks[0].DocumentId.String() == doc ||
		len(copiedFirst.ConceptIds) != 1 || copiedFirst.ConceptIds[0].String() == concept {
		t.Fatalf("copied plan = %+v", copied)
	}
	if got := lookup(`SELECT p.goal || '/' || p.urgency || '/' || p.importance || '/' || d.content
		FROM projects p JOIN documents d ON d.project_id = p.id WHERE p.id = $1`, memberCopy); got != "هدف/high/low/content" {
		t.Fatalf("copy goal, priority and document = %s", got)
	}
	if got := lookup(`SELECT count(*)::text FROM plan_tasks t JOIN plans p ON p.id = t.plan_id WHERE p.project_id = $1
		AND t.team_task_id IS NOT NULL AND t.note IS NULL`, memberCopy); got != "3" {
		t.Fatalf("copied task links or private data = %s", got)
	}
	if got := lookup(`SELECT lesson_status || '/' || lesson_content FROM plan_tasks t JOIN plans p ON p.id = t.plan_id
		WHERE p.project_id = $1 AND t.kind = 'lesson'`, memberCopy); got != "ready/shared lesson content" {
		t.Fatalf("copied lesson = %s", got)
	}
	if got := lookup(`SELECT count(*)::text FROM sources WHERE project_id = $1 AND file_path IS NULL`, memberCopy); got != "1" {
		t.Fatalf("source retained original file path")
	}
	if got := lookup(`SELECT count(*)::text FROM chunks WHERE project_id = $1 AND content = 'content'`, memberCopy); got != "1" {
		t.Fatalf("copied chunks = %s", got)
	}

	check(member, "PUT", "/api/tasks/"+copiedFirst.Tasks[0].Id.String()+"/done", map[string]bool{"done": true}, 200, "", nil)
	if got := lookup(`SELECT lesson_status FROM plan_tasks WHERE id = $1`, copiedSecond.Tasks[0].Id); got != "ready" {
		t.Fatalf("member lesson prefetch status = %s", got)
	}
	check(member, "PUT", "/api/tasks/"+copiedSecond.Tasks[0].Id.String()+"/done", map[string]bool{"done": true}, 200, "", nil)
	check(member, "DELETE", "/api/steps/"+copiedFirst.Id.String(), nil, 409, "step_done", nil)
	check(late, "PATCH", "/api/steps/"+first, map[string]string{"title": "دخالت"}, 404, "step_not_found", nil)
	var edited api.Plan
	check(manager, "PATCH", "/api/steps/"+first, map[string]string{"title": "ویرایش اول"}, 200, "", &edited)
	if edited.Steps[0].Id.String() != first {
		t.Fatal("title-only patch moved the step")
	}
	replacement := []map[string]any{{"kind": "recap", "title": "کار تازه", "minutes": 7}}
	check(manager, "PATCH", "/api/steps/"+second,
		map[string]any{"title": "ویرایش دوم", "afterStepId": nil, "tasks": replacement}, 200, "", &edited)
	if edited.TotalSteps != 2 || edited.TotalMinutes != 15 || edited.Steps[0].Id.String() != second {
		t.Fatalf("edited plan = %+v", edited)
	}
	copied = getPlan(member, memberCopy)
	if copied.Steps[0].Id != copiedFirst.Id || copied.Steps[0].Title != "اول" || copied.Steps[0].Status != api.Done ||
		copied.Steps[1].Id != copiedSecond.Id || copied.Steps[1].Title != "ویرایش دوم" ||
		len(copied.Steps[1].Tasks) != 2 || copied.Steps[1].Tasks[0].Id != copiedSecond.Tasks[0].Id ||
		copied.Steps[1].Tasks[0].DoneAt == nil || copied.Steps[1].Tasks[1].Title != "کار تازه" ||
		copied.Steps[1].Tasks[1].Id == copiedSecond.Tasks[1].Id {
		t.Fatalf("propagated plan = %+v", copied)
	}
	// Two manager edits in a row leave the member one unread plan_updated notification, none for the editor.
	if got := lookup("SELECT count(*)::text FROM notifications WHERE user_id = $1 AND kind = 'plan_updated'", memberID); got != "1" {
		t.Fatalf("member plan_updated notifications = %s", got)
	}
	if got := lookup("SELECT count(*)::text FROM notifications WHERE user_id = $1 AND kind = 'plan_updated'", managerID); got != "0" {
		t.Fatalf("editor plan_updated notifications = %s", got)
	}
	check(manager, "POST", "/api/projects/"+projectID+"/plan/steps",
		map[string]any{"title": "قدم تازه", "afterStepId": second, "summary": "خلاصه", "tasks": replacement}, 201, "", &edited)
	added := edited.Steps[1]
	if added.Title != "قدم تازه" || added.Position != 2 || edited.Steps[2].Id.String() != first {
		t.Fatalf("added step plan = %+v", edited)
	}
	if copied = getPlan(member, memberCopy); copied.TotalSteps != 3 || copied.Steps[2].Title != "قدم تازه" {
		t.Fatalf("added copy step = %+v", copied)
	}

	_, lateInvite := invite(manager, api.Member)
	check(late, "POST", lateInvite+"/accept", nil, 200, "", &joining)
	lateCopy := joining.Projects[0].MyProjectId.String()
	latePlan := getPlan(late, lateCopy)
	if latePlan.TotalSteps != 3 || latePlan.CompletedSteps != 0 || latePlan.Steps[0].Title != "ویرایش دوم" ||
		latePlan.Steps[2].Title != "ویرایش اول" {
		t.Fatalf("late joiner's plan = %+v", latePlan)
	}
	ownerPlan := getPlan(owner, ownerCopy)
	ownerAdded := ownerPlan.Steps[1]
	if ownerAdded.Title != added.Title {
		t.Fatalf("added step in owner's plan = %+v", ownerAdded)
	}
	check(owner, "PUT", "/api/tasks/"+ownerAdded.Tasks[0].Id.String()+"/done", map[string]bool{"done": true}, 200, "", nil)
	check(manager, "DELETE", "/api/steps/"+added.Id.String(), nil, 200, "", &edited)
	if edited.TotalSteps != 2 || getPlan(late, lateCopy).TotalSteps != 2 || getPlan(member, memberCopy).TotalSteps != 2 {
		t.Fatal("manager deletion did not remove unfinished linked steps")
	}
	ownerPlan = getPlan(owner, ownerCopy)
	if ownerPlan.TotalSteps != 3 || ownerPlan.Steps[1].Id != ownerAdded.Id || ownerPlan.Steps[1].Status != api.Done {
		t.Fatalf("manager deletion changed completed copy step: %+v", ownerPlan)
	}

	exec(`INSERT INTO activity_days (user_id, project_id, local_date, active_seconds) VALUES
		($1, $2, (now() AT TIME ZONE 'Asia/Tehran')::date, 120),
		($1, $2, (now() AT TIME ZONE 'Asia/Tehran')::date - 8, 180),
		($1, NULL, (now() AT TIME ZONE 'Asia/Tehran')::date, 600)`, memberID, memberCopy)
	quiz := lookup(`INSERT INTO quizzes (user_id, project_id, local_date, status)
		VALUES ($1, $2, CURRENT_DATE, 'completed') RETURNING id::text`, memberID, memberCopy)
	exec(`INSERT INTO quiz_items (user_id, quiz_id, position, kind, prompt, answers, grading_status, answered_at, score)
		VALUES ($1, $2, 1, 'cloze', 'quiz', ARRAY['a'], 'graded', now(), 0.75)`, memberID, quiz)
	card := lookup(`INSERT INTO cards (user_id, project_id, kind, front, source)
		VALUES ($1, $2, 'basic', 'card', 'manual') RETURNING id::text`, memberID, memberCopy)
	exec(`INSERT INTO card_reviews (user_id, card_id, rating, prior_state, due, reviewed_at)
		VALUES ($1, $2, 'good', 'new', now(), now()), ($1, $2, 'again', 'review', now(), now())`, memberID, card)
	exercise := lookup(`INSERT INTO code_exercises (user_id, project_id) VALUES ($1, $2) RETURNING id::text`, memberID, memberCopy)
	exec(`INSERT INTO code_submissions (user_id, exercise_id, code, language, run, status, score)
		VALUES ($1, $2, 'private', 'python', '{}', 'ready', 0.25),
		       ($1, $2, 'private', 'python', '{}', 'ready', 0.75)`, memberID, exercise)
	progressPath := sharedPath + "/progress"
	var progress api.TeamProjectProgress
	check(member, "GET", progressPath, nil, 200, "", &progress)
	if len(progress.Members) != 1 || progress.Members[0].UserId.String() != memberID {
		t.Fatalf("private progress = %+v", progress)
	}
	stats := progress.Members[0]
	if stats.ActiveMinutesTotal != 5 || stats.ActiveMinutes7d != 2 || stats.QuizAnswered != 1 ||
		stats.QuizAvgScore == nil || *stats.QuizAvgScore != .75 || stats.CardsReviewed != 2 ||
		stats.CardRetention == nil || *stats.CardRetention != .5 || stats.ExercisesPassed != 1 ||
		stats.ExerciseAvgScore == nil || *stats.ExerciseAvgScore != .5 || stats.LastActiveAt == nil ||
		stats.CompletedSteps != 1 || stats.TotalSteps != 2 || stats.Steps[0].Status != api.Done {
		t.Fatalf("progress aggregates = %+v", stats)
	}
	check(manager, "GET", progressPath, nil, 200, "", &progress)
	if len(progress.Members) != 3 {
		t.Fatalf("manager can see %d member copies", len(progress.Members))
	}
	check(manager, "PATCH", teamPath, map[string]string{"visibility": "team"}, 200, "", nil)
	check(late, "GET", progressPath, nil, 200, "", &progress)
	if len(progress.Members) != 3 {
		t.Fatalf("team-visible progress = %+v", progress)
	}

	check(member, "DELETE", memberPath, nil, 204, "", nil)
	check(member, "GET", progressPath, nil, 404, "team_not_found", nil)
	check(manager, "DELETE", sharedPath, nil, 204, "", nil)
	check(manager, "GET", progressPath, nil, 404, "project_not_found", nil)
	for _, tc := range []struct {
		client    *client
		projectID string
		steps     int
	}{{member, memberCopy, 2}, {owner, ownerCopy, 3}, {late, lateCopy, 2}} {
		if copy := getPlan(tc.client, tc.projectID); copy.TotalSteps != tc.steps {
			t.Fatalf("detached plan = %+v", copy)
		}
		if got := lookup(`SELECT count(*)::text FROM plan_steps s JOIN plans p ON p.id = s.plan_id
			WHERE p.project_id = $1 AND s.team_step_id IS NOT NULL`, tc.projectID); got != "0" {
			t.Fatalf("copy %s still has links", tc.projectID)
		}
	}
	var summaries []api.TeamSummary
	check(manager, "GET", "/api/teams", nil, 200, "", &summaries)
	if len(summaries) != 1 || summaries[0].MemberCount != 3 || summaries[0].ProjectCount != 0 {
		t.Fatalf("team summary = %+v", summaries)
	}
	check(owner, "PATCH", teamPath+"/members/"+lateID, api.TeamMemberUpdate{Role: api.Owner}, 200, "", nil)
	check(owner, "DELETE", ownerPath, nil, 204, "", nil)
	check(late, "DELETE", teamPath, nil, 204, "", nil)
}
