package assessment_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/config"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/server"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c *client) do(method, path string, body any) (int, string, map[string]any) {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, rec.Body.String(), out
}

func (c *client) register(email string) {
	c.t.Helper()
	b, _ := json.Marshal(map[string]string{"email": email, "password": "password-123", "name": "T"})
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "hn_session" {
			c.cookie = ck
		}
	}
	if c.cookie == nil {
		c.t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
}

func newServer(t *testing.T, pool *pgxpool.Pool, aiCfg ai.Config) http.Handler {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	srv, err := server.New(config.Config{AIMasterKey: key, UploadDir: t.TempDir(), SessionTTL: time.Hour, AI: aiCfg}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return srv.Handler
}

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) jobKinds(assessmentID string) []string {
	e.t.Helper()
	rows, err := e.pool.Query(context.Background(), `SELECT kind FROM river_job WHERE args->>'assessment_id' = $1 ORDER BY id`, assessmentID)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var kinds []string
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		kinds = append(kinds, k)
	}
	return kinds
}

func code(t *testing.T, body map[string]any) string {
	t.Helper()
	s, _ := body["code"].(string)
	return s
}

func expect(t *testing.T, step string, got int, body string, want int, wantCode string) {
	t.Helper()
	if got != want || (wantCode != "" && !strings.Contains(body, `"code":"`+wantCode+`"`)) {
		t.Fatalf("%s: got %d %s; want %d %s", step, got, body, want, wantCode)
	}
}

