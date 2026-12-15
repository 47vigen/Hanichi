package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/assessment"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/learner"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/practice"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/progress"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/projects"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func setup(t *testing.T, cfg ai.Config) (*Service, Services, uuid.UUID) {
	t.Helper()
	pool := dbtest.New(t)
	user := dbtest.User(t, sqlc.New(pool), "learner@example.com")
	model, err := ai.NewService(sqlc.New(pool), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	inserter, err := jobs.NewInserter(pool, quiet)
	if err != nil {
		t.Fatal(err)
	}
	return NewService(pool, model, inserter, "https://hanichi.example/"), Services{
		Projects: projects.NewService(pool, inserter, filestore.Store{Dir: t.TempDir()}, quiet),
		Plan:     plan.NewService(pool, inserter, model), Practice: practice.NewService(pool, inserter, model),
		Learner: learner.NewService(pool, inserter, model), Progress: progress.NewService(pool),
		Assessment: assessment.NewService(pool, inserter, model),
	}, user
}

func tokenFor(t *testing.T, s *Service, user uuid.UUID, scopes ...api.McpScope) api.McpTokenCreated {
	t.Helper()
	token, err := s.CreateToken(t.Context(), user, api.McpTokenCreate{Name: "Claude Code", Scopes: scopes})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func rpc(h http.Handler, secret, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestTokensAndStreamableHTTP(t *testing.T) {
	s, svc, user := setup(t, ai.Config{})
	ctx := t.Context()
	other := dbtest.User(t, s.q, "other@example.com")
	if _, err := s.CreateToken(ctx, user, api.McpTokenCreate{Name: "Invalid", Scopes: []api.McpScope{"read", "read"}}); !errors.Is(err, errTokenInput) {
		t.Fatal("duplicate scope accepted")
	}
	created := tokenFor(t, s, user, api.McpScopeRead)
	if !strings.HasPrefix(created.Secret, "hcp_") || created.McpUrl != "https://hanichi.example/mcp" {
		t.Fatal("incorrect token or endpoint")
	}
	var hash []byte
	if err := s.pool.QueryRow(ctx, "SELECT secret_hash FROM mcp_tokens WHERE id = $1", created.Token.Id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	expected := sha256.Sum256([]byte(created.Secret))
	if string(hash) != string(expected[:]) {
		t.Fatal("stored token is not the SHA-256 hash")
	}
	if found, err := s.RevokeToken(ctx, other, created.Token.Id); err != nil || found {
		t.Fatalf("foreign token revoke: %v %v", found, err)
	}
	if _, err := svc.Projects.Create(ctx, user, api.ProjectCreate{Goal: "Own project"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Projects.Create(ctx, other, api.ProjectCreate{Goal: "Foreign project"}); err != nil {
		t.Fatal(err)
	}
	h := StreamHandler(s, svc, quiet)
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","clientInfo":{"name":"test","version":"1"},"capabilities":{}}}`
	if resp := rpc(h, "", init); resp.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth: %d", resp.Code)
	}
	if resp := rpc(h, created.Secret, init); resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), protocolVersion) {
		t.Fatalf("initialize: %d %s", resp.Code, resp.Body)
	}
	if resp := rpc(h, created.Secret, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); resp.Code != http.StatusAccepted {
		t.Fatalf("notification: %d", resp.Code)
	}
	list := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":"list","method":"tools/list"}`)
	if body := list.Body.String(); list.Code != http.StatusOK || !strings.Contains(body, "list_projects") ||
		strings.Contains(body, "create_project") || strings.Contains(body, "submit_agent_job") {
		t.Fatalf("scoped tools: %s", body)
	}
	read := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_projects","arguments":{}}}`)
	if body := read.Body.String(); read.Code != http.StatusOK || !strings.Contains(body, "Own project") || strings.Contains(body, "Foreign project") {
		t.Fatalf("read results: %s", body)
	}
	resource := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"hanichi://learner/memory"}}`)
	if resource.Code != http.StatusOK || !strings.Contains(resource.Body.String(), `"contents"`) {
		t.Fatalf("readable memory resource: %s", resource.Body)
	}
	denied := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_project","arguments":{"goal":"Denied"}}}`)
	if !strings.Contains(denied.Body.String(), `"isError":true`) {
		t.Fatal("read-only token performed a write")
	}
	tokens, err := s.ListTokens(ctx, user)
	if err != nil || len(tokens) != 1 || tokens[0].LastUsedAt == nil {
		t.Fatalf("last-used not recorded: %v", err)
	}
	for i := 1; i < 10; i++ {
		tokenFor(t, s, user, api.McpScopeRead)
	}
	if _, err := s.CreateToken(ctx, user, api.McpTokenCreate{Name: "Eleventh", Scopes: []api.McpScope{"read"}}); !errors.Is(err, errTokenLimit) {
		t.Fatal("active token limit was not enforced")
	}
	exec(t, s, "UPDATE mcp_tokens SET rate_count = 120, rate_minute = date_trunc('minute', now()) WHERE id = $1", created.Token.Id)
	if resp := rpc(h, created.Secret, init); resp.Code != http.StatusTooManyRequests {
		t.Fatalf("token rate limit: %d", resp.Code)
	}
	if revoked, err := s.RevokeToken(ctx, user, created.Token.Id); err != nil || !revoked {
		t.Fatalf("revoke: %v %v", revoked, err)
	}
	if resp := rpc(h, created.Secret, init); resp.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token accepted: %d", resp.Code)
	}
}

