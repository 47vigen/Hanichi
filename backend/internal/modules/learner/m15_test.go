package learner

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

func TestLearnerCard(t *testing.T) {
	s, uid, other := fixture(t)
	ctx := context.Background()
	if card := must[api.LearnerMemory](t)(s.Memory(ctx, uid)).Card; card != nil {
		t.Fatalf("card before any edit: %+v", card)
	}
	card := must[api.LearnerCard](t)(s.UpdateCard(ctx, uid, api.LearnerCardInput{Goal: ptr("  یادگیری React  "), Level: ptr("مبتدی")}))
	if card.Goal == nil || card.Goal.Value != "یادگیری React" || card.Goal.Source != "user" || card.Style != nil {
		t.Fatalf("first edit: %+v", card)
	}
	if _, err := s.UpdateCard(ctx, uid, api.LearnerCardInput{Focus: ptr(strings.Repeat("ا", 121))}); err != errInvalid {
		t.Fatalf("overlong field: %v", err)
	}

	// An AI refresh fills the empty fields but never replaces the learner's own.
	attempt := uuid.New()
	_, err := s.pool.Exec(ctx, `INSERT INTO learner_memories (user_id, status, attempt_id) VALUES ($1, 'updating', $2)`, uid, attempt)
	check(t, err)
	worker := memoryWorker{s: s, model: completerFunc(func(ai.Tier, ai.Request) (ai.Response, error) {
		return ai.Response{Text: `{"summary":"خلاصه","card":{"goal":"هدف هوش مصنوعی","level":"متوسط","style":"تمرین‌محور",
			"schedule":"شب‌ها، ۳۰ دقیقه","focus":null},"items":[]}`}, nil
	})}
	check(t, worker.Work(ctx, job(jobs.MemoryRefreshArgs{UserID: uid, AttemptID: attempt, Tier: ai.Medium})))
	out := must[api.LearnerMemory](t)(s.Memory(ctx, uid))
	c := out.Card
	if c == nil || c.Goal.Value != "یادگیری React" || c.Goal.Source != "user" || c.Level.Value != "مبتدی" || c.Level.Source != "user" {
		t.Fatalf("AI overwrote user fields: %+v", c)
	}
	if c.Style == nil || c.Style.Source != "ai" || c.Schedule == nil || c.Schedule.Value != "شب‌ها، ۳۰ دقیقه" || c.Focus != nil {
		t.Fatalf("AI fields: %+v", c)
	}

	// Clearing an override leaves it empty until the next refresh; omitted fields stay.
	card = must[api.LearnerCard](t)(s.UpdateCard(ctx, uid, api.LearnerCardInput{Goal: ptr(""), Style: ptr("")}))
	if card.Goal != nil || card.Style != nil || card.Level == nil || card.Schedule == nil {
		t.Fatalf("clear: %+v", card)
	}
	_, err = s.pool.Exec(ctx, `UPDATE learner_memories SET status = 'updating', attempt_id = $2 WHERE user_id = $1`, uid, attempt)
	check(t, err)
	check(t, worker.Work(ctx, job(jobs.MemoryRefreshArgs{UserID: uid, AttemptID: attempt, Tier: ai.Medium})))
	c = must[api.LearnerMemory](t)(s.Memory(ctx, uid)).Card
	if c.Goal == nil || c.Goal.Source != "ai" || c.Goal.Value != "هدف هوش مصنوعی" || c.Level.Source != "user" {
		t.Fatalf("refill after clear: %+v", c)
	}
	if foreign := must[api.LearnerMemory](t)(s.Memory(ctx, other)).Card; foreign != nil {
		t.Fatal("foreign card exposed")
	}
	text := must[string](t)(s.CardText(ctx, uid))
	if !strings.Contains(text, "مبتدی") {
		t.Fatalf("card text: %q", text)
	}
}

