package progress

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

func TestHeartbeatSessionsAndTehranMidnight(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	s := NewService(pool)
	user := dbtest.User(t, s.q, "sessions@example.com")
	project := seedProject(t, pool, user, "First", "draft")
	other := seedProject(t, pool, user, "Second", "draft")
	start := time.Date(2026, 12, 13, 20, 29, 50, 0, time.UTC)
	now := start
	s.now = func() time.Time { return now }

	send := func(at time.Time, project *uuid.UUID, kind api.ActivityKind, seconds int) {
		t.Helper()
		now = at
		if err := s.Heartbeat(ctx, user, api.HeartbeatInput{ProjectId: project, Kind: kind, Seconds: seconds}); err != nil {
			t.Fatal(err)
		}
	}
	send(start, &project, api.ActivityKindRead, 25)
	send(start.Add(time.Second), &project, api.ActivityKindCode, 60)
	send(start.Add(20*time.Second), &project, api.ActivityKindRead, 60)
	send(start.Add(21*time.Second), &other, api.ActivityKindLesson, 60)
	send(start.Add(321*time.Second), &other, api.ActivityKindLesson, 60)
	send(start.Add(322*time.Second), nil, api.ActivityKindOther, 15)
	send(start.Add(323*time.Second), nil, api.ActivityKindOther, 15)

	rows, err := pool.Query(ctx, `SELECT started_at, last_seen_at, active_seconds, kind
		FROM study_sessions WHERE user_id = $1 ORDER BY started_at`, user)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for _, want := range []struct {
		start, last, seconds int
		kind                 api.ActivityKind
	}{
		{0, 20, 55, api.ActivityKindRead},
		{21, 21, 36, api.ActivityKindLesson},
		{321, 321, 60, api.ActivityKindLesson},
		{322, 323, 0, api.ActivityKindOther},
	} {
		var started, seen time.Time
		var seconds int
		var kind string
		if !rows.Next() {
			t.Fatalf("missing session at %d seconds: %v", want.start, rows.Err())
		}
		if err := rows.Scan(&started, &seen, &seconds, &kind); err != nil {
			t.Fatal(err)
		}
		if !started.Equal(start.Add(time.Duration(want.start)*time.Second)) ||
			!seen.Equal(start.Add(time.Duration(want.last)*time.Second)) ||
			seconds != want.seconds || kind != string(want.kind) {
			t.Errorf("session = %v, %v, %d, %s, want %+v", started, seen, seconds, kind, want)
		}
	}
	if rows.Next() || rows.Err() != nil {
		t.Fatalf("unexpected session result: %v", rows.Err())
	}

	from := localDate("2026-12-13")
	out, err := s.Get(ctx, user, api.GetProgressParams{From: &from, ProjectId: &project})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Days) != 2 || out.Days[0].ActiveSeconds != 31 || out.Days[1].ActiveSeconds != 24 {
		t.Errorf("Tehran days = %+v, want 31 and 24 seconds", out.Days)
	}
}