func exec(t *testing.T, s *Service, query string, args ...any) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func insertID(t *testing.T, s *Service, query string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := s.pool.QueryRow(t.Context(), query+" RETURNING id", args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func readyPlan(t *testing.T, s *Service, user uuid.UUID) (uuid.UUID, uuid.UUID) {
	t.Helper()
	project := insertID(t, s, "INSERT INTO projects (user_id,title,goal,status) VALUES ($1,'دوره','یادگیری','active')", user)
	planID := insertID(t, s, "INSERT INTO plans (user_id,project_id,status) VALUES ($1,$2,'ready')", user, project)
	return project, planID
}

func addLesson(t *testing.T, s *Service, user, planID uuid.UUID, position, minutes int, state string, content *string) uuid.UUID {
	t.Helper()
	step := insertID(t, s, "INSERT INTO plan_steps (user_id,plan_id,position,title,summary) VALUES ($1,$2,$3,'گام','خلاصه')", user, planID, position)
	return insertID(t, s, `INSERT INTO plan_tasks (user_id,plan_id,step_id,position,kind,title,minutes,lesson_status,lesson_content)
VALUES ($1,$2,$3,1,'lesson','درس نمونه',$4,$5,$6)`, user, planID, step, minutes, state, content)
}

func waitForRiver(t *testing.T, events <-chan *river.Event, kind river.EventKind, jobKind string) *river.Event {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %s %s", kind, jobKind)
		case event := <-events:
			if event.Kind == kind && event.Job.Kind == jobKind {
				return event
			}
		}
	}
}