func TestAssessmentFlow(t *testing.T) {
	pool := dbtest.New(t)
	e := &env{t: t, pool: pool, q: sqlc.New(pool)}
	h := newServer(t, pool, ai.Config{Defaults: map[ai.Tier]ai.Default{}, DailyLimits: map[ai.Tier]int{}})
	anon := &client{t: t, h: h}
	alice := &client{t: t, h: h}
	alice.register("alice@example.com")
	bob := &client{t: t, h: h}
	bob.register("bob@example.com")

	st, body, p := alice.do("POST", "/api/projects", map[string]string{"goal": "TanStack Query"})
	expect(t, "create project", st, body, 201, "")
	pid := p["id"].(string)
	base := "/api/projects/" + pid + "/assessment"

	// Signed out, and other people's projects.
	for _, r := range [][2]string{{"GET", base}, {"POST", base}, {"POST", base + "/retry"}} {
		if st, _, _ := anon.do(r[0], r[1], nil); st != 401 {
			t.Errorf("anon %s %s = %d", r[0], r[1], st)
		}
	}
	for _, r := range []struct {
		method, path string
		body         any
	}{
		{"GET", base, nil}, {"POST", base, nil}, {"POST", base + "/retry", nil},
		{"PUT", base + "/self-check", map[string]any{"ratings": []any{map[string]any{"conceptId": uuid.NewString(), "rating": "know"}}}},
		{"PUT", base + "/answers", map[string]any{"answers": []any{map[string]any{"questionId": uuid.NewString(), "dontKnow": true}}}},
	} {
		st, body, _ := bob.do(r.method, r.path, r.body)
		expect(t, "bob "+r.method+" "+r.path, st, body, 404, "project_not_found")
	}

	// No assessment yet.
	st, body, _ = alice.do("GET", base, nil)
	expect(t, "get before start", st, body, 404, "assessment_not_found")
	st, body, _ = alice.do("POST", base+"/retry", nil)
	expect(t, "retry before start", st, body, 404, "assessment_not_found")

	// A source that is still being read blocks the start.
	st, body, _ = alice.do("POST", "/api/projects/"+pid+"/sources", map[string]any{"kind": "text", "title": "نکته‌ها", "text": "TanStack Query keeps server state in a cache."})
	expect(t, "add source", st, body, 201, "")
	st, body, _ = alice.do("POST", base, nil)
	expect(t, "start with queued source", st, body, 409, "sources_processing")
	e.exec(`UPDATE sources SET status = 'ready' WHERE project_id = $1`, pid)

	// No strong-tier model at all.
	st, body, _ = alice.do("POST", base, nil)
	expect(t, "start without a model", st, body, 409, "ai_not_configured")
	st, body, _ = alice.do("PUT", "/api/settings/ai/strong", map[string]any{"provider": "openai_compatible", "model": "m", "baseUrl": "http://127.0.0.1:9/v1", "apiKey": "sk-test-key-123456"})
	expect(t, "set strong model", st, body, 200, "")

	// Start.
	st, body, a := alice.do("POST", base, nil)
	expect(t, "start", st, body, 202, "")
	aid := a["id"].(string)
	if a["status"] != "mapping" || len(a["concepts"].([]any)) != 0 || len(a["questions"].([]any)) != 0 || a["result"] != nil || a["error"] != nil || a["failedStage"] != nil {
		t.Errorf("started = %s", body)
	}
	if kinds := e.jobKinds(aid); len(kinds) != 1 || kinds[0] != "assess_map" {
		t.Errorf("jobs = %v", kinds)
	}
	var projectStatus string
	_ = pool.QueryRow(context.Background(), `SELECT status FROM projects WHERE id = $1`, pid).Scan(&projectStatus)
	if projectStatus != "assessing" {
		t.Errorf("project status = %q", projectStatus)
	}
	st, body, _ = alice.do("POST", base, nil)
	expect(t, "start while running", st, body, 409, "assessment_running")
	st, body, _ = alice.do("PUT", base+"/self-check", map[string]any{"ratings": []any{map[string]any{"conceptId": uuid.NewString(), "rating": "know"}}})
	expect(t, "self-check while mapping", st, body, 409, "wrong_stage")
	st, body, _ = alice.do("PUT", base+"/answers", map[string]any{"answers": []any{map[string]any{"questionId": uuid.NewString(), "dontKnow": true}}})
	expect(t, "answers while mapping", st, body, 409, "wrong_stage")
	st, body, _ = alice.do("POST", base+"/retry", nil)
	expect(t, "retry while mapping", st, body, 409, "wrong_stage")

	// The worker finishes mapping.
	cids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	aidU := uuid.MustParse(aid)
	var userID uuid.UUID
	_ = pool.QueryRow(context.Background(), `SELECT user_id FROM assessments WHERE id = $1`, aid).Scan(&userID)
	for i, c := range cids {
		prereq := []uuid.UUID{}
		if i > 0 {
			prereq = []uuid.UUID{cids[i-1]}
		}
		if err := e.q.InsertAssessmentConcept(context.Background(), sqlc.InsertAssessmentConceptParams{
			ID: c, AssessmentID: aidU, UserID: userID, Position: int32(i + 1), Title: []string{"QueryClient", "useQuery", "useMutation"}[i],
			Summary: "خلاصه", PrerequisiteIds: prereq, Analogy: pgtype.Text{String: "شبیه Turborepo", Valid: i == 1},
		}); err != nil {
			t.Fatal(err)
		}
	}
	e.exec(`UPDATE assessments SET status = 'self_check', updated_at = now() WHERE id = $1`, aid)

	st, body, a = alice.do("GET", base, nil)
	expect(t, "get self_check", st, body, 200, "")
	cs := a["concepts"].([]any)
	if a["status"] != "self_check" || len(cs) != 3 {
		t.Fatalf("assessment = %s", body)
	}
	c2 := cs[1].(map[string]any)
	if c2["title"] != "useQuery" || c2["position"] != float64(2) || c2["analogy"] != "شبیه Turborepo" || c2["selfRating"] != nil || c2["mastery"] != nil ||
		len(c2["prerequisiteIds"].([]any)) != 1 || c2["prerequisiteIds"].([]any)[0] != cids[0].String() {
		t.Errorf("concept = %v", c2)
	}

	// Self-check validation.
	rating := func(id uuid.UUID, r string) map[string]any {
		return map[string]any{"conceptId": id.String(), "rating": r}
	}
	for name, ratings := range map[string][]any{
		"missing one":     {rating(cids[0], "know"), rating(cids[1], "some")},
		"duplicate":       {rating(cids[0], "know"), rating(cids[1], "some"), rating(cids[1], "none")},
		"unknown concept": {rating(cids[0], "know"), rating(cids[1], "some"), rating(uuid.New(), "none")},
		"bad rating":      {rating(cids[0], "know"), rating(cids[1], "some"), rating(cids[2], "expert")},
	} {
		st, body, _ = alice.do("PUT", base+"/self-check", map[string]any{"ratings": ratings})
		expect(t, "self-check "+name, st, body, 400, "")
	}
	if kinds := e.jobKinds(aid); len(kinds) != 1 {
		t.Errorf("rejected self-checks queued jobs: %v", kinds)
	}
	st, body, a = alice.do("PUT", base+"/self-check", map[string]any{"ratings": []any{rating(cids[0], "know"), rating(cids[1], "some"), rating(cids[2], "none")}})
	expect(t, "self-check", st, body, 202, "")
	if a["status"] != "questioning" {
		t.Errorf("status = %v", a["status"])
	}
	if cs := a["concepts"].([]any); cs[0].(map[string]any)["selfRating"] != "know" || cs[2].(map[string]any)["selfRating"] != "none" {
		t.Errorf("ratings not stored: %s", body)
	}
	if kinds := e.jobKinds(aid); len(kinds) != 2 || kinds[1] != "assess_questions" {
		t.Errorf("jobs = %v", kinds)
	}
	st, body, _ = alice.do("PUT", base+"/self-check", map[string]any{"ratings": []any{rating(cids[0], "know"), rating(cids[1], "some"), rating(cids[2], "none")}})
	expect(t, "self-check twice", st, body, 409, "wrong_stage")

	// The worker finishes the questions.
	qids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	add := func(i int, concept uuid.UUID, kind string, opts []string, correct *int32, rubric string) {
		arg := sqlc.InsertAssessmentQuestionParams{
			ID: qids[i], AssessmentID: aidU, ConceptID: concept, UserID: userID, Position: int32(i + 1), Kind: kind,
			Prompt: "سؤال شماره " + string(rune('۱'+i)), Options: opts, Rubric: pgtype.Text{String: rubric, Valid: rubric != ""},
		}
		if correct != nil {
			arg.CorrectIndex = pgtype.Int4{Int32: *correct, Valid: true}
		}
		if err := e.q.InsertAssessmentQuestion(context.Background(), arg); err != nil {
			t.Fatal(err)
		}
	}
	two := int32(2)
	add(0, cids[0], "single_choice", []string{"الف", "ب", "ج"}, &two, "")
	add(1, cids[1], "short_text", []string{}, nil, "RUBRIC-SECRET باید staleTime را توضیح دهد")
	add(2, cids[1], "single_choice", []string{"x", "y"}, func() *int32 { v := int32(0); return &v }(), "")
	e.exec(`UPDATE assessments SET status = 'answering', updated_at = now() WHERE id = $1`, aid)

	st, body, a = alice.do("GET", base, nil)
	expect(t, "get answering", st, body, 200, "")
	for _, secret := range []string{"RUBRIC-SECRET", "rubric", "correct", "correctChoiceIndex", "correct_index"} {
		if strings.Contains(body, secret) {
			t.Errorf("the answer key leaks before completion: body contains %q", secret)
		}
	}
	qs := a["questions"].([]any)
	if len(qs) != 3 || qs[0].(map[string]any)["position"] != float64(1) || qs[1].(map[string]any)["options"] == nil ||
		len(qs[1].(map[string]any)["options"].([]any)) != 0 || qs[0].(map[string]any)["answer"] != nil || qs[0].(map[string]any)["grade"] != nil {
		t.Fatalf("questions = %s", body)
	}

	// Answer validation.
	ans := func(i int, extra map[string]any) map[string]any {
		m := map[string]any{"questionId": qids[i].String(), "dontKnow": false}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	valid := func() []any {
		return []any{ans(0, map[string]any{"choiceIndex": 1}), ans(1, map[string]any{"text": "staleTime تازگی را تعیین می‌کند"}), ans(2, map[string]any{"dontKnow": true})}
	}
	for name, answers := range map[string][]any{
		"missing one":         valid()[:2],
		"duplicate":           append(valid(), ans(0, map[string]any{"choiceIndex": 0})),
		"unknown question":    append(valid()[:2], map[string]any{"questionId": uuid.NewString(), "dontKnow": true}),
		"choice out of range": {ans(0, map[string]any{"choiceIndex": 3}), valid()[1], valid()[2]},
		"negative choice":     {ans(0, map[string]any{"choiceIndex": -1}), valid()[1], valid()[2]},
		"choice missing":      {ans(0, nil), valid()[1], valid()[2]},
		"blank text":          {valid()[0], ans(1, map[string]any{"text": "   "}), valid()[2]},
		"text missing":        {valid()[0], ans(1, nil), valid()[2]},
	} {
		st, body, _ = alice.do("PUT", base+"/answers", map[string]any{"answers": answers})
		expect(t, "answers "+name, st, body, 400, "")
	}
	if a := e.status(aid); a != "answering" {
		t.Fatalf("a rejected answer moved the assessment to %s", a)
	}
	st, body, a = alice.do("PUT", base+"/answers", map[string]any{"answers": valid()})
	expect(t, "answers", st, body, 202, "")
	if a["status"] != "grading" {
		t.Errorf("status = %v", a["status"])
	}
	if kinds := e.jobKinds(aid); len(kinds) != 3 || kinds[2] != "assess_grade" {
		t.Errorf("jobs = %v", kinds)
	}
	for _, secret := range []string{"RUBRIC-SECRET", "correctChoiceIndex"} {
		if strings.Contains(body, secret) {
			t.Errorf("grading response leaks %q", secret)
		}
	}
	q0 := a["questions"].([]any)[0].(map[string]any)
	if ans := q0["answer"].(map[string]any); ans["choiceIndex"] != float64(1) || ans["dontKnow"] != false {
		t.Errorf("stored answer = %v", q0["answer"])
	}
	if ans := a["questions"].([]any)[2].(map[string]any)["answer"].(map[string]any); ans["dontKnow"] != true || ans["choiceIndex"] != nil {
		t.Errorf("dont-know answer = %v", ans)
	}
	st, body, _ = alice.do("PUT", base+"/answers", map[string]any{"answers": valid()})
	expect(t, "answers twice", st, body, 409, "wrong_stage")

	// Grading fails; retry re-runs exactly that stage and keeps the answers.
	e.exec(`UPDATE assessments SET status = 'failed', failed_stage = 'grading', error = 'پاسخی در زمان مقرر نرسید؛ دوباره تلاش کنید.', updated_at = now() WHERE id = $1`, aid)
	st, body, a = alice.do("GET", base, nil)
	expect(t, "get failed", st, body, 200, "")
	if a["status"] != "failed" || a["failedStage"] != "grading" || a["error"] != "پاسخی در زمان مقرر نرسید؛ دوباره تلاش کنید." || len(a["questions"].([]any)) != 3 {
		t.Errorf("failed = %s", body)
	}
	st, body, a = alice.do("POST", base+"/retry", nil)
	expect(t, "retry", st, body, 202, "")
	if a["status"] != "grading" || a["error"] != nil || a["failedStage"] != nil {
		t.Errorf("retried = %s", body)
	}
	if kinds := e.jobKinds(aid); len(kinds) != 4 || kinds[3] != "assess_grade" {
		t.Errorf("jobs = %v", kinds)
	}
	st, body, _ = alice.do("POST", base+"/retry", nil)
	expect(t, "retry twice", st, body, 409, "wrong_stage")

	// Grading done.
	e.exec(`UPDATE assessment_questions SET score = 1, feedback = 'درست بود' WHERE id = $1`, qids[0])
	e.exec(`UPDATE assessment_questions SET score = 0.5, feedback = 'نیمه' WHERE id = $1`, qids[1])
	e.exec(`UPDATE assessment_questions SET score = 0, feedback = 'نمی‌دانستید' WHERE id = $1`, qids[2])
	e.exec(`UPDATE assessment_concepts SET mastery = 'solid', mastery_note = 'خوب' WHERE id = $1`, cids[0])
	e.exec(`UPDATE assessments SET status = 'completed', updated_at = now(), result = $2::jsonb WHERE id = $1`, aid,
		`{"level":"intermediate","summary":"## خلاصه","strengths":["الف"],"gaps":["ب"],"startConceptId":"`+cids[1].String()+`"}`)
	st, body, a = alice.do("GET", base, nil)
	expect(t, "get completed", st, body, 200, "")
	if strings.Contains(body, "RUBRIC-SECRET") || strings.Contains(body, "rubric") {
		t.Error("the rubric must never be returned")
	}
	r := a["result"].(map[string]any)
	if r["level"] != "intermediate" || r["startConceptId"] != cids[1].String() || r["strengths"].([]any)[0] != "الف" {
		t.Errorf("result = %v", r)
	}
	q := a["questions"].([]any)
	g0 := q[0].(map[string]any)["grade"].(map[string]any)
	g1 := q[1].(map[string]any)["grade"].(map[string]any)
	if g0["score"] != float64(1) || g0["correctChoiceIndex"] != float64(2) || g0["feedback"] != "درست بود" || g1["score"] != 0.5 || g1["correctChoiceIndex"] != nil {
		t.Errorf("grades = %v / %v", g0, g1)
	}
	if c := a["concepts"].([]any)[0].(map[string]any); c["mastery"] != "solid" || c["masteryNote"] != "خوب" {
		t.Errorf("concept = %v", c)
	}
	st, body, _ = alice.do("POST", base+"/retry", nil)
	expect(t, "retry completed", st, body, 409, "wrong_stage")

	// A restart replaces everything.
	st, body, a = alice.do("POST", base, nil)
	expect(t, "restart", st, body, 202, "")
	if a["id"] == aid || a["status"] != "mapping" || len(a["concepts"].([]any)) != 0 {
		t.Errorf("restarted = %s", body)
	}
	var n int
	_ = pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM assessment_concepts WHERE assessment_id = $1) + (SELECT count(*) FROM assessment_questions WHERE assessment_id = $1) + (SELECT count(*) FROM assessments WHERE id = $1)`, aid).Scan(&n)
	if n != 0 {
		t.Errorf("old assessment left %d rows", n)
	}

	// A stage stuck for more than 10 minutes may be restarted; a fresh one may not.
	newID := a["id"].(string)
	e.exec(`UPDATE assessments SET updated_at = now() - interval '9 minutes' WHERE id = $1`, newID)
	st, body, _ = alice.do("POST", base, nil)
	expect(t, "start at 9 minutes", st, body, 409, "assessment_running")
	e.exec(`UPDATE assessments SET updated_at = now() - interval '11 minutes' WHERE id = $1`, newID)
	st, body, a = alice.do("POST", base, nil)
	expect(t, "start when stuck", st, body, 202, "")
	if a["id"] == newID {
		t.Error("a stuck assessment must be replaced")
	}
	// Waiting for the learner is never "running", whatever the age.
	e.exec(`UPDATE assessments SET status = 'self_check', updated_at = now() - interval '2 days' WHERE id = $1`, a["id"])
	st, body, _ = alice.do("POST", base, nil)
	expect(t, "restart from self_check", st, body, 202, "")

	// Bob's own project is untouched by all of it.
	st, body, p2 := bob.do("POST", "/api/projects", map[string]string{"goal": "Go"})
	expect(t, "bob project", st, body, 201, "")
	st, body, _ = bob.do("GET", "/api/projects/"+p2["id"].(string)+"/assessment", nil)
	expect(t, "bob get", st, body, 404, "assessment_not_found")
	st, body, _ = bob.do("GET", base, nil)
	expect(t, "bob get alice's", st, body, 404, "project_not_found")
}

func (e *env) status(id string) string {
	var s string
	_ = e.pool.QueryRow(context.Background(), `SELECT status FROM assessments WHERE id = $1`, id).Scan(&s)
	return s
}

func TestAssessmentQuotaOfTheDefaultKey(t *testing.T) {
	pool := dbtest.New(t)
	e := &env{t: t, pool: pool, q: sqlc.New(pool)}
	h := newServer(t, pool, ai.Config{
		Defaults:    map[ai.Tier]ai.Default{ai.Strong: {Kind: ai.Anthropic, Model: "claude-x", APIKey: "server-key"}},
		DailyLimits: map[ai.Tier]int{ai.Strong: 2},
	})
	u := &client{t: t, h: h}
	u.register("quota@example.com")
	st, body, p := u.do("POST", "/api/projects", map[string]string{"goal": "Go"})
	expect(t, "project", st, body, 201, "")
	base := "/api/projects/" + p["id"].(string) + "/assessment"

	// The default key serves the strong tier while quota remains.
	st, body, _ = u.do("POST", base, nil)
	expect(t, "start with the default key", st, body, 202, "")

	// Used up: no new stage can begin, whichever endpoint asks for it.
	var uid uuid.UUID
	_ = pool.QueryRow(context.Background(), `SELECT id FROM users WHERE email = 'quota@example.com'`).Scan(&uid)
	e.exec(`INSERT INTO ai_usage (user_id, day, tier, requests) VALUES ($1, (now() AT TIME ZONE 'UTC')::date, 'strong', 2)
	        ON CONFLICT (user_id, day, tier) DO UPDATE SET requests = 2`, uid)
	e.exec(`UPDATE assessments SET status = 'self_check' WHERE project_id = $1`, p["id"])
	st, body, _ = u.do("POST", base, nil)
	expect(t, "start over quota", st, body, 429, "quota_exceeded")

	e.exec(`INSERT INTO assessment_concepts (assessment_id, user_id, position, title, summary) SELECT id, user_id, 1, 'A', 'خلاصه' FROM assessments WHERE project_id = $1`, p["id"])
	var cid uuid.UUID
	_ = pool.QueryRow(context.Background(), `SELECT id FROM assessment_concepts LIMIT 1`).Scan(&cid)
	st, body, _ = u.do("PUT", base+"/self-check", map[string]any{"ratings": []any{map[string]any{"conceptId": cid.String(), "rating": "know"}}})
	expect(t, "self-check over quota", st, body, 429, "quota_exceeded")
	if s := e.statusByProject(p["id"].(string)); s != "self_check" {
		t.Errorf("a refused stage moved the assessment to %s", s)
	}

	e.exec(`UPDATE assessments SET status = 'failed', failed_stage = 'mapping', error = 'x' WHERE project_id = $1`, p["id"])
	st, body, _ = u.do("POST", base+"/retry", nil)
	expect(t, "retry over quota", st, body, 429, "quota_exceeded")
	if s := e.statusByProject(p["id"].(string)); s != "failed" {
		t.Errorf("a refused retry moved the assessment to %s", s)
	}
}

func (e *env) statusByProject(pid string) string {
	var s string
	_ = e.pool.QueryRow(context.Background(), `SELECT status FROM assessments WHERE project_id = $1`, pid).Scan(&s)
	return s
}
