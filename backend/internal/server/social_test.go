package server_test

import (
	"context"
	"encoding/base64"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestSocialProfiles(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	const mine = "/api/me/public-profile"
	const public = "/api/u/alice_7"
	const aliceEmail = "social-alice@example.com"
	const bobEmail = "social-bob@example.com"
	alice, bob, anon := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register(aliceEmail)
	bob.register(bobEmail)

	call := func(c *client, method, path string, body any, status int) map[string]any {
		t.Helper()
		rec, got := c.json(method, path, body)
		if rec.Code != status {
			t.Fatalf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, status)
		}
		if strings.HasPrefix(path, "/api/u/") && rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s missing Cache-Control: no-store", path)
		}
		return got
	}
	call(anon, "GET", mine, nil, http.StatusUnauthorized)
	initial := call(alice, "GET", mine, nil, http.StatusOK)
	if initial["shared"] != false || initial["handle"] != nil || initial["avatarKey"] != nil || initial["displayName"] != "T" {
		t.Fatalf("initial profile: %v", initial)
	}

	input := api.MyPublicProfileInput{DisplayName: "  آلیس  ", Bio: "  سلام\u0000\u0007  ", FeaturedBadges: []string{}}
	input.Shared = true
	call(alice, "PUT", mine, input, http.StatusBadRequest)
	input.Shared = false
	for _, handle := range []string{"a", "foo-bar", "admin", "login", "AlicE_7"} {
		input.Handle = &handle
		out := call(alice, "PUT", mine, input, http.StatusBadRequest)
		if !strings.Contains(out["message"].(string), "معتبر نیست") {
			t.Errorf("invalid handle message: %v", out)
		}
	}
	handle, avatar := "alice_7", "avatar-03"
	input.Handle, input.AvatarKey = &handle, &avatar
	invalidAvatar := "avatar-11"
	badAvatar := input
	badAvatar.AvatarKey = &invalidAvatar
	call(alice, "PUT", mine, badAvatar, http.StatusBadRequest)
	tooLong := input
	tooLong.Bio = strings.Repeat("آ", 161)
	call(alice, "PUT", mine, tooLong, http.StatusBadRequest)

	saved := call(alice, "PUT", mine, input, http.StatusOK)
	if saved["url"] != "/u/alice_7" || saved["bio"] != "سلام" || saved["displayName"] != "آلیس" {
		t.Fatalf("saved profile: %v", saved)
	}
	me := call(alice, "GET", "/api/me", nil, http.StatusOK)
	if me["avatarKey"] != avatar || me["name"] != "آلیس" {
		t.Fatalf("/me did not reflect profile: %v", me)
	}
	call(anon, "GET", public, nil, http.StatusNotFound)

	collision := call(bob, "PUT", mine, input, http.StatusConflict)
	if collision["code"] != "handle_taken" {
		t.Fatalf("duplicate handle: %v", collision)
	}
	bobMine := call(bob, "GET", mine, nil, http.StatusOK)
	if bobMine["handle"] != nil || bobMine["displayName"] != "T" || bobMine["avatarKey"] != nil {
		t.Fatalf("conflicting save changed Bob's profile: %v", bobMine)
	}

	q := sqlc.New(pool)
	aliceUser, err := q.GetUserByEmail(ctx, aliceEmail)
	if err != nil {
		t.Fatal(err)
	}
	bobUser, err := q.GetUserByEmail(ctx, bobEmail)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	id := func(query string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := pool.QueryRow(ctx, query+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	exec(`INSERT INTO user_badges (user_id, badge_key) VALUES ($1, 'first_step'), ($1, 'streak_3'), ($1, 'quiz_ace'), ($2, 'night_owl')`, aliceUser.ID, bobUser.ID)
	exec(`INSERT INTO activity_days (user_id, local_date, active_seconds) VALUES
		($1, (now() AT TIME ZONE 'Asia/Tehran')::date, 3600), ($2, (now() AT TIME ZONE 'Asia/Tehran')::date - 1, 3600)`, aliceUser.ID, bobUser.ID)
	projectID := id("INSERT INTO projects (user_id, title, goal) VALUES ($1, 'پروژهٔ آلیس', 'private goal')", aliceUser.ID)
	exec("INSERT INTO projects (user_id, title, goal) VALUES ($1, 'پروژهٔ ناتمام', 'private goal'), ($2, 'پروژهٔ باب', 'private goal')", aliceUser.ID, bobUser.ID)
	planID := id("INSERT INTO plans (user_id, project_id, status) VALUES ($1, $2, 'ready')", aliceUser.ID, projectID)
	exec("INSERT INTO plan_steps (user_id, plan_id, position, title, summary, completed_at) VALUES ($1, $2, 1, 'step', 'summary', now())", aliceUser.ID, planID)

	input.FeaturedBadges = []string{"night_owl"}
	call(alice, "PUT", mine, input, http.StatusBadRequest)
	input.FeaturedBadges = []string{"streak_3", "quiz_ace"}
	input.Shared = true
	call(alice, "PUT", mine, input, http.StatusOK)
	hidden := call(anon, "GET", "/api/u/ALICE_7", nil, http.StatusOK)
	for _, key := range []string{"badges", "badgeCount", "streak", "heatmap", "projects"} {
		if hidden[key] != nil {
			t.Errorf("disabled section %s = %v", key, hidden[key])
		}
	}
	if hidden["handle"] != handle || hidden["avatarKey"] != avatar {
		t.Fatalf("public profile identity: %v", hidden)
	}

	input.Show = api.ProfileShareSwitches{Badges: true, Streak: true, Heatmap: true, Projects: true}
	call(alice, "PUT", mine, input, http.StatusOK)
	out := call(anon, "GET", public, nil, http.StatusOK)
	if len(out) != 10 {
		t.Fatalf("unexpected public fields: %v", out)
	}
	for _, key := range []string{"id", "userId", "email", "notes", "memory", "aiSettings"} {
		if _, ok := out[key]; ok {
			t.Errorf("public profile leaked field %q", key)
		}
	}
	badges := out["badges"].([]any)
	if len(badges) != 3 || out["badgeCount"] != float64(3) {
		t.Fatalf("public badges: %v", badges)
	}
	for i, key := range []string{"streak_3", "quiz_ace", "first_step"} {
		badge := badges[i].(map[string]any)
		if badge["key"] != key || badge["imageUrl"] != "/badges/"+key+".svg" || badge["title"] == "" {
			t.Errorf("public badge %d: %v", i, badge)
		}
	}
	streak := out["streak"].(map[string]any)
	if len(streak) != 2 || streak["current"] != float64(1) || streak["longest"] != float64(1) {
		t.Errorf("public streak: %v", streak)
	}
	heatmap := out["heatmap"].([]any)
	if len(heatmap) != 365 {
		t.Fatalf("heatmap length = %d", len(heatmap))
	}
	for i, entry := range heatmap {
		day := entry.(map[string]any)
		want := float64(0)
		if i == len(heatmap)-1 {
			want = 4
		}
		if len(day) != 2 || day["date"] == nil || day["level"] != want {
			t.Fatalf("heatmap day %d: %v", i, day)
		}
	}
	projects := out["projects"].([]any)
	if len(projects) != 2 {
		t.Fatalf("public projects: %v", projects)
	}
	for _, entry := range projects {
		project := entry.(map[string]any)
		if len(project) != 4 {
			t.Errorf("unexpected public project fields: %v", project)
		}
		switch project["title"] {
		case "پروژهٔ آلیس":
			if project["completedSteps"] != float64(1) || project["totalSteps"] != float64(1) || project["completedAt"] == nil {
				t.Errorf("completed project: %v", project)
			}
		case "پروژهٔ ناتمام":
			if project["completedSteps"] != float64(0) || project["totalSteps"] != float64(0) || project["completedAt"] != nil {
				t.Errorf("unfinished project: %v", project)
			}
		default:
			t.Errorf("public project from another user: %v", project)
		}
	}

	input.Show = api.ProfileShareSwitches{Heatmap: true}
	call(alice, "PUT", mine, input, http.StatusOK)
	filtered := call(bob, "GET", public, nil, http.StatusOK)
	if filtered["heatmap"] == nil || filtered["streak"] != nil || filtered["projects"] != nil || filtered["badges"] != nil || filtered["badgeCount"] != nil {
		t.Fatal("public profile did not respect individual switches")
	}
	input.Shared = false
	call(alice, "PUT", mine, input, http.StatusOK)
	call(anon, "GET", public, nil, http.StatusNotFound)
}
