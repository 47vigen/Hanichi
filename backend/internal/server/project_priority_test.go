package server_test

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestProjectPriorityAndPinningAPI(t *testing.T) {
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	alice, bob := newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("priority-alice@example.com")
	bob.register("priority-bob@example.com")
	const path = "/api/projects"
	request := func(c *client, method, path string, in any, status int) api.Project {
		t.Helper()
		rec, _ := c.json(method, path, in)
		if rec.Code != status {
			t.Fatalf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, status)
		}
		var out api.Project
		if status < 300 {
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	checkFields := func(p api.Project, urgency, importance api.PriorityLevel, pinned bool) {
		t.Helper()
		if p.Urgency != urgency || p.Importance != importance || p.Pinned != pinned {
			t.Fatalf("project priority = %s/%s pinned=%t, want %s/%s pinned=%t", p.Urgency, p.Importance, p.Pinned, urgency, importance, pinned)
		}
	}
	for _, field := range []string{"urgency", "importance"} {
		request(alice, "POST", path, map[string]string{"goal": "invalid", field: "urgent"}, 400)
	}
	first := request(alice, "POST", path, map[string]string{"goal": "First", "urgency": "high", "importance": "low"}, 201)
	second := request(alice, "POST", path, map[string]string{"goal": "Second"}, 201)
	third := request(alice, "POST", path, map[string]string{"goal": "Third", "importance": "high"}, 201)
	request(bob, "POST", path, map[string]string{"goal": "Bob", "urgency": "high", "importance": "high"}, 201)
	checkFields(first, api.PriorityLevelHigh, api.PriorityLevelLow, false)
	checkFields(second, api.PriorityLevelNormal, api.PriorityLevelNormal, false)
	checkFields(third, api.PriorityLevelNormal, api.PriorityLevelHigh, false)

	checkList := func(want ...uuid.UUID) []api.ProjectSummary {
		t.Helper()
		rec, _ := alice.do("GET", path, "", nil)
		var rows []api.ProjectSummary
		if err := json.Unmarshal(rec.Body.Bytes(), &rows); rec.Code != 200 || err != nil {
			t.Fatalf("list = %d %s, decode error %v", rec.Code, rec.Body, err)
		}
		ids := make([]uuid.UUID, len(rows))
		for i, row := range rows {
			ids[i] = row.Id
		}
		if !slices.Equal(ids, want) {
			t.Fatalf("list order = %v, want %v", ids, want)
		}
		return rows
	}
	firstPath, secondPath := path+"/"+first.Id.String(), path+"/"+second.Id.String()
	checkList(third.Id, second.Id, first.Id)
	request(bob, "PATCH", firstPath, map[string]bool{"pinned": true}, 404)
	checkFields(request(alice, "PATCH", firstPath, map[string]bool{"pinned": true}, 200), api.PriorityLevelHigh, api.PriorityLevelLow, true)
	checkFields(request(alice, "PATCH", secondPath, map[string]bool{"pinned": true}, 200), api.PriorityLevelNormal, api.PriorityLevelNormal, true)
	for _, field := range []string{"urgency", "importance"} {
		request(alice, "PATCH", firstPath, map[string]string{field: "urgent"}, 400)
	}
	checkFields(request(alice, "PATCH", firstPath, map[string]any{
		"pinned": true, "urgency": "low", "importance": "high",
	}, 200), api.PriorityLevelLow, api.PriorityLevelHigh, true)
	checkFields(request(alice, "PATCH", firstPath, map[string]string{"title": "Renamed"}, 200), api.PriorityLevelLow, api.PriorityLevelHigh, true)
	checkFields(request(alice, "GET", firstPath, nil, 200), api.PriorityLevelLow, api.PriorityLevelHigh, true)
	rows := checkList(first.Id, second.Id, third.Id)
	if !rows[0].Pinned || rows[0].Urgency != api.PriorityLevelLow || rows[0].Importance != api.PriorityLevelHigh || !rows[1].Pinned || rows[2].Pinned {
		t.Fatalf("list priorities and pins = %+v", rows)
	}

	checkFields(request(alice, "PATCH", firstPath, map[string]bool{"pinned": false}, 200), api.PriorityLevelLow, api.PriorityLevelHigh, false)
	checkList(second.Id, third.Id, first.Id)
	request(alice, "PATCH", firstPath, map[string]bool{"pinned": true}, 200)
	checkList(second.Id, first.Id, third.Id)
}
