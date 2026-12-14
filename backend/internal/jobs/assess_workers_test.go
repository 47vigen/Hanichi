package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

// scriptedAI answers each Complete call from a script; an entry is a string (the model's text)
// or an error. It keeps the requests so tests can look at the prompts.
type scriptedAI struct {
	mu      sync.Mutex
	replies []any
	reqs    []ai.Request
	tiers   []ai.Tier
	hook    func(call int) // runs before the reply of call n (1-based)
}

func (f *scriptedAI) Complete(_ context.Context, _ uuid.UUID, t ai.Tier, r ai.Request) (ai.Response, error) {
	f.mu.Lock()
	f.reqs = append(f.reqs, r)
	f.tiers = append(f.tiers, t)
	n := len(f.reqs)
	hook := f.hook
	f.mu.Unlock()
	if hook != nil {
		hook(n)
	}
	if n > len(f.replies) {
		return ai.Response{}, fmt.Errorf("unexpected model call %d", n)
	}
	switch v := f.replies[n-1].(type) {
	case error:
		return ai.Response{}, v
	case ai.Response:
		return v, nil
	case string:
		return ai.Response{Text: v, InputTokens: 10, OutputTokens: 20}, nil
	}
	panic("bad script entry")
}

type assessEnv struct {
	t       *testing.T
	q       *sqlc.Queries
	user    uuid.UUID
	project uuid.UUID
	fake    *scriptedAI
	runner  *AssessRunner
}

func newAssessEnv(t *testing.T, replies ...any) *assessEnv {
	t.Helper()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	user := dbtest.User(t, q, "a@example.com")
	p, err := q.CreateProject(context.Background(), sqlc.CreateProjectParams{UserID: user, Title: "t", Goal: "یادگیری TanStack Query"})
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptedAI{replies: replies}
	return &assessEnv{t: t, q: q, user: user, project: p.ID, fake: fake, runner: &AssessRunner{
		Pool: pool, Queries: q, AI: fake, Log: discard,
		NewRand: func() *rand.Rand { return rand.New(rand.NewPCG(7, 7)) },
	}}
}

func (e *assessEnv) newAssessment(status string) uuid.UUID {
	e.t.Helper()
	a, err := e.q.CreateAssessment(context.Background(), sqlc.CreateAssessmentParams{ProjectID: e.project, UserID: e.user})
	if err != nil {
		e.t.Fatal(err)
	}
	if status != "mapping" {
		e.exec(`UPDATE assessments SET status = $2 WHERE id = $1`, a.ID, status)
	}
	return a.ID
}

func (e *assessEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.runner.Pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *assessEnv) get(id uuid.UUID) sqlc.Assessment {
	e.t.Helper()
	a, err := e.q.GetAssessment(context.Background(), sqlc.GetAssessmentParams{ID: id, UserID: e.user})
	if err != nil {
		e.t.Fatal(err)
	}
	return a
}

func (e *assessEnv) concepts(id uuid.UUID) []sqlc.AssessmentConcept {
	e.t.Helper()
	cs, err := e.q.ListAssessmentConcepts(context.Background(), sqlc.ListAssessmentConceptsParams{AssessmentID: id, UserID: e.user})
	if err != nil {
		e.t.Fatal(err)
	}
	return cs
}

func (e *assessEnv) questions(id uuid.UUID) []sqlc.AssessmentQuestion {
	e.t.Helper()
	qs, err := e.q.ListAssessmentQuestions(context.Background(), sqlc.ListAssessmentQuestionsParams{AssessmentID: id, UserID: e.user})
	if err != nil {
		e.t.Fatal(err)
	}
	return qs
}

