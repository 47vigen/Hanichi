package teams

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

type groupEnv struct {
	ctx  context.Context
	pool *pgxpool.Pool
	q    *sqlc.Queries
	svc  *Service
}

func newGroupEnv(t *testing.T) groupEnv {
	pool := dbtest.New(t)
	return groupEnv{ctx: context.Background(), pool: pool, q: sqlc.New(pool), svc: NewService(pool, nil, "")}
}

func (e groupEnv) user(t *testing.T, email string) uuid.UUID { return dbtest.User(t, e.q, email) }

func (e groupEnv) share(t *testing.T, id uuid.UUID, handle string) {
	t.Helper()
	if _, err := e.pool.Exec(e.ctx, `UPDATE users SET handle = $2, profile_shared = true WHERE id = $1`, id, handle); err != nil {
		t.Fatal(err)
	}
}

// project seeds a project with a ready plan, one step, one task and one document.
func (e groupEnv) project(t *testing.T, owner uuid.UUID, title string) uuid.UUID {
	t.Helper()
	var project, plan, step, source, doc uuid.UUID
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(e.pool.QueryRow(e.ctx, `INSERT INTO projects (user_id, title, goal, status) VALUES ($1,$2,'goal','planned') RETURNING id`, owner, title).Scan(&project))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO plans (project_id, user_id, status) VALUES ($1,$2,'ready') RETURNING id`, project, owner).Scan(&plan))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1,$2,0,'step','sum') RETURNING id`, plan, owner).Scan(&step))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO sources (project_id, user_id, kind, title, raw_text, status) VALUES ($1,$2,'text','src','x','ready') RETURNING id`, project, owner).Scan(&source))
	must(e.pool.QueryRow(e.ctx, `INSERT INTO documents (source_id, project_id, user_id, title, position, content, char_count) VALUES ($1,$2,$3,'doc',0,'hello',5) RETURNING id`, source, project, owner).Scan(&doc))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO plan_tasks (step_id, plan_id, user_id, position, kind, title, minutes, document_id) VALUES ($1,$2,$3,0,'read','task',5,$4)`, step, plan, owner, doc)
	must(err)
	return project
}

func (e groupEnv) group(t *testing.T, owner uuid.UUID, name string, access api.GroupAccess, withProject bool) api.Team {
	t.Helper()
	desc := "توضیح محرمانه " + name
	team, err := e.svc.Create(e.ctx, owner, api.TeamCreate{Name: name, Description: &desc, Access: &access})
	if err != nil {
		t.Fatal(err)
	}
	if withProject {
		if _, err := e.svc.AddProject(e.ctx, team.Id, owner, e.project(t, owner, "پروژه "+name)); err != nil {
			t.Fatal(err)
		}
	}
	return team
}

func (e groupEnv) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(e.ctx, query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func teamErr(t *testing.T, err error, status int) {
	t.Helper()
	var te *teamError
	if !errors.As(err, &te) || te.status != status {
		t.Fatalf("want teamError %d, got %v", status, err)
	}
}

func TestExplorePrivacyAndSearch(t *testing.T) {
	e := newGroupEnv(t)
	owner := e.user(t, "owner@example.com")
	hidden := e.user(t, "hidden@example.com")
	viewer := e.user(t, "viewer@example.com")
	e.share(t, owner, "sharedowner")
	pub := e.group(t, owner, "Public Alpha", api.Public, true)
	priv := e.group(t, hidden, "Secret Beta", api.Private, true)

	page, err := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("items %d err %v", len(page.Items), err)
	}
	raw, _ := json.Marshal(page)
	for _, banned := range []string{"@example.com", hidden.String(), owner.String(), "محرمانه Secret"} {
		if strings.Contains(string(raw), banned) {
			t.Fatalf("response leaks %q: %s", banned, raw)
		}
	}
	for _, c := range page.Items {
		switch c.Id {
		case pub.Id:
			if c.Description == nil || c.Projects == nil || len(*c.Projects) != 1 || c.Owner == nil || *c.Owner.Handle != "sharedowner" {
				t.Fatalf("public card: %+v", c)
			}
		case priv.Id:
			if c.Description != nil || c.Projects != nil || c.Owner != nil || c.MyStatus != api.GroupMemberStatusNone {
				t.Fatalf("private card leaks: %+v", c)
			}
		}
	}
	// search: code (case-insensitive), name, handle, private description not searched
	for _, tc := range []struct {
		q    string
		want uuid.UUID
		n    int
	}{
		{strings.ToLower(priv.Code), priv.Id, 1},
		{"alpha", pub.Id, 1},
		{"@SharedOwner", pub.Id, 1},
		{"@nobody", uuid.Nil, 0},
		{"محرمانه Secret", uuid.Nil, 0},
		{"محرمانه Public", pub.Id, 1},
	} {
		q := tc.q
		got, err := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{Q: &q})
		if err != nil || len(got.Items) != tc.n || (tc.n == 1 && got.Items[0].Id != tc.want) {
			t.Fatalf("q=%q: %d items err %v", tc.q, len(got.Items), err)
		}
	}
	// a handle that is not shared must not match
	e.share(t, hidden, "hiddenone")
	if _, err := e.pool.Exec(e.ctx, `UPDATE users SET profile_shared = false WHERE id = $1`, hidden); err != nil {
		t.Fatal(err)
	}
	q := "@hiddenone"
	if got, _ := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{Q: &q}); len(got.Items) != 0 {
		t.Fatalf("unshared handle matched")
	}
	// pagination + filters
	limit := 1
	first, err := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{Limit: &limit})
	if err != nil || len(first.Items) != 1 || first.NextCursor == nil {
		t.Fatalf("page1 %+v %v", first, err)
	}
	second, err := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{Limit: &limit, Cursor: first.NextCursor})
	if err != nil || len(second.Items) != 1 || second.NextCursor != nil || second.Items[0].Id == first.Items[0].Id {
		t.Fatalf("page2 %+v %v", second, err)
	}
	access := api.Public
	if got, _ := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{Access: &access}); len(got.Items) != 1 {
		t.Fatalf("access filter")
	}
	bad := "!!"
	if _, err := e.svc.Explore(e.ctx, viewer, api.ExploreGroupsParams{Cursor: &bad}); err == nil {
		t.Fatal("bad cursor accepted")
	}
	cats, err := e.svc.GroupCategories(e.ctx)
	if err != nil || len(cats) != 9 {
		t.Fatalf("categories %v %v", cats, err)
	}
}

