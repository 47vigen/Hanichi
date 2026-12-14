package starters

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/teams"
)

type fakeJobs struct{ calls []uuid.UUID }

func (f *fakeJobs) EnqueueStarters(_ context.Context, _ pgx.Tx, a jobs.StartersArgs) error {
	f.calls = append(f.calls, a.UserID)
	return nil
}

type fakeAI struct{ err error }

func (f *fakeAI) Preflight(context.Context, uuid.UUID, ai.Tier) error { return f.err }

type env struct {
	ctx   context.Context
	pool  *pgxpool.Pool
	jobs  *fakeJobs
	ai    *fakeAI
	svc   *Service
	teams *teams.Service
	user  uuid.UUID
}

func newEnv(t *testing.T) *env {
	pool := dbtest.New(t)
	e := &env{ctx: context.Background(), pool: pool, jobs: &fakeJobs{}, ai: &fakeAI{}}
	e.svc = NewService(pool, e.jobs, e.ai)
	e.teams = teams.NewService(pool, nil, "")
	e.user = dbtest.User(t, sqlc.New(pool), "me@example.com")
	return e
}

func (e *env) list(t *testing.T, refresh bool) api.ProjectStarters {
	t.Helper()
	out, err := e.svc.List(e.ctx, e.user, refresh)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sources(items []api.ProjectStarter, source api.ProjectStarterSource) []api.ProjectStarter {
	var out []api.ProjectStarter
	for _, it := range items {
		if it.Source == source {
			out = append(out, it)
		}
	}
	return out
}

func TestStartersDefaultsWithoutAI(t *testing.T) {
	e := newEnv(t)
	e.ai.err = ai.ErrNotConfigured
	out := e.list(t, false)
	if len(sources(out.Items, api.ProjectStarterSourceDefault)) != 5 || len(out.Items) != 5 {
		t.Fatalf("want the 5 defaults, got %+v", out.Items)
	}
	if out.Items[0].Label != "React" || out.Items[0].Goal != "https://react.dev/learn" || out.Items[0].Emoji != "⚛️" {
		t.Fatalf("first default %+v", out.Items[0])
	}
	if *out.Refreshing || *out.CanRefresh || out.GeneratedAt != nil || len(e.jobs.calls) != 0 {
		t.Fatalf("no AI: refreshing %v canRefresh %v jobs %d", *out.Refreshing, *out.CanRefresh, len(e.jobs.calls))
	}
	// Asking for a refresh without AI never enqueues nor spends quota.
	e.list(t, true)
	if len(e.jobs.calls) != 0 {
		t.Fatal("refresh without AI enqueued a job")
	}
}

func TestStartersFirstRequestEnqueuesOnce(t *testing.T) {
	e := newEnv(t)
	out := e.list(t, false)
	if !*out.Refreshing || len(e.jobs.calls) != 1 || len(out.Items) != 5 {
		t.Fatalf("first request: refreshing %v jobs %d items %d", *out.Refreshing, len(e.jobs.calls), len(out.Items))
	}
	out = e.list(t, false)
	if !*out.Refreshing || len(e.jobs.calls) != 1 {
		t.Fatalf("second request must wait for the pending job: jobs %d", len(e.jobs.calls))
	}
}

func TestStartersCachedIdeasAndRefreshQuota(t *testing.T) {
	e := newEnv(t)
	w := NewWorker(e.pool, nil)
	category, reason := api.GroupCategoryLanguage, "چون زبان می‌خوانید."
	ideas := []api.ProjectStarter{{Label: "آلمانی", Emoji: "🇩🇪", Goal: "می‌خوام آلمانی یاد بگیرم", Category: &category, Reason: &reason}}
	if err := w.store(e.ctx, e.user, ideas); err != nil {
		t.Fatal(err)
	}
	out := e.list(t, false)
	if *out.Refreshing || len(e.jobs.calls) != 0 || out.GeneratedAt == nil {
		t.Fatalf("cached: refreshing %v jobs %d", *out.Refreshing, len(e.jobs.calls))
	}
	if len(out.Items) != 1 || out.Items[0].Source != api.ProjectStarterSourcePersonal || out.Items[0].Label != "آلمانی" || *out.Items[0].Reason != reason {
		t.Fatalf("want only the cached personal idea, got %+v", out.Items)
	}
	if !*out.CanRefresh {
		t.Fatal("canRefresh should be true")
	}

	for i := 0; i < dailyRefreshes; i++ {
		out = e.list(t, true)
		if !*out.Refreshing {
			t.Fatalf("refresh %d should start a job", i)
		}
		// The previous ideas stay visible while the new ones are written.
		if len(sources(out.Items, api.ProjectStarterSourcePersonal)) != 1 {
			t.Fatalf("stale personal ideas hidden: %+v", out.Items)
		}
		if err := w.store(e.ctx, e.user, ideas); err != nil { // the job finished
			t.Fatal(err)
		}
	}
	if len(e.jobs.calls) != dailyRefreshes {
		t.Fatalf("jobs %d", len(e.jobs.calls))
	}
	out = e.list(t, false)
	if *out.CanRefresh {
		t.Fatal("canRefresh must be false after the quota is used")
	}
	if _, err := e.svc.List(e.ctx, e.user, true); !errors.Is(err, errQuota) {
		t.Fatalf("want quota error, got %v", err)
	}
}

func TestStartersNextDayRegenerates(t *testing.T) {
	e := newEnv(t)
	if err := NewWorker(e.pool, nil).store(e.ctx, e.user, nil); err != nil {
		t.Fatal(err)
	}
	e.list(t, false)
	if len(e.jobs.calls) != 0 {
		t.Fatal("same day must use the cache even when it is empty")
	}
	e.svc.now = func() time.Time { return time.Now().Add(26 * time.Hour) }
	if out := e.list(t, false); !*out.Refreshing || len(e.jobs.calls) != 1 {
		t.Fatalf("next day must enqueue: jobs %d", len(e.jobs.calls))
	}
}

func TestStartersTrending(t *testing.T) {
	e := newEnv(t)
	e.ai.err = ai.ErrNotConfigured
	q := sqlc.New(e.pool)
	owner := dbtest.User(t, q, "owner@example.com")
	other := dbtest.User(t, q, "other@example.com")
	mkGroup := func(name string, access api.GroupAccess, project string, joiners ...uuid.UUID) api.Team {
		team, err := e.teams.Create(e.ctx, owner, api.TeamCreate{Name: name, Access: &access})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.teams.AddProject(e.ctx, team.Id, owner, seedProject(t, e, owner, project)); err != nil {
			t.Fatal(err)
		}
		for _, u := range joiners {
			if access == api.Private {
				continue // the owner alone; the private group is only here to prove it is never suggested
			}
			if _, err := e.teams.JoinGroup(e.ctx, team.Id, u); err != nil {
				t.Fatal(err)
			}
		}
		return team
	}
	mkGroup("Popular", api.Public, "Popular project", other)
	mkGroup("Quiet", api.Public, "Quiet project")
	mkGroup("Secret", api.Private, "Secret project")
	mine := mkGroup("Mine", api.Public, "My group project")
	if _, err := e.teams.JoinGroup(e.ctx, mine.Id, e.user); err != nil {
		t.Fatal(err)
	}

	items := sources(e.list(t, false).Items, api.ProjectStarterSourceTrending)
	if len(items) != 2 || items[0].Label != "Popular project" || items[1].Label != "Quiet project" {
		t.Fatalf("trending %+v", items)
	}
	first := items[0]
	if first.TeamId == nil || first.TeamProjectId == nil || *first.MemberCount != 2 || first.Goal == "" || first.Category == nil {
		t.Fatalf("trending fields %+v", first)
	}
}

func seedProject(t *testing.T, e *env, owner uuid.UUID, title string) uuid.UUID {
	t.Helper()
	var project, plan, step, source, doc uuid.UUID
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(e.pool.QueryRow(e.ctx, `INSERT INTO projects (user_id, title, goal, status) VALUES ($1,$2,'هدف '||$2,'planned') RETURNING id`, owner, title).Scan(&project))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO plans (project_id, user_id, status) VALUES ($1,$2,'ready') RETURNING id`, project, owner).Scan(&plan))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1,$2,0,'step','sum') RETURNING id`, plan, owner).Scan(&step))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO sources (project_id, user_id, kind, title, raw_text, status) VALUES ($1,$2,'text','src','x','ready') RETURNING id`, project, owner).Scan(&source))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO documents (source_id, project_id, user_id, title, position, content, char_count) VALUES ($1,$2,$3,'doc',0,'hello',5) RETURNING id`, source, project, owner).Scan(&doc))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO plan_tasks (step_id, plan_id, user_id, position, kind, title, minutes, document_id) VALUES ($1,$2,$3,0,'read','task',5,$4)`, step, plan, owner, doc)
	must(err)
	return project
}

type fakeModel struct {
	answers []string
	prompts []ai.Request
}

func (f *fakeModel) Complete(_ context.Context, _ uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
	f.prompts = append(f.prompts, req)
	if tier != ai.Weak {
		return ai.Response{}, errors.New("starters must use the weak tier")
	}
	text := f.answers[0]
	if len(f.answers) > 1 {
		f.answers = f.answers[1:]
	}
	return ai.Response{Text: text}, nil
}

func TestWorkerStoresValidatedIdeas(t *testing.T) {
	e := newEnv(t)
	seedProject(t, e, e.user, "React پیشرفته")
	model := &fakeModel{answers: []string{`{"items":[
		{"label":"React پیشرفته","emoji":"⚛️","goal":"https://react.dev/learn","category":"programming","reason":"تکراری"},
		{"label":"آلمانی","emoji":"🇩🇪","goal":"می‌خوام آلمانی یاد بگیرم","category":"language","reason":"چون به مهاجرت فکر می‌کنید."},
		{"label":"بد","emoji":"x","goal":"g","category":"language","reason":"r"}]}`}}
	w := NewWorker(e.pool, model)
	job := &river.Job[jobs.StartersArgs]{Args: jobs.StartersArgs{UserID: e.user}}
	if err := w.Work(e.ctx, job); err != nil {
		t.Fatal(err)
	}
	out := e.list(t, false)
	personal := sources(out.Items, api.ProjectStarterSourcePersonal)
	if len(personal) != 1 || personal[0].Label != "آلمانی" || *out.Refreshing || len(e.jobs.calls) != 0 {
		t.Fatalf("personal %+v refreshing %v jobs %d", personal, *out.Refreshing, len(e.jobs.calls))
	}
	if len(model.prompts) != 1 || model.prompts[0].JSON == nil {
		t.Fatalf("prompts %d", len(model.prompts))
	}
}

func TestWorkerFailureKeepsDefaults(t *testing.T) {
	e := newEnv(t)
	w := NewWorker(e.pool, &fakeModel{answers: []string{"not json", "still not json"}})
	if err := w.Work(e.ctx, &river.Job[jobs.StartersArgs]{Args: jobs.StartersArgs{UserID: e.user}}); err != nil {
		t.Fatal(err)
	}
	out := e.list(t, false)
	if len(e.jobs.calls) != 0 || *out.Refreshing || len(sources(out.Items, api.ProjectStarterSourceDefault)) != 5 {
		t.Fatalf("failed job must leave the defaults without retrying: %+v", out)
	}
}