func TestAgentLessonParksAndResumes(t *testing.T) {
	var providerCalls atomic.Int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		providerCalls.Add(1)
		http.Error(w, "unexpected provider request", http.StatusInternalServerError)
	}))
	t.Cleanup(fake.Close)
	s, svc, user := setup(t, ai.Config{Defaults: map[ai.Tier]ai.Default{
		ai.Medium: {Kind: ai.OpenAICompatible, Model: "fake", APIKey: "fake", BaseURL: fake.URL},
	}})
	ctx := t.Context()
	if err := s.q.SetMCPMode(ctx, sqlc.SetMCPModeParams{UserID: user, Mode: "agent"}); err != nil {
		t.Fatal(err)
	}
	project, planID := readyPlan(t, s, user)
	taskID := addLesson(t, s, user, planID, 1, 30, "none", nil)
	// The lesson falls after the budget, but its step starts inside the window.
	exec(t, s, `INSERT INTO plan_tasks (user_id,plan_id,step_id,position,kind,title,minutes)
SELECT user_id, plan_id, step_id, 0, 'recap', 'مرور', 30 FROM plan_tasks WHERE id = $1`, taskID)
	client, err := jobs.NewWorkerClient(s.pool, jobs.WorkerConfig{AI: s.ai, IngestWorkers: 1}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	events, stopEvents := client.Subscribe(river.EventKindJobSnoozed, river.EventKindJobCompleted)
	defer stopEvents()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Stop(ctx); err != nil {
			t.Error(err)
		}
	})

	created := tokenFor(t, s, user, api.McpScopeRead, api.McpScopeGenerate)
	h := StreamHandler(s, svc, quiet)
	prepare := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"prepare_ahead","arguments":{"days":1,"projectId":"`+project.String()+`"}}}`)
	if prepare.Code != 200 || !strings.Contains(prepare.Body.String(), `"selectedLessons":1`) {
		t.Fatalf("prepare: %d %s", prepare.Code, prepare.Body)
	}
	parked := waitForRiver(t, events, river.EventKindJobSnoozed, "lesson_generate")
	task, err := s.q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: user})
	if err != nil || task.PlanTask.LessonStatus != "generating" || parked.Job.Attempt != 0 {
		t.Fatalf("lesson did not park with its attempt intact: %s %d %v", task.PlanTask.LessonStatus, parked.Job.Attempt, err)
	}
	open, err := s.ListJobs(ctx, user)
	if err != nil || len(open) != 1 || open[0].Kind != api.AgentJobKindLesson || open[0].ProjectId == nil || *open[0].ProjectId != project {
		t.Fatalf("open jobs: %+v %v", open, err)
	}
	jobID := open[0].Id
	claim := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_agent_job","arguments":{"jobId":"`+jobID.String()+`"}}}`)
	if claim.Code != 200 || !strings.Contains(claim.Body.String(), "coach_persona") || strings.Contains(claim.Body.String(), `"isError":true`) {
		t.Fatal("claim did not return the augmented instructions")
	}
	bad := rpc(h, created.Secret, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"submit_agent_job","arguments":{"jobId":"`+jobID.String()+`","output":{"wrong":"shape"}}}}`)
	if bad.Code != 200 || !strings.Contains(bad.Body.String(), `"isError":true`) {
		t.Fatal("invalid completion was accepted")
	}
	other := dbtest.User(t, s.q, "foreign@example.com")
	if _, err := s.SubmitJob(ctx, other, jobID, json.RawMessage(`"wrong user"`)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("foreign submission: %v", err)
	}
	pageURL, err := s.SubmitJob(ctx, user, jobID, json.RawMessage(`"## درس آماده"`))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pageURL, "/tasks/") {
		t.Fatalf("expected task pageUrl, got %q", pageURL)
	}
	completed := waitForRiver(t, events, river.EventKindJobCompleted, "lesson_generate")
	if completed.Job.ID != parked.Job.ID {
		t.Fatal("submission did not resume the original River job")
	}
	if providerCalls.Load() != 0 {
		t.Fatal("agent mode called the server provider")
	}
	task, err = s.q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: user})
	if err != nil || task.PlanTask.LessonStatus != "ready" || task.PlanTask.LessonContent.String != "## درس آماده" {
		t.Fatalf("resumed task: %s %v", task.PlanTask.LessonStatus, err)
	}
	var consumed bool
	if err := s.pool.QueryRow(ctx, "SELECT consumed_at IS NOT NULL FROM agent_completions WHERE job_id = $1", jobID).Scan(&consumed); err != nil || !consumed {
		t.Fatalf("completion not marked consumed: %v %v", consumed, err)
	}
}

func TestRunwayAndStructuredAgentOutput(t *testing.T) {
	s, _, user := setup(t, ai.Config{})
	ctx := t.Context()
	s.now = func() time.Time { return time.Date(2026, 12, 14, 23, 0, 0, 0, time.UTC) }
	project, p := readyPlan(t, s, user)
	lesson := "آماده"
	addLesson(t, s, user, p, 1, 60, "ready", &lesson)
	addLesson(t, s, user, p, 2, 30, "generating", nil)
	addLesson(t, s, user, p, 3, 90, "ready", &lesson)
	_, other := readyPlan(t, s, user)
	addLesson(t, s, user, other, 1, 30, "ready", &lesson)
	state, err := s.Status(ctx, user, "Asia/Tehran")
	if err != nil || state.ReadyDays != 1 || state.State != api.RunwayStateSetupNeeded ||
		state.ReadyUntil.Format(time.DateOnly) != "2026-12-16" || len(state.Projects) != 2 {
		t.Fatalf("status: %+v %v", state, err)
	}
	for _, p := range state.Projects {
		if p.ProjectId == project && p.ReadyDays != 2 {
			t.Fatalf("readiness crossed an unfinished step: %+v", p)
		}
	}
	created := tokenFor(t, s, user, api.McpScopeGenerate)
	if _, err := s.authenticate(ctx, created.Secret); err != nil {
		t.Fatal(err)
	}
	exec(t, s, "UPDATE mcp_tokens SET last_used_at = $2 WHERE id = $1", created.Token.Id, s.now().Add(-time.Hour))
	state, err = s.Status(ctx, user, "Asia/Tehran")
	if err != nil || !state.Connected || state.State != api.RunwayStateRefreshNeeded {
		t.Fatalf("connected runway: %+v %v", state, err)
	}

	request := ai.Request{ProjectID: project, User: "structured", MaxTokens: 128,
		JSON: &ai.JSONSchema{Schema: map[string]any{"type": "object", "required": []string{"ready"},
			"properties": map[string]any{"ready": map[string]any{"type": "boolean"}}, "additionalProperties": false}}}
	_, err = s.ai.Complete(ctx, user, ai.Medium, request)
	var awaiting *ai.ErrAwaitingAgent
	if !errors.As(err, &awaiting) {
		t.Fatalf("auto without a server model: %v", err)
	}
	for _, invalid := range []string{`[]`, `{}`, `{"ready":"yes"}`, `{"ready":true,"extra":1}`, `{"ready":true} trailing`} {
		if _, err := s.SubmitJob(ctx, user, awaiting.JobID, json.RawMessage(invalid)); !errors.Is(err, errAgentOutput) {
			t.Fatalf("invalid submission: %v", err)
		}
	}
	if _, err := s.SubmitJob(ctx, user, awaiting.JobID, json.RawMessage(`{"ready":true}`)); err != nil {
		t.Fatal(err)
	}
	reply, err := s.ai.Complete(ctx, user, ai.Medium, request)
	if err != nil || reply.Text != `{"ready":true}` {
		t.Fatalf("structured reply: %v", err)
	}
}

func TestLearnerCardAndAskMyMemoryTools(t *testing.T) {
	s, svc, user := setup(t, ai.Config{})
	ctx := t.Context()
	if _, err := svc.Learner.UpdateCard(ctx, user, api.LearnerCardInput{Goal: ptrTo("یادگیری Go"), Focus: ptrTo("goroutineها")}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Learner.AddMemoryItem(ctx, user, api.MemoryItemCreate{Kind: "weakness", Text: "channelها گیج‌کننده‌اند"}); err != nil {
		t.Fatal(err)
	}
	h := StreamHandler(s, svc, quiet)
	reader := tokenFor(t, s, user, api.McpScopeRead)
	card := rpc(h, reader.Secret, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_learner_card","arguments":{}}}`)
	if body := card.Body.String(); card.Code != http.StatusOK || !strings.Contains(body, "یادگیری Go") || !strings.Contains(body, "goroutine") ||
		!strings.Contains(body, "channel") || strings.Contains(body, `"isError":true`) {
		t.Fatalf("get_learner_card: %s", body)
	}
	// ask_my_memory needs the generate scope.
	ask := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"ask_my_memory","arguments":{"question":"روی چه چیزی ضعیفم؟"}}}`
	if denied := rpc(h, reader.Secret, ask); !strings.Contains(denied.Body.String(), `"isError":true`) {
		t.Fatalf("read token asked the model: %s", denied.Body)
	}
	generator := tokenFor(t, s, user, api.McpScopeRead, api.McpScopeGenerate)
	if _, err := s.pool.Exec(ctx, `INSERT INTO user_mcp_settings (user_id, mode) VALUES ($1, 'agent')`, user); err != nil {
		t.Fatal(err)
	}
	resp := rpc(h, generator.Secret, ask)
	if body := resp.Body.String(); resp.Code != http.StatusOK || !strings.Contains(body, "learnerData") || !strings.Contains(body, "channel") ||
		!strings.Contains(body, "agent") || strings.Contains(body, `"isError":true`) {
		t.Fatalf("agent-mode ask_my_memory: %s", body)
	}
	var questions int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM memory_questions WHERE user_id = $1`, user).Scan(&questions); err != nil || questions != 0 {
		t.Fatalf("agent mode stored a question: %d %v", questions, err)
	}
}

func ptrTo[T any](v T) *T { return &v }
