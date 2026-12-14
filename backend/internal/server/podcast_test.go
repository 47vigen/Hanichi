package server_test

import (
	"context"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestPodcastAPI(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	store := filestore.Store{Dir: t.TempDir()}
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		UploadDir:   store.Dir,
		SessionTTL:  time.Hour,
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	owner := newClient(t, srv.Handler)
	other := newClient(t, srv.Handler)
	anon := newClient(t, srv.Handler)
	owner.register("podcast-owner@example.com")
	other.register("podcast-other@example.com")
	user, err := sqlc.New(pool).GetUserByEmail(ctx, "podcast-owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	check := func(c *client, method, path string, body any, status int) map[string]any {
		t.Helper()
		var rec *httptest.ResponseRecorder
		var result map[string]any
		if body == nil {
			rec, result = c.do(method, path, "", nil)
		} else {
			rec, result = c.json(method, path, body)
		}
		if rec.Code != status {
			t.Fatalf("%s %s: got %d %s, want %d", method, path, rec.Code, rec.Body, status)
		}
		return result
	}
	check(anon, http.MethodGet, "/api/settings/voice", nil, http.StatusUnauthorized)
	defaults := check(owner, http.MethodGet, "/api/settings/voice", nil, http.StatusOK)
	if defaults["provider"] != "piper" || defaults["hasKey"] != false || defaults["available"] != false {
		t.Fatalf("voice settings defaults = %v", defaults)
	}
	rejected := check(owner, http.MethodPut, "/api/settings/voice", map[string]string{
		"provider": "openai_compatible", "hostVoice": "alloy", "guestVoice": "echo",
		"baseUrl": "https://127.0.0.1", "model": "tts-1", "apiKey": "write-only-placeholder",
	}, http.StatusBadRequest)
	if rejected["code"] != "invalid_voice_settings" {
		t.Fatalf("private provider validation response = %v", rejected)
	}

	insert := func(sql string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := pool.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	project := insert("INSERT INTO projects (user_id, title, goal) VALUES ($1, 'پروژه', 'هدف')", user.ID)
	plan := insert("INSERT INTO plans (project_id, user_id, status) VALUES ($1, $2, 'ready')", project, user.ID)
	step := insert("INSERT INTO plan_steps (plan_id, user_id, position, title, summary) VALUES ($1, $2, 1, 'قدم', 'خلاصه')", plan, user.ID)
	if err := sqlc.New(pool).SetMCPMode(ctx, sqlc.SetMCPModeParams{UserID: user.ID, Mode: "server"}); err != nil {
		t.Fatal(err)
	}
	stepPath := "/api/steps/" + step.String() + "/podcast"
	check(other, http.MethodGet, stepPath, nil, http.StatusNotFound)
	if idle := check(owner, http.MethodGet, stepPath, nil, http.StatusOK); idle["status"] != "idle" {
		t.Fatalf("step with no podcast = %v", idle)
	}
	if out := check(owner, http.MethodPost, stepPath, nil, http.StatusConflict); out["code"] != "ai_not_configured" {
		t.Fatalf("podcast with no medium tier = %v", out)
	}
	const sample = "ID3 test podcast bytes"
	path, err := store.SaveMP3(user.ID, strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	id := insert(`INSERT INTO step_podcasts (step_id, user_id, status, progress, title, duration_sec, audio_path)
		VALUES ($1, $2, 'ready', 100, 'پادکست', 12, $3)`, step, user.ID, path)
	audioURL := "/api/podcasts/" + id.String() + "/audio"
	if ready := check(owner, http.MethodGet, stepPath, nil, http.StatusOK); ready["audioUrl"] != audioURL {
		t.Fatalf("ready podcast response = %v", ready)
	}
	check(anon, http.MethodGet, audioURL, nil, http.StatusUnauthorized)
	check(other, http.MethodGet, audioURL, nil, http.StatusNotFound)

	req := httptest.NewRequest(http.MethodGet, audioURL, nil)
	req.AddCookie(owner.cookie)
	req.Header.Set("Range", "bytes=4-7")
	res := httptest.NewRecorder()
	srv.Handler.ServeHTTP(res, req)
	if res.Code != http.StatusPartialContent || res.Header().Get("Content-Range") != "bytes 4-7/22" ||
		res.Header().Get("Content-Type") != "audio/mpeg" || res.Header().Get("Cache-Control") != "private" ||
		res.Body.String() != "test" {
		t.Fatalf("audio range = %d %v %q", res.Code, res.Header(), res.Body)
	}

	check(owner, http.MethodPost, "/api/activity/heartbeat", map[string]any{
		"kind": "listen", "seconds": 17, "projectId": project.String(),
	}, http.StatusNoContent)
	var kind string
	var active int
	if err := pool.QueryRow(ctx, "SELECT kind, active_seconds FROM study_sessions WHERE user_id = $1", user.ID).Scan(&kind, &active); err != nil {
		t.Fatal(err)
	}
	if kind != "listen" || active != 17 {
		t.Fatalf("listening heartbeat credited %d seconds to %s", active, kind)
	}
	if err := pool.QueryRow(ctx, "SELECT active_seconds FROM activity_days WHERE user_id = $1 AND project_id = $2", user.ID, project).Scan(&active); err != nil || active != 17 {
		t.Fatalf("listening heartbeat credited %d seconds to daily study: %v", active, err)
	}
}
