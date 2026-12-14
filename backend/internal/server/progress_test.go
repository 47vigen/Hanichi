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

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/config"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/server"
)

func TestProgressAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	anon := newClient(t, srv.Handler)
	alice := newClient(t, srv.Handler)
	bob := newClient(t, srv.Handler)
	alice.register("progress-alice@example.com")
	bob.register("progress-bob@example.com")
	q := sqlc.New(pool)
	owner, err := q.GetUserByEmail(ctx, "progress-bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	checkHeartbeat := func(c *client, body map[string]any, status int) {
		t.Helper()
		rec, _ := c.json("POST", "/api/activity/heartbeat", body)
		if rec.Code != status {
			t.Errorf("heartbeat(%+v) = %d %s, want %d", body, rec.Code, rec.Body, status)
		}
	}
	insertID := func(query string, args ...any) string {
		t.Helper()
		var id uuid.UUID
		if err := pool.QueryRow(ctx, query+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	project := insertID("INSERT INTO projects (user_id,title,goal) VALUES ($1,'First','Goal')", owner.ID)
	other := insertID("INSERT INTO projects (user_id,title,goal) VALUES ($1,'Second','Goal')", owner.ID)
	source := insertID("INSERT INTO sources (project_id,user_id,kind,title) VALUES ($1,$2,'text','Source')", project, owner.ID)
	doc := insertID(`INSERT INTO documents (project_id,user_id,source_id,title,position,content,char_count)
		VALUES ($1,$2,$3,'Document',0,'text',4)`, project, owner.ID, source)
	plan := insertID("INSERT INTO plans (project_id,user_id) VALUES ($1,$2)", project, owner.ID)
	step := insertID("INSERT INTO plan_steps (plan_id,user_id,position,title,summary) VALUES ($1,$2,1,'Step','Summary')", plan, owner.ID)
	task := insertID(`INSERT INTO plan_tasks (plan_id,step_id,user_id,position,kind,title,minutes)
		VALUES ($1,$2,$3,1,'lesson','Task',10)`, plan, step, owner.ID)
	checkHeartbeat(anon, map[string]any{"kind": "read", "seconds": 2}, 401)
	for _, body := range []map[string]any{
		{"kind": "unknown", "seconds": 2},
		{"kind": "read", "seconds": 0},
		{"kind": "read", "seconds": 61},
		{"kind": "read", "seconds": 1, "tz": "Mars/Olympus"},
		{"kind": "read", "seconds": 1, "tz": ""},
		{"kind": "read", "seconds": 1, "projectId": other, "documentId": doc},
	} {
		checkHeartbeat(bob, body, 400)
	}
	for key, id := range map[string]string{"projectId": project, "documentId": doc, "taskId": task} {
		checkHeartbeat(alice, map[string]any{"kind": "read", "seconds": 60, key: id}, 404)
	}
	checkHeartbeat(bob, map[string]any{"kind": "lesson", "seconds": 1, "taskId": task}, 204)
	checkHeartbeat(bob, map[string]any{"kind": "read", "seconds": 1, "documentId": doc}, 204)
	checkHeartbeat(alice, map[string]any{"kind": "other", "seconds": 1, "projectId": nil}, 204)

	get := func(c *client, query string, status int) api.Progress {
		t.Helper()
		rec, _ := c.do("GET", "/api/progress"+query, "", nil)
		if rec.Code != status {
			t.Fatalf("progress%s = %d %s, want %d", query, rec.Code, rec.Body, status)
		}
		var out api.Progress
		if status == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	get(anon, "", 401)
	get(alice, "?projectId="+project, 404)
	get(alice, "?tz=Mars%2FOlympus", 400)
	get(alice, "?from=2026-03-07&to=2026-03-06", 400)
	get(alice, "?from=2026-01-01&to=2027-02-05", 400)
	if got := get(alice, "?from=2026-01-01&to=2027-02-04", 200); len(got.Days) != 400 {
		t.Errorf("400-day range returned %d days", len(got.Days))
	}
	// Immediate heartbeats via both related IDs belong to the same project.
	var sessions, credit int
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE project_id = $2::text::uuid)::int,
		COALESCE(sum(active_seconds) FILTER (WHERE project_id = $2::text::uuid),0)::int
		FROM study_sessions WHERE user_id = $1`, owner.ID, project).Scan(&sessions, &credit); err != nil {
		t.Fatal(err)
	}
	if sessions != 1 || credit != 2 {
		t.Errorf("derived project = %d sessions and %d seconds, want 1 and 2", sessions, credit)
	}
	if got := get(bob, "?projectId="+project, 200); len(got.Days) != 365 || got.DailyGoalMinutes != 30 ||
		len(got.Projects) != 1 || got.Totals.RangeSeconds != 2 {
		t.Errorf("default progress = %d days, %d minute goal, %d projects, %d seconds",
			len(got.Days), got.DailyGoalMinutes, len(got.Projects), got.Totals.RangeSeconds)
	}
}