func TestHeartbeatConcurrentTabsAndNoProject(t *testing.T) {
	pool := dbtest.New(t)
	s := NewService(pool)
	user := dbtest.User(t, s.q, "tabs@example.com")
	project := seedProject(t, pool, user, "Project", "draft")
	now := time.Date(2026, 12, 14, 9, 0, 10, 0, time.UTC)
	s.now = func() time.Time { return now }
	ctx := context.Background()
	heartbeat := func(project *uuid.UUID) error {
		return s.Heartbeat(ctx, user, api.HeartbeatInput{ProjectId: project, Kind: api.ActivityKindReview, Seconds: 40})
	}

	const tabCount = 12
	gate := make(chan struct{})
	results := make(chan error, tabCount)
	for i := range tabCount {
		go func() {
			<-gate
			if i%2 == 0 {
				results <- heartbeat(&project)
			} else {
				results <- heartbeat(nil)
			}
		}()
	}
	close(gate)
	for range tabCount {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	var seconds int
	if err := pool.QueryRow(ctx, "SELECT sum(active_seconds) FROM activity_days WHERE user_id = $1", user).Scan(&seconds); err != nil || seconds != 60 {
		t.Fatalf("concurrent minute = %d seconds, err %v", seconds, err)
	}

	// Two later minutes accumulate into the same nullable project bucket.
	for range 2 {
		now = now.Add(time.Minute)
		if err := heartbeat(nil); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*), sum(active_seconds) FROM activity_days
		WHERE user_id = $1 AND project_id IS NULL`, user).Scan(&count, &seconds); err != nil || count != 1 || seconds < 80 {
		t.Fatalf("unassigned activity = %d rows and %d seconds, err %v", count, seconds, err)
	}
}

func TestProgressDaysStreakProjectsAndTotals(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	s := NewService(pool)
	s.now = func() time.Time { return time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC) }
	user := dbtest.User(t, s.q, "progress@example.com")
	stranger := dbtest.User(t, s.q, "stranger@example.com")
	a := seedProject(t, pool, user, "Ready", "active")
	b := seedProject(t, pool, user, "Other", "planned")
	archived := seedProject(t, pool, user, "Archived", "archived")
	private := seedProject(t, pool, stranger, "Private", "active")
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO learner_profiles (user_id,study_habit,preferred_times,daily_minutes,seriousness,structure,methods)
		VALUES ($1,'light','{morning}',15,'curious','structured','{reading}')`, user)
	for _, row := range []struct {
		date    string
		project any
		seconds int
	}{
		{"2026-11-11", a, 300}, {"2026-11-12", a, 300}, {"2026-11-13", a, 300}, {"2026-11-14", a, 300},
		{"2026-11-20", a, 39}, {"2026-12-05", a, 225}, {"2026-12-07", a, 450}, {"2026-12-09", a, 900},
		{"2026-12-12", a, 297}, {"2026-12-13", a, 300}, {"2026-12-14", a, 1},
		{"2026-12-13", b, 50}, {"2026-12-14", b, 20}, {"2026-12-12", archived, 2}, {"2026-12-14", nil, 9},
	} {
		exec("INSERT INTO activity_days (user_id, local_date, project_id, active_seconds) VALUES ($1,$2::text::date,$3,$4)",
			user, row.date, row.project, row.seconds)
	}
	exec("INSERT INTO activity_days (user_id, local_date, project_id, active_seconds) VALUES ($1,'2026-12-14',$2,900)", stranger, private)
	planA := insertID(t, pool, "INSERT INTO plans (project_id,user_id,status) VALUES ($1,$2,'ready')", a, user)
	planB := insertID(t, pool, "INSERT INTO plans (project_id,user_id,status) VALUES ($1,$2,'generating')", b, user)
	step := func(plan uuid.UUID, position int) uuid.UUID {
		t.Helper()
		return insertID(t, pool, "INSERT INTO plan_steps (plan_id,user_id,position,title,summary) VALUES ($1,$2,$3,'Step','Summary')", plan, user, position)
	}
	task := func(plan, step uuid.UUID, minutes int, done any) {
		t.Helper()
		exec(`INSERT INTO plan_tasks (plan_id,step_id,user_id,position,kind,title,minutes,done_at)
			VALUES ($1,$2,$3,1,'lesson','Task',$4,$5::text::timestamptz)`, plan, step, user, minutes, done)
	}
	task(planA, step(planA, 1), 9, "2026-12-08 20:40:00+00")
	task(planA, step(planA, 2), 31, nil)
	step(planA, 3) // A step with no tasks has yet to be completed.
	task(planB, step(planB, 1), 5, "2026-12-11 20:40:00+00")

	card := insertID(t, pool, "INSERT INTO cards (user_id,project_id,kind,front,source) VALUES ($1,$2,'basic','Test','manual')", user, b)
	exec(`INSERT INTO card_reviews (user_id,card_id,rating,prior_state,due,reviewed_at)
		VALUES ($1,$2,'good','new',now(),'2026-12-10 20:40Z')`, user, card)
	quiz := insertID(t, pool, "INSERT INTO quizzes (user_id,project_id,local_date) VALUES ($1,$2,'2026-12-04')", user, b)
	item := insertID(t, pool, `INSERT INTO quiz_items (user_id,quiz_id,position,kind,prompt,answers)
		VALUES ($1,$2,1,'cloze','Fill',ARRAY['test'])`, user, quiz)
	stamped, err := s.q.AnswerPracticeQuizItem(ctx, sqlc.AnswerPracticeQuizItemParams{ID: item, UserID: user})
	if err != nil || stamped.AnsweredAt == nil {
		t.Fatalf("answer timestamp = %v, err %v", stamped.AnsweredAt, err)
	}
	exec("UPDATE quiz_items SET answered_at = '2026-12-10 20:45Z' WHERE id = $1", item)

	from, to := localDate("2026-12-05"), localDate("2026-12-14")
	get := func(project *uuid.UUID) api.Progress {
		t.Helper()
		out, err := s.Get(ctx, user, api.GetProgressParams{From: &from, To: &to, ProjectId: project})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := get(nil)
	wantLevels := []int{2, 0, 3, 0, 4, 0, 1, 2, 2, 1}
	if len(out.Days) != len(wantLevels) || out.DailyGoalMinutes != 15 {
		t.Fatalf("days = %d, budget = %d", len(out.Days), out.DailyGoalMinutes)
	}
	for i, day := range out.Days {
		wantDate := fmt.Sprintf("2026-12-%02d", 5+i)
		if day.Date.Format(time.DateOnly) != wantDate || day.Level == nil || *day.Level != wantLevels[i] {
			t.Errorf("day %d = %+v, want date %s and level %d", i, day, wantDate, wantLevels[i])
		}
	}
	if reviewDay, taskDay := out.Days[6], out.Days[7]; reviewDay.Reviews != 1 || reviewDay.QuizItems != 1 || taskDay.TasksDone != 1 {
		t.Errorf("reviews, quiz answers, and completions on local days = %+v and %+v", reviewDay, taskDay)
	}
	if want := (api.Streak{Current: 2, Longest: 4}); out.Streak != want {
		t.Errorf("streak = %+v, want %+v", out.Streak, want)
	}
	if want := (api.ProgressTotals{TodaySeconds: 30, WeekSeconds: 1579, MonthSeconds: 2293, RangeSeconds: 2254, ActiveDays: 7}); out.Totals != want {
		t.Errorf("totals = %+v, want %+v", out.Totals, want)
	}
	projects := map[uuid.UUID]api.ProjectProgress{}
	for _, p := range out.Projects {
		projects[p.ProjectId] = p
	}
	p := projects[a]
	if len(projects) != 2 || p.TotalSteps != 3 || p.CompletedSteps != 1 || p.RemainingSteps != 2 ||
		p.RemainingMinutes == nil || *p.RemainingMinutes != 31 || p.EstimatedFinish == nil ||
		p.EstimatedFinish.Format(time.DateOnly) != "2026-12-16" || p.ActiveSeconds != 2173 {
		t.Errorf("project totals = %+v", projects)
	}
	if p := projects[b]; p.TotalSteps != 0 || p.RemainingMinutes != nil || p.EstimatedFinish != nil {
		t.Errorf("generating project = %+v", p)
	}
	filtered := get(&a)
	if len(filtered.Projects) != 1 || filtered.Projects[0].ProjectId != a ||
		filtered.Days[6].Reviews != 0 || filtered.Days[6].QuizItems != 0 || filtered.Days[7].TasksDone != 0 ||
		filtered.Streak != (api.Streak{Current: 1, Longest: 4}) {
		t.Errorf("filtered project, events or streak incorrect: %+v", filtered)
	}
	if want := (api.ProgressTotals{TodaySeconds: 1, WeekSeconds: 1498, MonthSeconds: 2212, RangeSeconds: 2173, ActiveDays: 6}); filtered.Totals != want {
		t.Errorf("filtered totals = %+v, want %+v", filtered.Totals, want)
	}
	if got := get(&archived); len(got.Projects) != 1 || got.Totals.RangeSeconds != 2 {
		t.Errorf("filtered archived project = %+v", got)
	}

	// The windows and streak still use today when the selected date range is historical.
	from, to = localDate("2026-11-13"), localDate("2026-11-15")
	history := get(nil)
	if history.Streak != out.Streak || history.Totals.WeekSeconds != out.Totals.WeekSeconds ||
		history.Totals.RangeSeconds != 600 || history.Totals.ActiveDays != 2 {
		t.Errorf("historical range = %+v", history)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC) }
	if got := get(nil).Streak; got.Current != 0 || got.Longest != 4 {
		t.Errorf("streak after gap = %+v", got)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC) }
	if got := get(nil).Streak; !got.TodayCounts || got.Current != 2 {
		t.Errorf("streak through today = %+v", got)
	}
}

func seedProject(t *testing.T, pool *pgxpool.Pool, user uuid.UUID, title, status string) uuid.UUID {
	t.Helper()
	return insertID(t, pool, "INSERT INTO projects (user_id,title,status,goal) VALUES ($1,$2,$3,'Goal')", user, title, status)
}

func insertID(t *testing.T, pool *pgxpool.Pool, query string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), query+" RETURNING id", args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func localDate(value string) openapi.Date {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}
	return openapi.Date{Time: date}
}