// addConcepts inserts concepts titled A, B, C… with the given self-ratings.
func (e *assessEnv) addConcepts(id uuid.UUID, ratings ...string) []uuid.UUID {
	e.t.Helper()
	ids := make([]uuid.UUID, len(ratings))
	for i, r := range ratings {
		ids[i] = uuid.New()
		err := e.q.InsertAssessmentConcept(context.Background(), sqlc.InsertAssessmentConceptParams{
			ID: ids[i], AssessmentID: id, UserID: e.user, Position: int32(i + 1),
			Title: string(rune('A' + i)), Summary: "خلاصه", PrerequisiteIds: []uuid.UUID{},
		})
		if err != nil {
			e.t.Fatal(err)
		}
		if r != "" {
			e.exec(`UPDATE assessment_concepts SET self_rating = $2 WHERE id = $1`, ids[i], r)
		}
	}
	return ids
}

func job[A river.JobArgs](args A) *river.Job[A] {
	return &river.Job[A]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3}, Args: args}
}

func (e *assessEnv) runMap(id uuid.UUID) error {
	return (&AssessMapWorker{R: e.runner}).Work(context.Background(), job(AssessMapArgs{AssessmentID: id, UserID: e.user}))
}
func (e *assessEnv) runQuestions(id uuid.UUID) error {
	return (&AssessQuestionsWorker{R: e.runner}).Work(context.Background(), job(AssessQuestionsArgs{AssessmentID: id, UserID: e.user}))
}
func (e *assessEnv) runGrade(id uuid.UUID) error {
	return (&AssessGradeWorker{R: e.runner}).Work(context.Background(), job(AssessGradeArgs{AssessmentID: id, UserID: e.user}))
}

// ---------------------------------------------------------------- mapping

const mapReply = `{"concepts":[
 {"key":"c1","title":"QueryClient","summary":"کلاینت اصلی که کش را نگه می‌دارد.","analogy":"","prerequisites":[]},
 {"key":"c2","title":"useQuery","summary":"هوکی برای خواندن داده از سرور.","analogy":"شبیه workspaceهای Turborepo","prerequisites":["c1"]},
 {"key":"c3","title":"useMutation","summary":"هوکی برای تغییر داده در سرور.","analogy":"","prerequisites":["c1","c2"]},
 {"key":"c4","title":"Invalidation","summary":"باطل کردن کش بعد از تغییر.","analogy":"","prerequisites":["c3"]},
 {"key":"c5","title":"Prefetching","summary":"پیش‌بارگذاری داده‌ها.","analogy":"","prerequisites":["c2"]}]}`

