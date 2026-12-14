package teams

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

func (e groupEnv) namedGroup(t *testing.T, owner uuid.UUID, name, description string, access api.GroupAccess, project string) api.Team {
	t.Helper()
	team, err := e.svc.Create(e.ctx, owner, api.TeamCreate{Name: name, Description: &description, Access: &access})
	if err != nil {
		t.Fatal(err)
	}
	if project != "" {
		if _, err := e.svc.AddProject(e.ctx, team.Id, owner, e.project(t, owner, project)); err != nil {
			t.Fatal(err)
		}
	}
	return team
}

func (e groupEnv) similar(t *testing.T, viewer uuid.UUID, goal string) []api.SimilarGroup {
	t.Helper()
	out, err := e.svc.SimilarGroups(e.ctx, viewer, api.FindSimilarGroupsParams{Goal: &goal})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func ids(items []api.SimilarGroup) []uuid.UUID {
	out := make([]uuid.UUID, len(items))
	for i, item := range items {
		out[i] = item.Group.Id
	}
	return out
}

func TestSimilarGroupsMatchesRelevantAndIgnoresUnrelated(t *testing.T) {
	e := newGroupEnv(t)
	owner := e.user(t, "owner@example.com")
	viewer := e.user(t, "viewer@example.com")
	react := e.namedGroup(t, owner, "یادگیری React", "تمرین هوک‌ها", api.Public, "مسیر React مقدماتی")
	e.namedGroup(t, owner, "ریاضی دبیرستان", "حسابان و هندسه", api.Public, "")

	for _, goal := range []string{"React", "react hooks", "https://react.dev/learn", "می‌خوام React یاد بگیرم"} {
		got := e.similar(t, viewer, goal)
		if len(got) == 0 || got[0].Group.Id != react.Id {
			t.Fatalf("goal %q: want the React group first, got %v", goal, ids(got))
		}
		if got[0].Score < 0.5 || got[0].Score > 1 {
			t.Fatalf("goal %q: score %v out of range", goal, got[0].Score)
		}
	}
	if got := e.similar(t, viewer, "آشپزی"); len(got) != 0 {
		t.Fatalf("unrelated goal returned %d groups", len(got))
	}
	if got := e.similar(t, viewer, "  "); len(got) != 0 {
		t.Fatalf("blank goal returned %d groups", len(got))
	}
	got := e.similar(t, viewer, "مسیر React مقدماتی")
	if len(got) == 0 || got[0].MatchedProject == nil || got[0].MatchedProject.Title != "مسیر React مقدماتی" {
		t.Fatalf("want matched project, got %+v", got)
	}
}

func TestSimilarGroupsNormalisesPersianVariants(t *testing.T) {
	e := newGroupEnv(t)
	owner := e.user(t, "owner@example.com")
	viewer := e.user(t, "viewer@example.com")
	// Stored with Arabic yeh/kaf and ZWNJ; searched with the Persian forms, and the other way round.
	arabic := e.namedGroup(t, owner, "كتابخواني حرفه‌اي", "", api.Public, "")
	persian := e.namedGroup(t, owner, "طراحی سیستم", "", api.Public, "")
	if got := e.similar(t, viewer, "کتابخوانی حرفه‌ای"); len(got) == 0 || got[0].Group.Id != arabic.Id {
		t.Fatalf("persian query should find the arabic-letter group, got %v", ids(got))
	}
	if got := e.similar(t, viewer, "طراحي سيستم"); len(got) == 0 || got[0].Group.Id != persian.Id {
		t.Fatalf("arabic query should find the persian group, got %v", ids(got))
	}
}

func TestSimilarGroupsPrivacy(t *testing.T) {
	e := newGroupEnv(t)
	owner := e.user(t, "owner@example.com")
	outsider := e.user(t, "outsider@example.com")
	secret := e.namedGroup(t, owner, "Kubernetes Lab", "توضیح محرمانه", api.Private, "Rust Internals Course")

	got := e.similar(t, outsider, "Kubernetes")
	if len(got) != 1 || got[0].Group.Id != secret.Id {
		t.Fatalf("want the private group by name, got %v", ids(got))
	}
	if got[0].Group.Description != nil || got[0].Group.Projects != nil || got[0].MatchedProject != nil {
		t.Fatalf("private group leaks: %+v", got[0])
	}
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), "محرمانه") || strings.Contains(string(raw), "Rust") {
		t.Fatalf("response leaks private data: %s", raw)
	}
	// A project title or description of a private group never makes it match for an outsider.
	if got := e.similar(t, outsider, "Rust Internals Course"); len(got) != 0 {
		t.Fatalf("private project title matched for an outsider: %v", ids(got))
	}
	if got := e.similar(t, outsider, "توضیح محرمانه"); len(got) != 0 {
		t.Fatalf("private description matched for an outsider: %v", ids(got))
	}
	// Members see their own group's projects and description.
	got = e.similar(t, owner, "Rust Internals Course")
	if len(got) != 1 || got[0].MatchedProject == nil || got[0].Group.MyStatus != api.GroupMemberStatusJoined {
		t.Fatalf("member should match through the project, got %+v", got)
	}
}

func TestSimilarGroupsLimitAndValidation(t *testing.T) {
	e := newGroupEnv(t)
	owner := e.user(t, "owner@example.com")
	for _, n := range []string{"Go A", "Go B", "Go C"} {
		e.namedGroup(t, owner, "Golang "+n, "", api.Public, "")
	}
	goal, limit := "Golang", 2
	out, err := e.svc.SimilarGroups(e.ctx, owner, api.FindSimilarGroupsParams{Goal: &goal, Limit: &limit})
	if err != nil || len(out) != 2 {
		t.Fatalf("limit: %d groups, err %v", len(out), err)
	}
	bad := 0
	if _, err := e.svc.SimilarGroups(e.ctx, owner, api.FindSimilarGroupsParams{Goal: &goal, Limit: &bad}); err == nil {
		t.Fatal("limit 0 must fail")
	}
	long := strings.Repeat("x", 1001)
	if _, err := e.svc.SimilarGroups(e.ctx, owner, api.FindSimilarGroupsParams{Goal: &long}); err == nil {
		t.Fatal("too long goal must fail")
	}
}
