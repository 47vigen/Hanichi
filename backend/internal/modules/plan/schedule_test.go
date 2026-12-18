package plan

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

func TestEstimatedFinishWithSchedule(t *testing.T) {
	today := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	// 10 sessions of 60m at 7 days/week => today + 9 days
	f7 := EstimatedFinishWithSchedule(today, 600, 60, 7)
	if f7 == nil || f7.Format(time.DateOnly) != "2026-12-27" {
		t.Fatalf("7d/wk finish = %v, want 2026-12-27", f7)
	}

	// 10 sessions of 60m at 5 days/week => ceil(9 * 7 / 5) = 13 calendar days => 2026-12-31
	f5 := EstimatedFinishWithSchedule(today, 600, 60, 5)
	if f5 == nil || f5.Format(time.DateOnly) != "2026-12-31" {
		t.Fatalf("5d/wk finish = %v, want 2026-12-31", f5)
	}
}

func TestSelectTodayRespectsDailyBudgetAcrossProjects(t *testing.T) {
	today := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	p1, p2, p3 := uuid.New(), uuid.New(), uuid.New()
	pl1, pl2, pl3 := uuid.New(), uuid.New(), uuid.New()

	projects := []sqlc.ListTodayProjectsRow{
		{ProjectID: p1, Title: "P1", Urgency: "high", Importance: "high", PlanID: pgtype.UUID{Bytes: pl1, Valid: true}, PlanStatus: "ready"},
		{ProjectID: p2, Title: "P2", Urgency: "normal", Importance: "normal", PlanID: pgtype.UUID{Bytes: pl2, Valid: true}, PlanStatus: "ready"},
		{ProjectID: p3, Title: "P3", Urgency: "low", Importance: "low", PlanID: pgtype.UUID{Bytes: pl3, Valid: true}, PlanStatus: "ready"},
	}
	step := func(mins int) []api.PlanStep {
		return []api.PlanStep{{
			Id: uuid.New(), Position: 1, Title: "S1", Minutes: mins, Status: api.Todo,
			Tasks: []api.PlanTask{{Id: uuid.New(), Position: 1, Kind: api.TaskKindLesson, Title: "T1", Minutes: mins}},
		}}
	}
	plans := map[uuid.UUID][]api.PlanStep{
		pl1: step(40),
		pl2: step(30),
		pl3: step(30),
	}

	out := selectToday(today, 60, projects, plans)
	// P1 (40m) is always included; P2 (30m) fits because 40 < 60 (now planned=70 >= 60); P3 must NOT be stacked on top!
	if len(out.Items) != 2 || out.Items[0].ProjectId != p1 || out.Items[1].ProjectId != p2 {
		t.Fatalf("expected P1 and P2 only (respecting 60m budget), got %d items (planned=%d)", len(out.Items), out.PlannedMinutes)
	}
}