func TestAssessMapHappyPath(t *testing.T) {
	e := newAssessEnv(t, mapReply)
	ctx := context.Background()
	if _, err := e.q.UpsertLearnerProfile(ctx, sqlc.UpsertLearnerProfileParams{
		UserID: e.user, StudyHabit: "moderate", PreferredTimes: []string{"night"}, DailyMinutes: 30, Seriousness: "career",
		Structure: "structured", Methods: []string{"reading"}, KnownTopics: []string{"Turborepo", "React"},
	}); err != nil {
		t.Fatal(err)
	}
	src := e.source(t, "text", "TanStack Query docs", "# QueryClient\n\nThe QueryClient holds the cache of every query in the app.")
	if err := (&IngestWorker{Pool: e.runner.Pool, Queries: e.q, Log: discard}).Work(ctx, job(IngestArgs{SourceID: src, UserID: e.user})); err != nil {
		t.Fatal(err)
	}
	id := e.newAssessment("mapping")

	if err := e.runMap(id); err != nil {
		t.Fatal(err)
	}
	a := e.get(id)
	if a.Status != "self_check" || a.Error.Valid || a.FailedStage.Valid {
		t.Fatalf("assessment = %+v", a)
	}
	cs := e.concepts(id)
	if len(cs) != 5 || cs[1].Title != "useQuery" || cs[1].Position != 2 {
		t.Fatalf("concepts = %+v", cs)
	}
	if got := cs[2].PrerequisiteIds; len(got) != 2 || got[0] != cs[0].ID || got[1] != cs[1].ID {
		t.Errorf("c3 prerequisites = %v, want c1 and c2 ids", got)
	}
	if !cs[1].Analogy.Valid || !strings.Contains(cs[1].Analogy.String, "Turborepo") || cs[0].Analogy.Valid {
		t.Errorf("analogies = %+v / %+v", cs[1].Analogy, cs[0].Analogy)
	}
	if cs[0].SelfRating.Valid || cs[0].Mastery.Valid {
		t.Error("rating and mastery must be empty after mapping")
	}

	if len(e.fake.reqs) != 1 || e.fake.tiers[0] != ai.Strong {
		t.Fatalf("calls = %d tiers %v", len(e.fake.reqs), e.fake.tiers)
	}
	r := e.fake.reqs[0]
	if r.JSON == nil || r.JSON.Name != "concept_map" {
		t.Errorf("no JSON schema on the request: %+v", r.JSON)
	}
	for _, want := range []string{"یادگیری TanStack Query", "Turborepo, React", "The QueryClient holds the cache", "TanStack Query docs"} {
		if !strings.Contains(r.User, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if !strings.Contains(r.System, "Persian") {
		t.Error("system prompt must demand Persian")
	}
}

func (e *assessEnv) source(t *testing.T, kind, title, raw string) uuid.UUID {
	t.Helper()
	id, err := e.q.CreateSource(context.Background(), sqlc.CreateSourceParams{
		ProjectID: e.project, UserID: e.user, Kind: kind, Title: title, RawText: pgtype.Text{String: raw, Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAssessMapWithoutSourcesUsesGoalOnly(t *testing.T) {
	e := newAssessEnv(t, mapReply)
	id := e.newAssessment("mapping")
	if err := e.runMap(id); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.fake.reqs[0].User, "Rely on your own knowledge") || strings.Contains(e.fake.reqs[0].User, "Source material (a fair sample") {
		t.Errorf("prompt = %s", e.fake.reqs[0].User)
	}
	// No profile: the analogy cannot be genuine, so it is dropped.
	if cs := e.concepts(id); cs[1].Analogy.Valid {
		t.Errorf("analogy kept without any known topics: %v", cs[1].Analogy)
	}
}

func TestAssessMapRepairsInvalidJSON(t *testing.T) {
	e := newAssessEnv(t, "این یک پاسخ متنی است، نه JSON", "```json\n"+mapReply+"\n```")
	id := e.newAssessment("mapping")
	if err := e.runMap(id); err != nil {
		t.Fatal(err)
	}
	if a := e.get(id); a.Status != "self_check" {
		t.Fatalf("status = %s", a.Status)
	}
	if len(e.fake.reqs) != 2 || !strings.Contains(e.fake.reqs[1].User, "no complete JSON") {
		t.Errorf("repair call missing: %d calls", len(e.fake.reqs))
	}
}

func TestAssessMapNormalisesPrerequisites(t *testing.T) {
	reply := `{"concepts":[
	 {"key":"c1","title":"A","summary":"الف","analogy":"","prerequisites":["c1","ghost","c2"]},
	 {"key":"c2","title":"B","summary":"ب","analogy":"","prerequisites":["c3","c1"]},
	 {"key":"c3","title":"C","summary":"ج","analogy":"","prerequisites":["c1"]}]}`
	e := newAssessEnv(t, reply)
	id := e.newAssessment("mapping")
	if err := e.runMap(id); err != nil {
		t.Fatal(err)
	}
	cs := e.concepts(id)
	if len(cs) != 3 {
		t.Fatalf("concepts = %d", len(cs))
	}
	index := map[uuid.UUID]int{}
	for i, c := range cs {
		index[c.ID] = i
	}
	edges := make([][]int, 3)
	for i, c := range cs {
		for _, p := range c.PrerequisiteIds {
			j, ok := index[p]
			if !ok || j == i {
				t.Fatalf("concept %d has invalid prerequisite %v", i, p)
			}
			edges[i] = append(edges[i], j)
		}
	}
	// Acyclic: repeatedly peel concepts without prerequisites.
	left := map[int]bool{0: true, 1: true, 2: true}
	for len(left) > 0 {
		peeled := false
		for i := range left {
			free := true
			for _, p := range edges[i] {
				if left[p] {
					free = false
				}
			}
			if free {
				delete(left, i)
				peeled = true
				break
			}
		}
		if !peeled {
			t.Fatalf("cycle in stored prerequisites: %v", edges)
		}
	}
}

func TestAssessMapClampsTooManyConcepts(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"concepts":[`)
	for i := 1; i <= 22; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"key":"c%d","title":"T%d","summary":"خلاصه","analogy":"","prerequisites":["c%d"]}`, i, i, i+1)
	}
	b.WriteString(`]}`)
	e := newAssessEnv(t, b.String())
	id := e.newAssessment("mapping")
	if err := e.runMap(id); err != nil {
		t.Fatal(err)
	}
	cs := e.concepts(id)
	if len(cs) != 15 {
		t.Fatalf("concepts = %d, want 15", len(cs))
	}
	known := map[uuid.UUID]bool{}
	for _, c := range cs {
		known[c.ID] = true
	}
	for _, c := range cs {
		for _, p := range c.PrerequisiteIds {
			if !known[p] {
				t.Fatalf("dangling prerequisite %v", p)
			}
		}
	}
}

func TestAssessFailuresAreRecordedNotRetried(t *testing.T) {
	cases := []struct {
		name    string
		replies []any
		want    string
	}{
		{"provider failure", []any{&ai.Failure{Kind: ai.FailInvalidKey, Message: "کلید API نامعتبر است."}}, "کلید API نامعتبر است."},
		{"quota", []any{ai.ErrQuotaExceeded}, "سهمیه"},
		{"not configured", []any{ai.ErrNotConfigured}, "کلیدی تنظیم نشده"},
		{"invalid output after repair", []any{"nope", "still nope"}, "پاسخ قابل‌استفاده"},
		{"semantic failure after repair", []any{`{"concepts":[]}`, `{"concepts":[]}`}, "پاسخ قابل‌استفاده"},
		{"timeout", []any{context.DeadlineExceeded}, "زمان مقرر"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newAssessEnv(t, c.replies...)
			id := e.newAssessment("mapping")
			if err := e.runMap(id); err != nil {
				t.Fatalf("job returned %v; AI failures must complete the job", err)
			}
			a := e.get(id)
			if a.Status != "failed" || a.FailedStage.String != "mapping" || !strings.Contains(a.Error.String, c.want) {
				t.Fatalf("assessment = %+v", a)
			}
			if len(e.concepts(id)) != 0 {
				t.Error("a failed stage must not leave concepts")
			}
		})
	}
}

func TestAssessDatabaseErrorsAreReturnedForRetry(t *testing.T) {
	e := newAssessEnv(t, mapReply)
	id := e.newAssessment("mapping")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the database call fails with a cancelled context
	err := (&AssessMapWorker{R: e.runner}).Work(ctx, job(AssessMapArgs{AssessmentID: id, UserID: e.user}))
	if err == nil {
		t.Fatal("want the infrastructure error returned")
	}
	if a := e.get(id); a.Status != "mapping" {
		t.Errorf("status = %s; an infrastructure error must not fail the assessment", a.Status)
	}
}

func TestAssessStaleJobsAreNoOps(t *testing.T) {
	e := newAssessEnv(t, mapReply)
	// Already past mapping.
	id := e.newAssessment("self_check")
	if err := e.runMap(id); err != nil || len(e.fake.reqs) != 0 {
		t.Fatalf("err=%v calls=%d: a job for an assessment past its stage must do nothing", err, len(e.fake.reqs))
	}
	if err := e.runQuestions(id); err != nil || len(e.fake.reqs) != 0 {
		t.Fatalf("questions on self_check: err=%v calls=%d", err, len(e.fake.reqs))
	}
	if err := e.runGrade(id); err != nil || len(e.fake.reqs) != 0 {
		t.Fatalf("grade on self_check: err=%v calls=%d", err, len(e.fake.reqs))
	}
	// Gone.
	if err := e.runMap(uuid.New()); err != nil {
		t.Fatal(err)
	}
	// Someone else's id.
	other := dbtest.User(t, e.q, "other@example.com")
	mine := e.newAssessmentFor(e.user)
	_ = other
	err := (&AssessMapWorker{R: e.runner}).Work(context.Background(), job(AssessMapArgs{AssessmentID: mine, UserID: other}))
	if err != nil || len(e.fake.reqs) != 0 {
		t.Fatalf("job of another user: err=%v calls=%d", err, len(e.fake.reqs))
	}
}

func (e *assessEnv) newAssessmentFor(uuid.UUID) uuid.UUID {
	e.t.Helper()
	e.exec(`DELETE FROM assessments WHERE project_id = $1`, e.project)
	return e.newAssessment("mapping")
}

func TestAssessRestartDuringModelCallLeavesNewAssessmentAlone(t *testing.T) {
	e := newAssessEnv(t, mapReply)
	old := e.newAssessment("mapping")
	var fresh uuid.UUID
	e.fake.hook = func(int) {
		// The learner restarts the test while the model is still thinking.
		e.exec(`DELETE FROM assessments WHERE id = $1`, old)
		fresh = e.newAssessment("mapping")
	}
	if err := e.runMap(old); err != nil {
		t.Fatal(err)
	}
	if a := e.get(fresh); a.Status != "mapping" || len(e.concepts(fresh)) != 0 {
		t.Fatalf("the stale job touched the new assessment: %+v", a)
	}
}

// ---------------------------------------------------------------- questions

const questionsReply = `{"questions":[
 {"concept":"c1","kind":"single_choice","prompt":"QueryClient چیست؟","options":["یک کش","یک روتر","یک فرم","یک تست"],"correct_index":0,"rubric":""},
 {"concept":"c2","kind":"short_text","prompt":"تفاوت ` + "`staleTime`" + ` و ` + "`gcTime`" + ` چیست؟","options":[],"correct_index":-1,"rubric":"staleTime تازگی، gcTime نگهداری."},
 {"concept":"c3","kind":"single_choice","prompt":"این سؤال برای مفهومی است که بلد نیست","options":["الف","ب"],"correct_index":1,"rubric":""},
 {"concept":"c1","kind":"single_choice","prompt":"کدام درست است؟","options":["x","y","z"],"correct_index":2,"rubric":""}]}`

func TestAssessQuestionsHappyPath(t *testing.T) {
	e := newAssessEnv(t, questionsReply)
	id := e.newAssessment("questioning")
	cids := e.addConcepts(id, "know", "some", "none")

	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	if a := e.get(id); a.Status != "answering" {
		t.Fatalf("status = %s", a.Status)
	}
	qs := e.questions(id)
	if len(qs) != 3 {
		t.Fatalf("questions = %d; the one about the concept rated none must be dropped", len(qs))
	}
	for i, q := range qs {
		if int(q.Position) != i+1 {
			t.Errorf("position %d = %d", i, q.Position)
		}
		if q.ConceptID == cids[2] {
			t.Error("a question about a none-rated concept was stored")
		}
	}
	if q := qs[0]; q.Kind != "single_choice" || len(q.Options) != 4 || q.Options[q.CorrectIndex.Int32] != "یک کش" {
		t.Errorf("q1 = %+v", q)
	}
	if q := qs[1]; q.Kind != "short_text" || len(q.Options) != 0 || q.CorrectIndex.Valid || !strings.Contains(q.Rubric.String, "staleTime") {
		t.Errorf("q2 = %+v", q)
	}
	if q := qs[2]; q.Options[q.CorrectIndex.Int32] != "z" {
		t.Errorf("q3 = %+v", q)
	}
	r := e.fake.reqs[0]
	if r.JSON == nil || r.JSON.Name != "assessment_questions" || !strings.Contains(r.User, "self-rating: know") || !strings.Contains(r.User, "self-rating: none") {
		t.Errorf("request = %+v", r)
	}
}

func TestAssessQuestionsRepairsBadIndex(t *testing.T) {
	bad := strings.Replace(questionsReply, `"correct_index":0,"rubric":""},`, `"correct_index":9,"rubric":""},`, 1)
	e := newAssessEnv(t, bad, questionsReply)
	id := e.newAssessment("questioning")
	e.addConcepts(id, "know", "some", "none")
	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	if a := e.get(id); a.Status != "answering" || len(e.fake.reqs) != 2 {
		t.Fatalf("status = %s calls = %d", a.Status, len(e.fake.reqs))
	}
	if !strings.Contains(e.fake.reqs[1].User, "correct_index must be between") {
		t.Error("the repair prompt must say what was wrong")
	}
}

func TestAssessQuestionsIndexStillBadFails(t *testing.T) {
	bad := strings.Replace(questionsReply, `"correct_index":0,"rubric":""},`, `"correct_index":9,"rubric":""},`, 1)
	e := newAssessEnv(t, bad, bad)
	id := e.newAssessment("questioning")
	e.addConcepts(id, "know", "some", "none")
	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	if a := e.get(id); a.Status != "failed" || a.FailedStage.String != "questioning" || len(e.questions(id)) != 0 {
		t.Fatalf("assessment = %+v", a)
	}
}

func TestAssessQuestionsClampsCount(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"questions":[`)
	for i := 0; i < 20; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"concept":"c%d","kind":"single_choice","prompt":"p%d","options":["a","b"],"correct_index":1,"rubric":""}`, i%2+1, i)
	}
	b.WriteString(`]}`)
	e := newAssessEnv(t, b.String())
	id := e.newAssessment("questioning")
	e.addConcepts(id, "know", "some")
	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	if n := len(e.questions(id)); n != 12 {
		t.Fatalf("questions = %d, want 12", n)
	}
}

func TestAssessQuestionsAllNoneAsksFewBasicOnes(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"questions":[`)
	for i := 0; i < 8; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"concept":"c%d","kind":"single_choice","prompt":"p%d","options":["a","b"],"correct_index":0,"rubric":""}`, i%2+1, i)
	}
	b.WriteString(`]}`)
	e := newAssessEnv(t, b.String())
	id := e.newAssessment("questioning")
	e.addConcepts(id, "none", "none")
	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	if n := len(e.questions(id)); n != 3 {
		t.Fatalf("questions = %d, want 3", n)
	}
	if !strings.Contains(e.fake.reqs[0].User, "rated EVERY concept") {
		t.Error("prompt must tell the model everything is rated none")
	}
}

func TestAssessQuestionsAIFailure(t *testing.T) {
	e := newAssessEnv(t, &ai.Failure{Kind: ai.FailRateLimited, Message: "محدودیت نرخ"})
	id := e.newAssessment("questioning")
	e.addConcepts(id, "know", "some", "none")
	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	a := e.get(id)
	if a.Status != "failed" || a.FailedStage.String != "questioning" || a.Error.String != "محدودیت نرخ" {
		t.Fatalf("assessment = %+v", a)
	}
	// Retry puts it back and a second run succeeds, keeping the ratings.
	e.fake.replies = append(e.fake.replies, questionsReply)
	if st, err := e.q.RetryAssessment(context.Background(), sqlc.RetryAssessmentParams{ID: id, UserID: e.user}); err != nil || st != "questioning" {
		t.Fatalf("retry: %v %v", st, err)
	}
	if err := e.runQuestions(id); err != nil {
		t.Fatal(err)
	}
	if a := e.get(id); a.Status != "answering" || a.Error.Valid || a.FailedStage.Valid {
		t.Fatalf("after retry = %+v", a)
	}
}

// ---------------------------------------------------------------- grading

type gradeFixture struct {
	id       uuid.UUID
	concepts []uuid.UUID
	qids     []uuid.UUID
}

// setupGrading builds: c1 (know), c2 (none, no questions), c3 (some); 4 questions.
//
//	q1 c1 single_choice correct 1, learner chose 1 (right)
//	q2 c1 short_text, answered
//	q3 c3 single_choice correct 0, learner chose 2 (wrong)
//	q4 c3 short_text, "don't know"
func (e *assessEnv) setupGrading() gradeFixture {
	e.t.Helper()
	id := e.newAssessment("grading")
	cids := e.addConcepts(id, "know", "none", "some")
	f := gradeFixture{id: id, concepts: cids}
	add := func(pos int, concept uuid.UUID, kind string, opts []string, correct *int32, rubric string, answer string) {
		qid := uuid.New()
		arg := sqlc.InsertAssessmentQuestionParams{
			ID: qid, AssessmentID: id, ConceptID: concept, UserID: e.user, Position: int32(pos), Kind: kind,
			Prompt: fmt.Sprintf("سؤال %d", pos), Options: opts, Rubric: pgtype.Text{String: rubric, Valid: rubric != ""},
		}
		if correct != nil {
			arg.CorrectIndex = pgtype.Int4{Int32: *correct, Valid: true}
		}
		if err := e.q.InsertAssessmentQuestion(context.Background(), arg); err != nil {
			e.t.Fatal(err)
		}
		e.exec(`UPDATE assessment_questions SET answer = $2::jsonb WHERE id = $1`, qid, answer)
		f.qids = append(f.qids, qid)
	}
	one, zero := int32(1), int32(0)
	add(1, cids[0], "single_choice", []string{"a", "b", "c"}, &one, "", `{"choiceIndex":1,"text":null,"dontKnow":false}`)
	add(2, cids[0], "short_text", []string{}, nil, "باید X را بگوید", `{"choiceIndex":null,"text":"پاسخ من","dontKnow":false}`)
	add(3, cids[2], "single_choice", []string{"a", "b", "c"}, &zero, "", `{"choiceIndex":2,"text":null,"dontKnow":false}`)
	add(4, cids[2], "short_text", []string{}, nil, "باید Y را بگوید", `{"choiceIndex":null,"text":null,"dontKnow":true}`)
	return f
}

const gradeReply = `{"questions":[
 {"n":1,"score":0,"feedback":"درست بود."},
 {"n":2,"score":0.5,"feedback":"نیمی از پاسخ درست بود."},
 {"n":3,"score":1,"feedback":"گزینه‌ی الف درست بود."},
 {"n":4,"score":0.8,"feedback":"پاسخ درست این بود."}],
 "concepts":[{"key":"c1","mastery":"partial","note":"یکی درست، یکی نیمه."},{"key":"c3","mastery":"solid","note":"خوب"}],
 "result":{"level":"beginner","summary":"## خلاصه\n\nشروع خوبی دارید.","strengths":["QueryClient"],"gaps":["useMutation"],"start_concept":"c2"}}`

func TestAssessGradeHappyPath(t *testing.T) {
	e := newAssessEnv(t, gradeReply)
	f := e.setupGrading()
	if err := e.runGrade(f.id); err != nil {
		t.Fatal(err)
	}
	a := e.get(f.id)
	if a.Status != "completed" || a.Error.Valid {
		t.Fatalf("assessment = %+v", a)
	}
	var res struct {
		Level          string
		Summary        string
		Strengths      []string
		Gaps           []string
		StartConceptID *uuid.UUID
	}
	if err := json.Unmarshal(a.Result, &res); err != nil {
		t.Fatal(err)
	}
	if res.Level != "beginner" || !strings.Contains(res.Summary, "شروع خوبی") || res.Strengths[0] != "QueryClient" || res.StartConceptID == nil || *res.StartConceptID != f.concepts[1] {
		t.Errorf("result = %+v", res)
	}

	qs := e.questions(f.id)
	wantScore := []float64{1, 0.5, 0, 0} // q1 server-right, q2 model 0.5, q3 server-wrong (model said 1), q4 don't know (model said 0.8)
	for i, q := range qs {
		if !q.Score.Valid || q.Score.Float64 != wantScore[i] || q.Feedback.String == "" {
			t.Errorf("q%d score = %v feedback = %q, want %v", i+1, q.Score, q.Feedback.String, wantScore[i])
		}
	}
	cs := e.concepts(f.id)
	if cs[0].Mastery.String != "partial" || cs[0].MasteryNote.String == "" {
		t.Errorf("c1 = %+v", cs[0])
	}
	if cs[1].Mastery.String != "none" || !cs[1].MasteryNote.Valid {
		t.Errorf("c2 (rated none, no questions) = %+v", cs[1])
	}
	if cs[2].Mastery.String != "weak" {
		t.Errorf("c3 earned nothing yet the model said solid; got %q", cs[2].Mastery.String)
	}

	// The model sees the answers as data and the server's single-choice scores.
	r := e.fake.reqs[0]
	for _, want := range []string{`"server_score": 1`, `"learner_text": "پاسخ من"`, `"learner_said_dont_know": true`, `"correct_index": 1`, "باید X را بگوید"} {
		if !strings.Contains(r.User, want) {
			t.Errorf("grading prompt lacks %q", want)
		}
	}
	if r.JSON == nil || r.JSON.Name != "assessment_grading" {
		t.Error("no JSON schema")
	}
}

func TestAssessGradeRepairsMissingQuestion(t *testing.T) {
	missing := strings.Replace(gradeReply, ` {"n":4,"score":0.8,"feedback":"پاسخ درست این بود."}`, ``, 1)
	missing = strings.Replace(missing, `"feedback":"گزینه‌ی الف درست بود."},`, `"feedback":"گزینه‌ی الف درست بود."}`, 1)
	e := newAssessEnv(t, missing, gradeReply)
	f := e.setupGrading()
	if err := e.runGrade(f.id); err != nil {
		t.Fatal(err)
	}
	if a := e.get(f.id); a.Status != "completed" || len(e.fake.reqs) != 2 {
		t.Fatalf("status = %s calls = %d", a.Status, len(e.fake.reqs))
	}
	if !strings.Contains(e.fake.reqs[1].User, "question 4 is missing") {
		t.Error("the repair prompt must name the missing question")
	}
}

func TestAssessGradeAIFailure(t *testing.T) {
	e := newAssessEnv(t, &ai.Failure{Kind: ai.FailTimeout, Message: "پاسخی در زمان مقرر نرسید؛ دوباره تلاش کنید."})
	f := e.setupGrading()
	if err := e.runGrade(f.id); err != nil {
		t.Fatal(err)
	}
	a := e.get(f.id)
	if a.Status != "failed" || a.FailedStage.String != "grading" || !strings.Contains(a.Error.String, "زمان مقرر") {
		t.Fatalf("assessment = %+v", a)
	}
	for _, q := range e.questions(f.id) {
		if q.Score.Valid {
			t.Error("a failed grading must not leave partial scores")
		}
	}
	if len(e.fake.reqs) != 1 {
		t.Errorf("calls = %d; a provider failure is not repaired", len(e.fake.reqs))
	}
}

func TestAssessGradeStartConceptFallsBackToFirstNotSolid(t *testing.T) {
	reply := strings.Replace(gradeReply, `"start_concept":"c2"`, `"start_concept":"c99"`, 1)
	e := newAssessEnv(t, reply)
	f := e.setupGrading()
	if err := e.runGrade(f.id); err != nil {
		t.Fatal(err)
	}
	var res struct{ StartConceptID *uuid.UUID }
	_ = json.Unmarshal(e.get(f.id).Result, &res)
	if res.StartConceptID == nil || *res.StartConceptID != f.concepts[0] {
		t.Errorf("start = %v", res.StartConceptID)
	}
}