func TestJoinPublicAndPrivate(t *testing.T) {
	e := newGroupEnv(t)
	owner, user := e.user(t, "o@example.com"), e.user(t, "u@example.com")
	pub := e.group(t, owner, "Pub", api.Public, true)
	priv := e.group(t, owner, "Priv", api.Private, false)

	_, err := e.svc.JoinGroup(e.ctx, priv.Id, user)
	teamErr(t, err, 409)
	team, err := e.svc.JoinGroup(e.ctx, pub.Id, user)
	if err != nil || team.MyRole != api.Member {
		t.Fatalf("join: %+v %v", team, err)
	}
	if n := e.count(t, `SELECT count(*) FROM team_project_copies WHERE team_id=$1 AND user_id=$2`, pub.Id, user); n != 1 {
		t.Fatalf("copies %d", n)
	}
	_, err = e.svc.JoinGroup(e.ctx, pub.Id, user)
	teamErr(t, err, 409)
	_, err = e.svc.RequestToJoinGroup(e.ctx, pub.Id, user, api.JoinRequestCreate{})
	teamErr(t, err, 409)
}

func TestJoinRequestFlow(t *testing.T) {
	e := newGroupEnv(t)
	owner, a, b, c := e.user(t, "o@example.com"), e.user(t, "a@example.com"), e.user(t, "b@example.com"), e.user(t, "c@example.com")
	g := e.group(t, owner, "Priv", api.Private, true)
	msg := "سلام"

	req, err := e.svc.RequestToJoinGroup(e.ctx, g.Id, a, api.JoinRequestCreate{Message: &msg})
	if err != nil || req.Status != api.JoinRequestStatusPending {
		t.Fatalf("%+v %v", req, err)
	}
	_, err = e.svc.RequestToJoinGroup(e.ctx, g.Id, a, api.JoinRequestCreate{})
	teamErr(t, err, 409)
	if _, err := e.svc.TeamJoinRequests(e.ctx, g.Id, a); err == nil {
		t.Fatal("non-manager listed requests")
	}
	list, err := e.svc.TeamJoinRequests(e.ctx, g.Id, owner)
	if err != nil || len(list) != 1 || list[0].User.UserId != a {
		t.Fatalf("%+v %v", list, err)
	}
	card, _ := e.svc.Group(e.ctx, g.Id, a)
	if card.MyStatus != api.GroupMemberStatusRequested || card.MyRequestId == nil {
		t.Fatalf("status %+v", card)
	}
	// approve copies projects exactly once
	if _, err := e.svc.DecideJoinRequest(e.ctx, g.Id, a, req.Id, api.JoinRequestStatusApproved); err == nil {
		t.Fatal("requester approved own request")
	}
	if _, err := e.svc.DecideJoinRequest(e.ctx, g.Id, owner, req.Id, api.JoinRequestStatusApproved); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM team_project_copies WHERE team_id=$1 AND user_id=$2`, g.Id, a); n != 1 {
		t.Fatalf("copies %d", n)
	}
	_, err = e.svc.DecideJoinRequest(e.ctx, g.Id, owner, req.Id, api.JoinRequestStatusApproved)
	teamErr(t, err, 409)
	// reject
	r2, err := e.svc.RequestToJoinGroup(e.ctx, g.Id, b, api.JoinRequestCreate{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := e.svc.DecideJoinRequest(e.ctx, g.Id, owner, r2.Id, api.JoinRequestStatusRejected)
	if err != nil || out.Status != api.JoinRequestStatusRejected {
		t.Fatalf("%+v %v", out, err)
	}
	if n := e.count(t, `SELECT count(*) FROM team_members WHERE team_id=$1 AND user_id=$2`, g.Id, b); n != 0 {
		t.Fatal("rejected user became member")
	}
	// cancel; others cannot cancel
	r3, err := e.svc.RequestToJoinGroup(e.ctx, g.Id, c, api.JoinRequestCreate{})
	if err != nil {
		t.Fatal(err)
	}
	teamErr(t, e.svc.CancelJoinRequest(e.ctx, r3.Id, b), 404)
	if err := e.svc.CancelJoinRequest(e.ctx, r3.Id, c); err != nil {
		t.Fatal(err)
	}
	mine, err := e.svc.MyJoinRequests(e.ctx, c)
	if err != nil || len(mine) != 1 || mine[0].Status != api.JoinRequestStatusCancelled {
		t.Fatalf("%+v %v", mine, err)
	}
	// can re-request after cancel
	if _, err := e.svc.RequestToJoinGroup(e.ctx, g.Id, c, api.JoinRequestCreate{}); err != nil {
		t.Fatal(err)
	}
}

func TestRequestQuota(t *testing.T) {
	e := newGroupEnv(t)
	owner, user := e.user(t, "o@example.com"), e.user(t, "u@example.com")
	var last *api.Team
	for i := range 21 {
		g := e.group(t, owner, "G"+string(rune('A'+i)), api.Private, false)
		last = &g
		_, err := e.svc.RequestToJoinGroup(e.ctx, g.Id, user, api.JoinRequestCreate{})
		if i < 20 && err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		if i == 20 {
			teamErr(t, err, 429)
		}
	}
	_ = last
}

func TestRatings(t *testing.T) {
	e := newGroupEnv(t)
	owner, m1, m2, out := e.user(t, "o@example.com"), e.user(t, "m1@example.com"), e.user(t, "m2@example.com"), e.user(t, "x@example.com")
	g := e.group(t, owner, "Pub", api.Public, false)
	for _, u := range []uuid.UUID{m1, m2} {
		if _, err := e.svc.JoinGroup(e.ctx, g.Id, u); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.svc.RateGroup(e.ctx, g.Id, out, api.GroupRatingInput{Stars: 5})
	teamErr(t, err, 403)
	_, err = e.svc.RateGroup(e.ctx, g.Id, owner, api.GroupRatingInput{Stars: 5})
	teamErr(t, err, 403)
	_, err = e.svc.RateGroup(e.ctx, g.Id, m1, api.GroupRatingInput{Stars: 6})
	teamErr(t, err, 400)
	if _, err := e.svc.RateGroup(e.ctx, g.Id, m1, api.GroupRatingInput{Stars: 5}); err != nil {
		t.Fatal(err)
	}
	cm := "عالی"
	if _, err := e.svc.RateGroup(e.ctx, g.Id, m1, api.GroupRatingInput{Stars: 4, Comment: &cm}); err != nil { // upsert
		t.Fatal(err)
	}
	card, err := e.svc.RateGroup(e.ctx, g.Id, m2, api.GroupRatingInput{Stars: 2})
	if err != nil || card.RatingCount != 2 || card.RatingAvg == nil || *card.RatingAvg != 3 || card.MyRating == nil || *card.MyRating != 2 {
		t.Fatalf("%+v %v", card, err)
	}
	reviews, err := e.svc.GroupRatings(e.ctx, g.Id, out) // public: visible to non-member
	if err != nil || len(reviews) != 2 {
		t.Fatalf("%v %v", reviews, err)
	}
	if err := e.svc.DeleteGroupRating(e.ctx, g.Id, m2); err != nil {
		t.Fatal(err)
	}
	tm, _ := e.svc.Get(e.ctx, g.Id, owner)
	if tm.RatingCount != 1 || *tm.RatingAvg != 4 {
		t.Fatalf("%+v", tm)
	}
	// private ratings hidden from non-members
	p := e.group(t, owner, "Priv", api.Private, false)
	_, err = e.svc.GroupRatings(e.ctx, p.Id, out)
	teamErr(t, err, 403)
}

func TestCloneGroupProject(t *testing.T) {
	e := newGroupEnv(t)
	owner, user := e.user(t, "o@example.com"), e.user(t, "u@example.com")
	pub := e.group(t, owner, "Pub", api.Public, true)
	priv := e.group(t, owner, "Priv", api.Private, true)
	var pubTP, privTP uuid.UUID
	if err := e.pool.QueryRow(e.ctx, `SELECT id FROM team_projects WHERE team_id=$1`, pub.Id).Scan(&pubTP); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(e.ctx, `SELECT id FROM team_projects WHERE team_id=$1`, priv.Id).Scan(&privTP); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.CloneGroupProject(e.ctx, priv.Id, privTP, user)
	teamErr(t, err, 403)
	_, err = e.svc.CloneGroupProject(e.ctx, pub.Id, uuid.New(), user)
	teamErr(t, err, 404)
	_, err = e.svc.CloneGroupProject(e.ctx, pub.Id, privTP, user) // project of another team
	teamErr(t, err, 404)
	res, err := e.svc.CloneGroupProject(e.ctx, pub.Id, pubTP, user)
	if err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM team_project_copies WHERE project_id=$1`, res.ProjectId); n != 0 {
		t.Fatal("clone is linked")
	}
	if n := e.count(t, `SELECT count(*) FROM plan_steps s JOIN plans p ON p.id=s.plan_id WHERE p.project_id=$1 AND s.team_step_id IS NOT NULL`, res.ProjectId); n != 0 {
		t.Fatal("step linked")
	}
	if n := e.count(t, `SELECT count(*) FROM plan_tasks t JOIN plans p ON p.id=t.plan_id WHERE p.project_id=$1 AND t.team_task_id IS NULL AND t.document_id IS NOT NULL`, res.ProjectId); n != 1 {
		t.Fatal("task not copied with document")
	}
	if n := e.count(t, `SELECT count(*) FROM documents WHERE project_id=$1 AND team_document_id IS NULL`, res.ProjectId); n != 1 {
		t.Fatal("document missing or linked")
	}
	if n := e.count(t, `SELECT count(*) FROM projects WHERE id=$1 AND user_id=$2`, res.ProjectId, user); n != 1 {
		t.Fatal("owner wrong")
	}
	// manager edit must not propagate
	if _, err := e.pool.Exec(e.ctx, `UPDATE plan_steps SET title='changed' WHERE id IN (SELECT s.id FROM plan_steps s JOIN plans p ON p.id=s.plan_id JOIN team_projects tp ON tp.source_plan_id=p.id WHERE tp.id=$1)`, pubTP); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM plan_steps s JOIN plans p ON p.id=s.plan_id WHERE p.project_id=$1 AND s.title='step'`, res.ProjectId); n != 1 {
		t.Fatal("edit propagated")
	}
	// members may clone private
	if _, err := e.svc.RequestToJoinGroup(e.ctx, priv.Id, user, api.JoinRequestCreate{}); err != nil {
		t.Fatal(err)
	}
	reqs, _ := e.svc.TeamJoinRequests(e.ctx, priv.Id, owner)
	if _, err := e.svc.DecideJoinRequest(e.ctx, priv.Id, owner, reqs[0].Id, api.JoinRequestStatusApproved); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CloneGroupProject(e.ctx, priv.Id, privTP, user); err != nil {
		t.Fatal(err)
	}
}

func TestConvertProjectToGroup(t *testing.T) {
	e := newGroupEnv(t)
	owner, other := e.user(t, "o@example.com"), e.user(t, "x@example.com")
	project := e.project(t, owner, "p")
	in := api.ProjectToGroupInput{Name: "گروه", Access: api.Public, Category: api.GroupCategoryMath}
	_, err := e.svc.ConvertProjectToGroup(e.ctx, project, other, in)
	teamErr(t, err, 404)
	team, err := e.svc.ConvertProjectToGroup(e.ctx, project, owner, in)
	if err != nil || team.MyRole != api.Owner || team.Access != api.Public || team.Category != api.GroupCategoryMath || len(team.Projects) != 1 {
		t.Fatalf("%+v %v", team, err)
	}
	// plan not ready: nothing created
	var draft uuid.UUID
	if err := e.pool.QueryRow(e.ctx, `INSERT INTO projects (user_id, title, goal) VALUES ($1,'d','g') RETURNING id`, owner).Scan(&draft); err != nil {
		t.Fatal(err)
	}
	before := e.count(t, `SELECT count(*) FROM teams`)
	_, err = e.svc.ConvertProjectToGroup(e.ctx, draft, owner, in)
	teamErr(t, err, 409)
	if e.count(t, `SELECT count(*) FROM teams`) != before {
		t.Fatal("team created despite failure")
	}
}
