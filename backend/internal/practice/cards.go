// Package practice contains the scheduling and grading logic shared by the API and workers.
package practice

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	fsrs "github.com/open-spaced-repetition/go-fsrs/v3"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

type InvalidInput string

func (e InvalidInput) Error() string { return string(e) }

const NewLimit = 20
const DefaultZone = "Asia/Tehran"

func DayBounds(now time.Time) (time.Time, time.Time) {
	y, m, d := now.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	return start, start.AddDate(0, 0, 1)
}

func NewRemaining(reviews sqlc.CountPracticeReviewsRow) int {
	return max(0, NewLimit-int(reviews.FirstReviews))
}

var clozeBlank = regexp.MustCompile(`\[\[([^\[\]\n]+)\]\]`)

func ValidateCard(kind, front, back string) error {
	if !ValidText(front, 4000) || utf8.RuneCountInString(back) > 8000 || strings.ContainsRune(back, 0) {
		return InvalidInput("متن کارت معتبر نیست.")
	}
	switch kind {
	case "basic":
		if strings.TrimSpace(back) == "" {
			return InvalidInput("پشت کارت ساده را وارد کنید.")
		}
	case "cloze":
		for _, match := range clozeBlank.FindAllStringSubmatch(front, -1) {
			if strings.TrimSpace(match[1]) != "" {
				return nil
			}
		}
		return InvalidInput("در روی کارت جای خالی، دست‌کم یک پاسخ داخل [[…]] بنویسید.")
	default:
		return InvalidInput("نوع کارت معتبر نیست.")
	}
	return nil
}

func ValidText(s string, limit int) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= limit
}

var ratings = map[api.Rating]fsrs.Rating{
	"again": fsrs.Again, "hard": fsrs.Hard, "good": fsrs.Good, "easy": fsrs.Easy,
}

var states = map[string]fsrs.State{
	"new": fsrs.New, "learning": fsrs.Learning, "review": fsrs.Review, "relearning": fsrs.Relearning,
}
var stateNames = [...]string{"new", "learning", "review", "relearning"}

func preview(row sqlc.Card, now time.Time) fsrs.RecordLog {
	params := fsrs.DefaultParam()
	params.EnableFuzz = true
	card := fsrs.Card{
		Due: row.Due, Stability: row.Stability, Difficulty: row.Difficulty, State: states[row.State],
		ElapsedDays: uint64(row.ElapsedDays), ScheduledDays: uint64(row.ScheduledDays),
		Reps: uint64(row.Reps), Lapses: uint64(row.Lapses),
	}
	if row.LastReview != nil {
		card.LastReview = *row.LastReview
		now = later(now, card.LastReview)
	}
	return fsrs.NewFSRS(params).Repeat(card, now)
}

func later(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}
	return a
}

func Schedule(ctx context.Context, q *sqlc.Queries, row sqlc.Card, in api.ReviewInput, now time.Time) (sqlc.Card, error) {
	rating, ok := ratings[in.Rating]
	if !ok || row.Suspended || (in.DurationMs != nil && (*in.DurationMs < 0 || *in.DurationMs > 3600000)) {
		return sqlc.Card{}, InvalidInput("کارت یا امتیاز مرور معتبر نیست.")
	}
	c := preview(row, now)[rating].Card
	updated, err := q.ReschedulePracticeCard(ctx, sqlc.ReschedulePracticeCardParams{
		ID: row.ID, UserID: row.UserID, State: stateNames[c.State], Due: c.Due,
		Stability: c.Stability, Difficulty: c.Difficulty, ElapsedDays: int32(c.ElapsedDays),
		ScheduledDays: int32(c.ScheduledDays), Reps: int32(c.Reps), Lapses: int32(c.Lapses), LastReview: &c.LastReview,
	})
	if err != nil {
		return sqlc.Card{}, err
	}
	err = q.InsertCardReview(ctx, sqlc.InsertCardReviewParams{
		UserID: row.UserID, CardID: row.ID, Rating: string(in.Rating), PriorState: row.State,
		Due: c.Due, ReviewedAt: c.LastReview, DurationMs: DBInt(in.DurationMs),
	})
	return updated, err
}

func Card(row sqlc.Card) api.Card {
	return api.Card{
		Id: row.ID, ProjectId: row.ProjectID, Kind: api.CardKind(row.Kind), Source: api.CardSource(row.Source),
		Front: row.Front, Back: row.Back, State: api.CardState(row.State), Due: row.Due,
		Reps: int(row.Reps), Lapses: int(row.Lapses), LastReview: row.LastReview, Suspended: row.Suspended,
		Stability: new(float32(row.Stability)), Difficulty: new(float32(row.Difficulty)),
		AnnotationId: uuidPointer(row.AnnotationID), DocumentId: uuidPointer(row.DocumentID), TaskId: uuidPointer(row.TaskID),
		ConceptKey: stringPointer(row.ConceptKey), ConceptTitle: stringPointer(row.ConceptTitle),
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func ReviewCard(row sqlc.Card, projectTitle string, now time.Time) api.ReviewCard {
	card := Card(row)
	next := preview(row, now)
	return api.ReviewCard{
		Id: card.Id, ProjectId: card.ProjectId, Kind: card.Kind, Source: card.Source,
		Front: card.Front, Back: card.Back, State: card.State, Due: card.Due,
		Reps: card.Reps, Lapses: card.Lapses, LastReview: card.LastReview, Suspended: card.Suspended,
		Stability: card.Stability, Difficulty: card.Difficulty, AnnotationId: card.AnnotationId,
		DocumentId: card.DocumentId, TaskId: card.TaskId, ConceptKey: card.ConceptKey, ConceptTitle: card.ConceptTitle,
		CreatedAt: card.CreatedAt, UpdatedAt: card.UpdatedAt, ProjectTitle: projectTitle,
		Intervals: api.RatingIntervals{
			Again: next[fsrs.Again].Card.Due, Hard: next[fsrs.Hard].Card.Due,
			Good: next[fsrs.Good].Card.Due, Easy: next[fsrs.Easy].Card.Due,
		},
	}
}

func Batch(row sqlc.CardBatch) api.CardBatch {
	return api.CardBatch{
		Id: row.ID, ProjectId: row.ProjectID, Status: api.BatchStatus(row.Status),
		Error: stringPointer(row.Error), CreatedAt: row.CreatedAt, Cards: []api.Card{},
	}
}

func DBText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func DBInt(p *int) pgtype.Int4 {
	if p == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*p), Valid: true}
}

func DBUUID(p *uuid.UUID) pgtype.UUID {
	if p == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *p, Valid: true}
}

func uuidPointer(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	return new(uuid.UUID(v.Bytes))
}

func stringPointer(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}
