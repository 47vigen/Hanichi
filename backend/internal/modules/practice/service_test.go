package practice

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

func practiceService(t *testing.T) (*Service, uuid.UUID) {
	t.Helper()
	s := NewService(dbtest.New(t), nil, nil)
	return s, dbtest.User(t, s.q, "practice@example.com")
}

func project(t *testing.T, s *Service, userID uuid.UUID) uuid.UUID {
	t.Helper()
	p, err := s.q.CreateProject(context.Background(), sqlc.CreateProjectParams{
		UserID: userID, Title: "تمرین", Goal: "مرور",
	})
	if err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func createBasic(t *testing.T, s *Service, userID, projectID uuid.UUID) api.Card {
	t.Helper()
	c, err := s.CreateCard(context.Background(), userID, projectID, api.CardCreate{
		Kind: "basic", Front: "پرسش", Back: new("پاسخ"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestReviewSchedule(t *testing.T) {
	ctx := context.Background()
	s, userID := practiceService(t)
	projectID := project(t, s, userID)
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	card := createBasic(t, s, userID, projectID)
	queue, err := s.Queue(ctx, userID, api.GetReviewQueueParams{})
	if err != nil || len(queue.Cards) != 1 || queue.Cards[0].Id != card.Id {
		t.Fatalf("new queue: %+v, %v", queue, err)
	}
	hints := queue.Cards[0].Intervals
	if !hints.Again.After(now) || hints.Hard.Before(hints.Again) ||
		hints.Good.Before(hints.Hard) || hints.Easy.Before(hints.Good) {
		t.Fatalf("unordered intervals: %+v", hints)
	}
	review := func(rating api.Rating) api.ReviewCard {
		t.Helper()
		row, err := s.ReviewCard(ctx, userID, card.Id, api.ReviewInput{Rating: rating, DurationMs: new(150)})
		if err != nil {
			t.Fatal(err)
		}
		if !row.Intervals.Again.After(now) || row.Reps < 1 {
			t.Fatalf("review intervals: %+v", row)
		}
		return row
	}
	first := review("good")
	if first.State != "learning" || first.Reps != 1 || !first.Due.Equal(hints.Good) {
		t.Fatalf("first review: %+v", first)
	}
	now = first.Due
	second := review("good")
	if second.State != "review" || second.Reps != 2 {
		t.Fatalf("graduation: %+v", second)
	}
	now = second.Due
	third := review("again")
	if third.State != "relearning" || third.Lapses != 1 || third.Reps != 3 {
		t.Fatalf("lapse: %+v", third)
	}
	var logged int
	err = s.pool.QueryRow(ctx, "SELECT count(*) FROM card_reviews WHERE user_id = $1 AND card_id = $2 AND duration_ms = 150",
		userID, card.Id).Scan(&logged)
	if err != nil || logged != 3 {
		t.Fatalf("review history: %d, %v", logged, err)
	}
	if err := s.DeleteCard(ctx, userID, card.Id); err != nil {
		t.Fatal(err)
	}
	err = s.pool.QueryRow(ctx, "SELECT count(*) FROM card_reviews WHERE user_id = $1 AND card_id = $2", userID, card.Id).Scan(&logged)
	if err != nil || logged != 0 {
		t.Fatalf("history after deletion: %d, %v", logged, err)
	}
}

func TestReviewQueueLocalDayAndProjectFilter(t *testing.T) {
	ctx := context.Background()
	s, userID := practiceService(t)
	firstProject, otherProject := project(t, s, userID), project(t, s, userID)
	now := time.Date(2026, 5, 1, 20, 29, 59, 0, time.UTC) // One second before Tehran midnight.
	s.now = func() time.Time { return now }
	cards := make([]api.Card, 21)
	for i := range cards {
		cards[i] = createBasic(t, s, userID, firstProject)
	}
	newOther := createBasic(t, s, userID, otherProject)
	suspended := createBasic(t, s, userID, otherProject)
	if _, err := s.UpdateCard(ctx, userID, suspended.Id, api.CardUpdate{Suspended: new(true)}); err != nil {
		t.Fatal(err)
	}
	review := func(id uuid.UUID) {
		t.Helper()
		if _, err := s.ReviewCard(ctx, userID, id, api.ReviewInput{Rating: "again"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, card := range cards[:20] {
		review(card.Id)
	}
	review(cards[0].Id) // Its second review does not consume a second new-card slot.
	queue := func(p api.GetReviewQueueParams) api.ReviewQueue {
		t.Helper()
		out, err := s.Queue(ctx, userID, p)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := queue(api.GetReviewQueueParams{ProjectId: &otherProject}); got.NewCount != 0 || len(got.Cards) != 0 {
		t.Fatalf("new limit must span projects: %+v", got)
	}
	if got := queue(api.GetReviewQueueParams{}); got.ReviewedToday != 21 || got.NewCount != 0 {
		t.Fatalf("day before midnight: %+v", got)
	}
	now = now.Add(time.Second)
	if got := queue(api.GetReviewQueueParams{ProjectId: &otherProject}); got.NewCount != 1 ||
		got.ReviewedToday != 0 || len(got.Cards) != 1 || got.Cards[0].Id != newOther.Id {
		t.Fatalf("Tehran midnight should reset quota and exclude suspended cards: %+v", got)
	}
	if got := queue(api.GetReviewQueueParams{Tz: new("UTC")}); got.NewCount != 0 || got.ReviewedToday != 21 {
		t.Fatalf("UTC date has not changed: %+v", got)
	}
	now = now.Add(6 * time.Minute)
	got := queue(api.GetReviewQueueParams{Limit: new(21)})
	if got.DueCount != 20 || got.NewCount != 2 || len(got.Cards) != 21 || got.Cards[20].Id != cards[20].Id {
		t.Fatalf("queue ordering: %d due, %d new, %d returned", got.DueCount, got.NewCount, len(got.Cards))
	}
}
