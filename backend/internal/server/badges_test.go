package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/url"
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

func TestBadgesAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	alice, bob, anon := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("badges-alice@example.com")
	bob.register("badges-bob@example.com")
	q := sqlc.New(pool)
	u, err := q.GetUserByEmail(ctx, "badges-alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(c *client, tz string, status int) api.BadgesResponse {
		t.Helper()
		path := "/api/badges"
		if tz != "" {
			path += "?tz=" + url.QueryEscape(tz)
		}
		rec, _ := c.do("GET", path, "", nil)
		if rec.Code != status {
			t.Fatalf("badges %s = %d %s, want %d", tz, rec.Code, rec.Body, status)
		}
		var out api.BadgesResponse
		if status == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	mark := func(c *client, key string, status int) {
		t.Helper()
		rec, _ := c.do("POST", "/api/badges/"+key+"/seen", "", nil)
		if rec.Code != status {
			t.Fatalf("mark %s = %d %s, want %d", key, rec.Code, rec.Body, status)
		}
	}
	exec := func(statement string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(statement string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := pool.QueryRow(ctx, statement+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	find := func(out api.BadgesResponse, key string) api.Badge {
		t.Helper()
		for _, b := range out.Badges {
			if b.Key == key {
				return b
			}
		}
		t.Fatalf("missing badge %s", key)
		return api.Badge{}
	}

	get(anon, "", 401)
	get(alice, "Mars/Olympus", 400)
	mark(anon, "first_step", 401)
	mark(alice, "night_owl", 404)
	mark(alice, "unknown", 404)
	initial := get(alice, "", 200)
	if initial.TotalCount != 20 || len(initial.Badges) != 20 || initial.UnlockedCount != 0 ||
		initial.NewlyUnlocked == nil || len(initial.NewlyUnlocked) != 0 {
		t.Fatalf("initial badges = %+v", initial)
	}
	secrets := 0
	for _, b := range initial.Badges {
		if b.Secret {
			secrets++
			if b.Title != "نشان رازآلود" || b.Description != "با ادامه‌ی مسیر یادگیری این نشان غافلگیرکننده را کشف می‌کنی." ||
				b.ImageUrl != "/badges/mystery_locked.svg" || b.ProgressCurrent != nil || b.ProgressTarget != nil {
				t.Errorf("secret badge leaks its details: %+v", b)
			}
		} else if b.ImageUrl != "/badges/"+b.Key+".svg" || b.ProgressCurrent == nil || *b.ProgressCurrent != 0 {
			t.Errorf("initial visible badge = %+v", b)
		}
	}
	if secrets != 6 {
		t.Errorf("secret count = %d, want 6", secrets)
	}
	project := insert("INSERT INTO projects (user_id,title,goal) VALUES ($1,'Project','Goal')", u.ID)
	planRow, err := q.CreatePlan(ctx, sqlc.CreatePlanParams{ProjectID: project, UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE plans SET status = 'ready', created_at = '2026-09-01 12:00+00' WHERE id = $1`, planRow.ID)
	step1 := insert("INSERT INTO plan_steps (plan_id,user_id,position,title,summary) VALUES ($1,$2,1,'First','Summary')", planRow.ID, u.ID)
	step2 := insert("INSERT INTO plan_steps (plan_id,user_id,position,title,summary) VALUES ($1,$2,2,'Second','Summary')", planRow.ID, u.ID)
	task1 := insert(`INSERT INTO plan_tasks (plan_id,step_id,user_id,position,kind,title,minutes,done_at)
		VALUES ($1,$2,$3,1,'lesson','First task',45,'2026-09-03 12:00+00')`, planRow.ID, step1, u.ID)
	task2 := insert(`INSERT INTO plan_tasks (plan_id,step_id,user_id,position,kind,title,minutes)
		VALUES ($1,$2,$3,1,'lesson','Second task',45)`, planRow.ID, step2, u.ID)
	if err := q.RefreshStepCompletion(ctx, sqlc.RefreshStepCompletionParams{ID: step1, UserID: u.ID}); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO activity_days (user_id,project_id,local_date,active_seconds) VALUES
		($1,$2,'2026-11-09',300), ($1,$2,'2026-11-10',3600), ($1,$2,'2026-11-11',300)`, u.ID, project)

	first := get(alice, "", 200)
	for _, key := range []string{"first_step", "streak_3", "deep_focus_hour"} {
		b := find(first, key)
		if !b.Unlocked || b.UnlockedAt == nil || b.Seen || b.ProgressCurrent == nil || *b.ProgressCurrent != *b.ProgressTarget {
			t.Errorf("earned badge %s = %+v", key, b)
		}
	}
	if first.UnlockedCount != 4 || len(first.NewlyUnlocked) != 4 || !find(first, "comeback_kid").Unlocked ||
		find(first, "night_owl").Unlocked || find(first, "first_project").Unlocked {
		t.Fatalf("badges after first step and sessions = %+v", first.NewlyUnlocked)
	}
	if b := find(first, "streak_7"); b.Unlocked || *b.ProgressCurrent != 3 || *b.ProgressTarget != 7 {
		t.Errorf("partial streak progress = %+v", b)
	}

	exec(`INSERT INTO study_sessions (id,user_id,project_id,kind,started_at,last_seen_at,active_seconds)
		VALUES (gen_random_uuid(),$1,$2,'lesson','2026-11-10 21:00+00','2026-11-10 21:01+00',60)`, u.ID, project)
	if b := find(get(alice, "UTC", 200), "night_owl"); b.Unlocked {
		t.Errorf("night owl unlocked in UTC: %+v", b)
	}
	revealed := get(alice, "Asia/Tehran", 200)
	owl := find(revealed, "night_owl")
	if !owl.Unlocked || owl.UnlockedAt == nil || owl.Title != "جغد شب" || owl.ImageUrl != "/badges/night_owl.svg" ||
		len(revealed.NewlyUnlocked) != 5 || revealed.NewlyUnlocked[4].Key != owl.Key {
		t.Fatalf("night owl = %+v, new badges = %+v", owl, revealed.NewlyUnlocked)
	}
	if b := find(get(alice, "UTC", 200), "night_owl"); !b.Unlocked || !b.UnlockedAt.Equal(*owl.UnlockedAt) {
		t.Errorf("earned secret was lost after changing timezone: %+v", b)
	}
	mark(bob, owl.Key, 404)
	mark(alice, owl.Key, 204)
	seenTime := func() time.Time {
		t.Helper()
		var seen time.Time
		if err := pool.QueryRow(ctx, "SELECT seen_at FROM user_badges WHERE user_id = $1 AND badge_key = $2", u.ID, owl.Key).Scan(&seen); err != nil {
			t.Fatal(err)
		}
		return seen
	}
	firstSeen := seenTime()
	mark(alice, owl.Key, 204)
	if !seenTime().Equal(firstSeen) {
		t.Error("repeating mark seen changed the first seen timestamp")
	}
	seen := get(alice, "", 200)
	for _, b := range seen.NewlyUnlocked {
		if b.Key == owl.Key {
			t.Error("seen badge returned for celebration")
		}
	}
	if b := find(seen, owl.Key); !b.Seen || !b.UnlockedAt.Equal(*owl.UnlockedAt) {
		t.Errorf("seen badge = %+v", b)
	}
	if other := get(bob, "", 200); other.UnlockedCount != 0 || len(other.NewlyUnlocked) != 0 {
		t.Fatalf("other learner's badges = %+v", other)
	}

	// Change the profile after creating the plan, then finish in 2 days against
	// its original 3-day estimate so all three speed rules qualify.
	exec(`INSERT INTO learner_profiles (user_id,study_habit,preferred_times,daily_minutes,seriousness,structure,methods)
		VALUES ($1,'moderate','{morning}',120,'curious','flexible','{practice}')`, u.ID)
	exec(`UPDATE plan_tasks SET done_at = '2026-09-03 12:00+00' WHERE id = $1`, task2)
	if err := q.RefreshStepCompletion(ctx, sqlc.RefreshStepCompletionParams{ID: step2, UserID: u.ID}); err != nil {
		t.Fatal(err)
	}
	card := insert("INSERT INTO cards (user_id,project_id,kind,front,source) VALUES ($1,$2,'basic','Question','manual')", u.ID, project)
	exec(`INSERT INTO card_reviews (user_id,card_id,rating,prior_state,due,reviewed_at)
		SELECT $1,$2,'good','review',now(),now() FROM generate_series(1,50)`, u.ID, card)
	exec(`INSERT INTO quizzes (user_id,project_id,local_date,status,score) VALUES
		($1,$2,'2026-11-10','completed',1), ($1,$2,'2026-11-11','ready',1)`, u.ID, project)
	exec(`WITH exercises AS (
		INSERT INTO code_exercises (user_id,project_id,status)
		SELECT $1,$2,'ready' FROM generate_series(1,5) RETURNING id
	)
	INSERT INTO code_submissions (user_id,exercise_id,code,language,run,status,score)
	SELECT $1,id,'','python','{}','ready',0.7 FROM exercises`, u.ID, project)
	exec(`INSERT INTO annotations (user_id,project_id,task_id,kind,exact,start_offset,end_offset)
		SELECT $1,$2,$3,'highlight','text',0,4 FROM generate_series(1,10)`, u.ID, project, task1)
	exec(`INSERT INTO step_feedback (user_id,project_id,step_id,rating) VALUES ($1,$2,$3,5), ($1,$2,$4,4)`, u.ID, project, step1, step2)
	exec(`INSERT INTO step_feedback_history (id,user_id,project_id,step_title,rating,comment,updated_at)
		SELECT gen_random_uuid(),$1,$2,'Archived step',4,'',now() FROM generate_series(1,3)`, u.ID, project)
	exec(`INSERT INTO study_sessions (id,user_id,project_id,kind,started_at,last_seen_at,active_seconds)
		VALUES (gen_random_uuid(),$1,$2,'lesson','2026-11-12 02:00+00','2026-11-12 02:01+00',60)`, u.ID, project)
	exec(`INSERT INTO activity_days (user_id,project_id,local_date,active_seconds)
		SELECT $1,$2,date '2026-10-01' + day,1200 FROM generate_series(0,29) AS days(day)`, u.ID, project)
	exec(`WITH other_projects AS (
		INSERT INTO projects (user_id,title,goal) VALUES ($1,'Second project','Goal'), ($1,'Third project','Goal') RETURNING id
	)
	INSERT INTO activity_days (user_id,project_id,local_date,active_seconds)
	SELECT $1,id,'2026-11-10',300 FROM other_projects`, u.ID)
	all := get(alice, "", 200)
	if all.UnlockedCount != 20 || len(all.NewlyUnlocked) != 19 {
		for _, b := range all.Badges {
			if !b.Unlocked {
				t.Errorf("badge %s still locked: %+v", b.Key, b)
			}
		}
		t.Fatalf("unlocked = %d, unseen = %d", all.UnlockedCount, len(all.NewlyUnlocked))
	}
	for i := 1; i < len(all.NewlyUnlocked); i++ {
		if all.NewlyUnlocked[i].UnlockedAt.Before(*all.NewlyUnlocked[i-1].UnlockedAt) {
			t.Fatal("newly unlocked badges are out of order")
		}
	}
	exec("DELETE FROM activity_days WHERE user_id = $1", u.ID)
	exec("DELETE FROM plan_tasks WHERE user_id = $1", u.ID)
	if got := get(alice, "", 200); got.UnlockedCount != 20 || len(got.NewlyUnlocked) != 19 {
		t.Errorf("earned badges were lost after deleting activity: %d unlocked, %d unseen", got.UnlockedCount, len(got.NewlyUnlocked))
	}
}