func TestAskMemoryLifecycle(t *testing.T) {
	s, uid, other := fixture(t)
	ctx := context.Background()
	project := testProject(t, s, uid)
	_, err := s.UpdateCard(ctx, uid, api.LearnerCardInput{Goal: ptr("هدف من")})
	check(t, err)
	_, err = s.pool.Exec(ctx, `INSERT INTO learner_memory_items (user_id, kind, text, source) VALUES ($1, 'weakness', 'closure ضعیف است', 'user')`, uid)
	check(t, err)

	if _, err := s.AskMemory(ctx, uid, api.MemoryQuestionInput{Question: "ا"}); err != errInvalid {
		t.Fatalf("short question: %v", err)
	}
	q := must[api.MemoryQuestion](t)(s.AskMemory(ctx, uid, api.MemoryQuestionInput{Question: "نقطه‌ضعف‌های من چیست؟"}))
	if q.Status != "updating" || q.Evidence == nil || q.Answer != nil {
		t.Fatalf("new question: %+v", q)
	}
	var queued int
	check(t, s.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = 'learner_memory_question' AND queue = 'ai'`).Scan(&queued))
	if queued != 1 {
		t.Fatalf("queued jobs: %d", queued)
	}

	var seen string
	worker := questionWorker{s: s, model: completerFunc(func(_ ai.Tier, req ai.Request) (ai.Response, error) {
		seen = req.User
		return ai.Response{Text: `{"answer":"**closure** نیاز به تمرین دارد.","evidence":[
			{"kind":"memory_item","text":"یادداشت شما دربارهٔ closure","projectId":null},
			{"kind":"quiz","text":"۲ از ۵ پاسخ غلط","projectId":"` + project.ID.String() + `"},
			{"kind":"quiz","text":"پروژهٔ دیگران","projectId":"` + uuid.NewString() + `"},
			{"kind":"bogus","text":"نامعتبر","projectId":null}]}`}, nil
	})}
	check(t, worker.Work(ctx, job(jobs.MemoryQuestionArgs{UserID: uid, QuestionID: q.Id, Tier: ai.Strong})))
	got := must[api.MemoryQuestion](t)(s.GetQuestion(ctx, uid, q.Id))
	if got.Status != "ready" || got.Answer == nil || got.AnsweredAt == nil || len(got.Evidence) != 3 {
		t.Fatalf("answered: %+v", got)
	}
	if got.Evidence[1].ProjectId == nil || *got.Evidence[1].ProjectId != project.ID || got.Evidence[2].ProjectId != nil {
		t.Fatalf("evidence projects: %+v", got.Evidence)
	}
	for _, want := range []string{"هدف من", "closure ضعیف است", "activityLast30Days", "نقطه‌ضعف‌های من چیست؟"} {
		if !strings.Contains(seen, want) {
			t.Errorf("question context misses %q: %s", want, seen)
		}
	}

	// Ownership: another learner sees and deletes nothing.
	if _, err := s.GetQuestion(ctx, other, q.Id); err != errMissing || s.DeleteQuestion(ctx, other, q.Id) != errMissing {
		t.Fatal("foreign question was accessible")
	}
	if list := must[[]api.MemoryQuestion](t)(s.ListQuestions(ctx, other)); len(list) != 0 {
		t.Fatalf("foreign list: %+v", list)
	}

	// A model that is not available marks the question failed instead of retrying forever.
	q2 := must[api.MemoryQuestion](t)(s.AskMemory(ctx, uid, api.MemoryQuestionInput{Question: "سؤال دوم من"}))
	failing := questionWorker{s: s, model: completerFunc(func(ai.Tier, ai.Request) (ai.Response, error) { return ai.Response{}, ai.ErrNotConfigured })}
	check(t, failing.Work(ctx, job(jobs.MemoryQuestionArgs{UserID: uid, QuestionID: q2.Id, Tier: ai.Medium})))
	if got := must[api.MemoryQuestion](t)(s.GetQuestion(ctx, uid, q2.Id)); got.Status != "failed" || got.Error == nil {
		t.Fatalf("failed question: %+v", got)
	}

	check(t, s.DeleteQuestion(ctx, uid, q.Id))
	if _, err := s.GetQuestion(ctx, uid, q.Id); err != errMissing {
		t.Fatalf("deleted question: %v", err)
	}

	// AI availability and the daily limit.
	s.ai = preflightFunc(func(context.Context, uuid.UUID, ai.Tier) error { return ai.ErrNotConfigured })
	if _, err := s.AskMemory(ctx, uid, api.MemoryQuestionInput{Question: "بدون مدل"}); err != errAI {
		t.Fatalf("no model: %v", err)
	}
	s.ai = preflightFunc(func(context.Context, uuid.UUID, ai.Tier) error { return ai.ErrQuotaExceeded })
	if _, err := s.AskMemory(ctx, uid, api.MemoryQuestionInput{Question: "بدون سهمیه"}); err != errQuota {
		t.Fatalf("quota: %v", err)
	}
	s.ai = preflightFunc(func(context.Context, uuid.UUID, ai.Tier) error { return nil })
	_, err = s.pool.Exec(ctx, `INSERT INTO memory_questions (user_id, question) SELECT $1, 'سؤال شمارهٔ ' || n FROM generate_series(1, $2) n`,
		uid, MaxQuestionsPerDay)
	check(t, err)
	if _, err := s.AskMemory(ctx, uid, api.MemoryQuestionInput{Question: "یکی بیشتر از سقف"}); err != errAskLimit {
		t.Fatalf("daily limit: %v", err)
	}
	if _, err := s.AskMemory(ctx, other, api.MemoryQuestionInput{Question: "پرسش کاربر دیگر"}); err != nil {
		t.Fatalf("another learner's limit: %v", err)
	}
	if list := must[[]api.MemoryQuestion](t)(s.ListQuestions(ctx, uid)); len(list) != 20 {
		t.Fatalf("list keeps the latest 20, got %d", len(list))
	}
}

func TestConsolidate(t *testing.T) {
	s, uid, _ := fixture(t)
	ctx := context.Background()
	active := testProject(t, s, uid)
	idle := testProject(t, s, uid)
	today := must[time.Time](t)(localDate(s.now(), nil))
	_, err := s.pool.Exec(ctx, `INSERT INTO activity_days (user_id, project_id, local_date, active_seconds) VALUES ($1, $2, $3, 600)`, uid, active.ID, today)
	check(t, err)
	_, err = s.pool.Exec(ctx, `INSERT INTO learner_memories (user_id, status, attempt_id) VALUES ($1, 'ready', gen_random_uuid())`, uid)
	check(t, err)

	insert := func(kind, text, source string, pinned bool, project *uuid.UUID, evidence string) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		check(t, s.pool.QueryRow(ctx, `INSERT INTO learner_memory_items (user_id, kind, text, source, pinned, project_id, evidence)
			VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')) RETURNING id`, uid, kind, text, source, pinned, project, evidence).Scan(&id))
		return id
	}
	userNote := insert("note", "ضعیف در closure", "user", false, nil, "")
	pinned := insert("note", "سنجاق‌شده قدیمی", "ai", true, &idle.ID, "")
	userStale := insert("note", "یادداشت من دربارهٔ پروژهٔ بی‌فعالیت", "user", false, &idle.ID, "")
	dupOfUser := insert("note", "ضعیف  در closure.", "ai", false, nil, "")
	dupA := insert("goal", "یادگیری هوك‌ها", "ai", false, &active.ID, "از آزمون")
	dupB := insert("goal", "یادگیری هوک‌ها.", "ai", false, &active.ID, "از تمرین")
	idleAI := insert("strength", "قوی در state", "ai", false, &idle.ID, "")
	generalAI := insert("habit", "شب‌ها مطالعه می‌کند", "ai", false, nil, "")
	// Staleness is cleared when supported again.
	wasStale := insert("note", "دوباره فعال", "ai", false, &active.ID, "")
	_, err = s.pool.Exec(ctx, `UPDATE learner_memory_items SET stale = true WHERE id = $1`, wasStale)
	check(t, err)

	exists := func(id uuid.UUID) bool {
		var ok bool
		check(t, s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM learner_memory_items WHERE id = $1)`, id).Scan(&ok))
		return ok
	}
	staleOf := func(id uuid.UUID) bool {
		var v bool
		check(t, s.pool.QueryRow(ctx, `SELECT stale FROM learner_memory_items WHERE id = $1`, id).Scan(&v))
		return v
	}
	snapshot := func(id uuid.UUID) string {
		var v string
		check(t, s.pool.QueryRow(ctx, `SELECT text || '|' || pinned::text || '|' || stale::text || '|' || source FROM learner_memory_items WHERE id = $1`, id).Scan(&v))
		return v
	}
	protected := []uuid.UUID{userNote, pinned, userStale}
	before := map[uuid.UUID]string{}
	for _, id := range protected {
		before[id] = snapshot(id)
	}

	// Deterministic part only: no model.
	check(t, s.Consolidate(ctx, uid, nil))
	if exists(dupOfUser) || exists(dupB) == exists(dupA) {
		t.Fatalf("duplicates: dupOfUser=%v dupA=%v dupB=%v", exists(dupOfUser), exists(dupA), exists(dupB))
	}
	keep := dupA
	if exists(dupB) {
		keep = dupB
	}
	var evidence string
	check(t, s.pool.QueryRow(ctx, `SELECT evidence FROM learner_memory_items WHERE id = $1`, keep).Scan(&evidence))
	if !strings.Contains(evidence, "از آزمون") || !strings.Contains(evidence, "از تمرین") {
		t.Fatalf("evidence union: %q", evidence)
	}
	if !staleOf(idleAI) || staleOf(generalAI) || staleOf(wasStale) || staleOf(keep) {
		t.Fatalf("staleness: idle=%v general=%v wasStale=%v keep=%v", staleOf(idleAI), staleOf(generalAI), staleOf(wasStale), staleOf(keep))
	}
	for _, id := range protected {
		if snapshot(id) != before[id] {
			t.Fatalf("protected item changed: %q -> %q", before[id], snapshot(id))
		}
	}
	mem := must[api.LearnerMemory](t)(s.Memory(ctx, uid))
	if mem.ConsolidatedAt == nil || mem.Version != 1 {
		t.Fatalf("consolidated_at/version: %+v %d", mem.ConsolidatedAt, mem.Version)
	}
	var idleStale *bool
	for _, i := range mem.Items {
		if i.Id == idleAI {
			idleStale = i.Stale
		}
	}
	if idleStale == nil || !*idleStale {
		t.Fatal("stale flag missing from the API item")
	}

	// A second run changes nothing, so the version stays.
	check(t, s.Consolidate(ctx, uid, nil))
	if v := must[api.LearnerMemory](t)(s.Memory(ctx, uid)).Version; v != 1 {
		t.Fatalf("idempotent run bumped version to %d", v)
	}

	// The model may merge and drop AI items, but ids of user or pinned items are ignored.
	mergeKeep := insert("preference", "ترجیح می‌دهد مثال ببیند", "ai", false, nil, "")
	mergeDrop := insert("preference", "از مثال یاد می‌گیرد", "ai", false, nil, "")
	contradicted := insert("weakness", "در generalAI ضعیف", "ai", false, nil, "")
	var calls int
	model := completerFunc(func(tier ai.Tier, req ai.Request) (ai.Response, error) {
		calls++
		if !req.Interactive || req.JSON == nil {
			t.Fatalf("consolidation request: %+v", req)
		}
		return ai.Response{Text: `{"merges":[{"keepId":"` + mergeKeep.String() + `","dropIds":["` + mergeDrop.String() + `","` + userNote.String() + `","` + uuid.NewString() + `"],"text":"ترجیح می‌دهد با مثال یاد بگیرد"},
			{"keepId":"` + pinned.String() + `","dropIds":["` + generalAI.String() + `"],"text":null}],
			"contradicted":["` + contradicted.String() + `","` + userStale.String() + `","` + pinned.String() + `"]}`}, nil
	})
	check(t, s.Consolidate(ctx, uid, model))
	if calls != 1 {
		t.Fatalf("model calls: %d", calls)
	}
	if !exists(mergeKeep) || exists(mergeDrop) || exists(contradicted) {
		t.Fatalf("AI merge: keep=%v drop=%v contradicted=%v", exists(mergeKeep), exists(mergeDrop), exists(contradicted))
	}
	if snapshot(mergeKeep) != "ترجیح می‌دهد با مثال یاد بگیرد|false|false|ai" {
		t.Fatalf("merged text: %q", snapshot(mergeKeep))
	}
	if !exists(generalAI) {
		t.Fatal("an unpinned item was merged into a pinned keeper")
	}
	for _, id := range protected {
		if !exists(id) || snapshot(id) != before[id] {
			t.Fatalf("protected item touched by AI plan: %q -> %q", before[id], snapshot(id))
		}
	}
	if v := must[api.LearnerMemory](t)(s.Memory(ctx, uid)).Version; v != 2 {
		t.Fatalf("version after AI changes: %d", v)
	}

	// Quota or an unavailable model falls back to the deterministic part without error.
	s.ai = preflightFunc(func(context.Context, uuid.UUID, ai.Tier) error { return ai.ErrQuotaExceeded })
	check(t, s.Consolidate(ctx, uid, model))
	if calls != 1 {
		t.Fatal("model was called despite exhausted quota")
	}
	s.ai = preflightFunc(func(context.Context, uuid.UUID, ai.Tier) error { return nil })
	awaiting := completerFunc(func(ai.Tier, ai.Request) (ai.Response, error) { return ai.Response{}, &ai.ErrAwaitingAgent{} })
	check(t, s.Consolidate(ctx, uid, awaiting))
}

type insightFixture struct {
	s                           *Service
	team, teamProject           uuid.UUID
	manager, member, m1, m2, m3 uuid.UUID
	outsider                    uuid.UUID
	stepA, stepB, taskA, taskB  uuid.UUID
	conceptClosure              string
}

func setupInsights(t *testing.T) insightFixture {
	t.Helper()
	s, manager, _ := fixture(t)
	ctx := context.Background()
	f := insightFixture{s: s, manager: manager}
	f.member = dbtest.User(t, s.q, "member@example.com")
	f.m1 = dbtest.User(t, s.q, "m1@example.com")
	f.m2 = dbtest.User(t, s.q, "m2@example.com")
	f.m3 = dbtest.User(t, s.q, "m3@example.com")
	f.outsider = dbtest.User(t, s.q, "outsider@example.com")
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := s.pool.Exec(ctx, sql, args...)
		check(t, err)
	}
	check(t, s.pool.QueryRow(ctx, `WITH t AS (INSERT INTO teams (name) VALUES ('تیم آزمایشی') RETURNING id),
		m AS (INSERT INTO team_members (team_id, user_id, role) SELECT t.id, u.id, u.role FROM t,
			unnest($1::uuid[], $2::text[]) AS u(id, role))
		SELECT id FROM t`,
		[]uuid.UUID{manager, f.member, f.m1, f.m2, f.m3}, []string{"owner", "member", "member", "member", "member"}).Scan(&f.team))

	source := testProject(t, s, manager)
	srcPlan := readyPlan(t, s, manager, source.ID)
	f.stepA, f.taskA = addStep(t, s, srcPlan, 1, "قدم اول", false)
	f.stepB, f.taskB = addStep(t, s, srcPlan, 2, "قدم دوم", false)
	check(t, s.pool.QueryRow(ctx, `INSERT INTO team_projects (team_id, manager_project_id, source_plan_id, manager_id)
		VALUES ($1, $2, $3, $4) RETURNING id`, f.team, source.ID, srcPlan.ID, manager).Scan(&f.teamProject))

	copyFor := func(user uuid.UUID) (planID, stepA, stepB, taskA, taskB, project uuid.UUID) {
		p := testProject(t, s, user)
		plan := readyPlan(t, s, user, p.ID)
		stepA, taskA = addStep(t, s, plan, 1, "قدم اول", false)
		stepB, taskB = addStep(t, s, plan, 2, "قدم دوم", false)
		exec(`UPDATE plan_steps SET team_step_id = CASE position WHEN 1 THEN $2::uuid ELSE $3::uuid END WHERE plan_id = $1`, plan.ID, f.stepA, f.stepB)
		exec(`UPDATE plan_tasks SET team_task_id = CASE id WHEN $2 THEN $4::uuid WHEN $3 THEN $5::uuid END WHERE plan_id = $1`, plan.ID, taskA, taskB, f.taskA, f.taskB)
		exec(`UPDATE plans SET created_at = now() - interval '10 days' WHERE id = $1`, plan.ID)
		exec(`INSERT INTO team_project_copies (team_project_id, team_id, user_id, project_id) VALUES ($1, $2, $3, $4)`, f.teamProject, f.team, user, p.ID)
		return plan.ID, stepA, stepB, taskA, taskB, p.ID
	}
	type copyRef struct{ plan, a, b, ta, tb, project uuid.UUID }
	refs := map[uuid.UUID]copyRef{}
	for _, u := range []uuid.UUID{f.m1, f.m2, f.m3} {
		var r copyRef
		r.plan, r.a, r.b, r.ta, r.tb, r.project = copyFor(u)
		refs[u] = r
	}
	// m3 finished step A five days ago and then went quiet on step B.
	exec(`UPDATE plan_steps SET completed_at = now() - interval '5 days' WHERE id = $1`, refs[f.m3].a)
	exec(`UPDATE plan_tasks SET done_at = now() - interval '5 days' WHERE id = $1`, refs[f.m3].ta)

	// Code exercises: shared task A has submissions from two members; task B from m3 only.
	submit := func(user uuid.UUID, task uuid.UUID, project uuid.UUID, score float64) {
		var ex uuid.UUID
		err := s.pool.QueryRow(ctx, `SELECT id FROM code_exercises WHERE user_id = $1 AND task_id = $2`, user, task).Scan(&ex)
		if err != nil {
			check(t, s.pool.QueryRow(ctx, `INSERT INTO code_exercises (user_id, project_id, task_id, status, title, language)
				VALUES ($1, $2, $3, 'ready', 'تمرین', 'javascript') RETURNING id`, user, project, task).Scan(&ex))
		}
		exec(`INSERT INTO code_submissions (user_id, exercise_id, code, language, run, status, score) VALUES ($1, $2, 'x', 'javascript', '{}', 'ready', $3)`, user, ex, score)
	}
	submit(f.m1, refs[f.m1].ta, refs[f.m1].project, 0.2)
	submit(f.m1, refs[f.m1].ta, refs[f.m1].project, 0.9)
	submit(f.m2, refs[f.m2].ta, refs[f.m2].project, 0.3)
	submit(f.m3, refs[f.m3].tb, refs[f.m3].project, 0.1)

	// Weak concepts: "closure" for m1 and m2, "scope" for m3 alone.
	concept := func(user uuid.UUID, project uuid.UUID, title string) {
		var assessment, conceptID uuid.UUID
		err := s.pool.QueryRow(ctx, `SELECT id FROM assessments WHERE project_id = $1`, project).Scan(&assessment)
		if err != nil {
			check(t, s.pool.QueryRow(ctx, `INSERT INTO assessments (project_id, user_id, status) VALUES ($1, $2, 'self_check') RETURNING id`, project, user).Scan(&assessment))
		}
		check(t, s.pool.QueryRow(ctx, `INSERT INTO assessment_concepts (assessment_id, user_id, position, title, summary)
			VALUES ($1, $2, 1, $3, 's') RETURNING id`, assessment, user, title).Scan(&conceptID))
		exec(`INSERT INTO learner_memory_items (user_id, kind, text, source, concept_id) VALUES ($1, 'weakness', 'متن شخصی محرمانه', 'ai', $2)`, user, conceptID)
	}
	concept(f.m1, refs[f.m1].project, "Closure")
	concept(f.m2, refs[f.m2].project, "closure")
	concept(f.m3, refs[f.m3].project, "Scope")
	return f
}

func TestTeamProjectInsights(t *testing.T) {
	f := setupInsights(t)
	s := f.s
	ctx := context.Background()

	// Permissions: only owners and managers; unknown teams and projects are 404.
	if _, err := s.Insights(ctx, f.team, f.teamProject, f.member); err != errForbidden {
		t.Fatalf("member: %v", err)
	}
	if _, err := s.RefreshInsights(ctx, f.team, f.teamProject, f.member); err != errForbidden {
		t.Fatalf("member refresh: %v", err)
	}
	if _, err := s.Insights(ctx, f.team, f.teamProject, f.outsider); err != errMissing {
		t.Fatalf("outsider: %v", err)
	}
	if _, err := s.Insights(ctx, f.team, uuid.New(), f.manager); err != errMissing {
		t.Fatalf("unknown project: %v", err)
	}
	if _, err := s.Insights(ctx, uuid.New(), f.teamProject, f.manager); err != errMissing {
		t.Fatalf("unknown team: %v", err)
	}

	out := must[api.TeamProjectInsights](t)(s.Insights(ctx, f.team, f.teamProject, f.manager))
	if out.Status != "ready" || out.Summary != nil || out.GeneratedAt != nil || out.MemberCount != 3 {
		t.Fatalf("never generated: %+v", out)
	}
	// m3's recent task counted as activity five days ago.
	if out.ActiveMembers != 1 {
		t.Fatalf("active members: %d", out.ActiveMembers)
	}
	// Step A: m1 and m2 are stuck (copy created 10 days ago); m3 finished it. Step B has one stuck
	// member only, so it is hidden.
	if len(out.StuckSteps) != 1 || out.StuckSteps[0].StepId != f.stepA || out.StuckSteps[0].MembersStuck != 2 ||
		out.StuckSteps[0].MembersDone != 1 || out.StuckSteps[0].AvgDays != nil {
		t.Fatalf("stuck steps: %+v", out.StuckSteps)
	}
	// Exercise on task A: 3 submissions, 2 below 0.7, from two members; task B has one member.
	if len(out.HardQuestions) != 1 || out.HardQuestions[0].Attempts != 3 || out.HardQuestions[0].Text != "قدم اول" ||
		out.HardQuestions[0].WrongRate < 0.66 || out.HardQuestions[0].WrongRate > 0.67 {
		t.Fatalf("hard questions: %+v", out.HardQuestions)
	}
	if len(out.WeakConcepts) != 1 || out.WeakConcepts[0].Members != 2 || !strings.EqualFold(out.WeakConcepts[0].Concept, "closure") {
		t.Fatalf("weak concepts: %+v", out.WeakConcepts)
	}
	raw, err := json.Marshal(out)
	check(t, err)
	for _, id := range []uuid.UUID{f.manager, f.member, f.m1, f.m2, f.m3, f.outsider} {
		if strings.Contains(string(raw), id.String()) {
			t.Fatalf("insights leak a user id: %s", raw)
		}
	}
	for _, leak := range []string{"example.com", "متن شخصی محرمانه", "Scope"} {
		if strings.Contains(string(raw), leak) {
			t.Fatalf("insights leak %q: %s", leak, raw)
		}
	}

	// Refresh: queued once, summarised from aggregates only, then cached.
	queued := must[api.TeamProjectInsights](t)(s.RefreshInsights(ctx, f.team, f.teamProject, f.manager))
	if queued.Status != "updating" {
		t.Fatalf("refresh status: %+v", queued)
	}
	if _, err := s.RefreshInsights(ctx, f.team, f.teamProject, f.manager); err != errInsightsUpdating {
		t.Fatalf("duplicate refresh: %v", err)
	}
	var attempt uuid.UUID
	check(t, s.pool.QueryRow(ctx, `SELECT attempt_id FROM team_project_insights WHERE team_project_id = $1`, f.teamProject).Scan(&attempt))
	worker := insightsWorker{s: s, model: completerFunc(func(_ ai.Tier, req ai.Request) (ai.Response, error) {
		for _, id := range []uuid.UUID{f.manager, f.m1, f.m2, f.m3} {
			if strings.Contains(req.User, id.String()) || strings.Contains(req.System, id.String()) {
				t.Fatalf("prompt leaks a user id: %s", req.User)
			}
		}
		if !strings.Contains(req.User, "membersStuck") {
			t.Fatalf("aggregates missing from the prompt: %s", req.User)
		}
		return ai.Response{Text: `{"summary":"**قدم اول** را دوباره توضیح دهید."}`}, nil
	})}
	check(t, worker.Work(ctx, job(jobs.InsightsArgs{TeamProjectID: f.teamProject, AttemptID: attempt, RequestedBy: f.manager, Tier: ai.Strong})))
	out = must[api.TeamProjectInsights](t)(s.Insights(ctx, f.team, f.teamProject, f.manager))
	if out.Status != "ready" || out.Summary == nil || out.GeneratedAt == nil {
		t.Fatalf("after refresh: %+v", out)
	}
	var unread int
	check(t, s.pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND kind = 'announcement'`, f.manager).Scan(&unread))
	if unread != 1 {
		t.Fatalf("manager notifications: %d", unread)
	}

	// A failing model records the failure and keeps the old summary readable.
	check(t, func() error {
		_, err := s.RefreshInsights(ctx, f.team, f.teamProject, f.manager)
		return err
	}())
	check(t, s.pool.QueryRow(ctx, `SELECT attempt_id FROM team_project_insights WHERE team_project_id = $1`, f.teamProject).Scan(&attempt))
	failing := insightsWorker{s: s, model: completerFunc(func(ai.Tier, ai.Request) (ai.Response, error) { return ai.Response{}, ai.ErrQuotaExceeded })}
	check(t, failing.Work(ctx, job(jobs.InsightsArgs{TeamProjectID: f.teamProject, AttemptID: attempt, RequestedBy: f.manager, Tier: ai.Strong})))
	out = must[api.TeamProjectInsights](t)(s.Insights(ctx, f.team, f.teamProject, f.manager))
	if out.Status != "failed" || out.Summary == nil {
		t.Fatalf("failed refresh: %+v", out)
	}
}
