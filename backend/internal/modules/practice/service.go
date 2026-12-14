// Package practice implements the flashcard and daily quiz endpoints.
package practice

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi "github.com/oapi-codegen/runtime/types"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/practice"
)

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	now  func() time.Time
	jobs interface {
		EnqueuePractice(context.Context, pgx.Tx, river.JobArgs) error
	}
	ai interface {
		Preflight(context.Context, uuid.UUID, ai.Tier) error
	}
}

func NewService(pool *pgxpool.Pool, enq *jobs.Inserter, pre *ai.Service) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), now: time.Now, jobs: enq, ai: pre}
}

func (s *Service) readSnapshot(ctx context.Context, read func(*sqlc.Queries) error) error {
	return pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		return read(s.q.WithTx(tx))
	})
}

func checkProject(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) error {
	_, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID})
	return err
}

func (s *Service) ListCards(ctx context.Context, userID, projectID uuid.UUID, state *api.CardState) ([]api.Card, error) {
	var out []api.Card
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if err := checkProject(ctx, q, userID, projectID); err != nil {
			return err
		}
		params := sqlc.ListCardsParams{UserID: userID, ProjectID: projectID}
		if state != nil {
			params.State = practice.DBText(string(*state))
		}
		rows, err := q.ListCards(ctx, params)
		out = cardList(rows)
		return err
	})
	return out, err
}

func cardList(rows []sqlc.Card) []api.Card {
	out := make([]api.Card, 0, len(rows))
	for _, row := range rows {
		out = append(out, practice.Card(row))
	}
	return out
}

func (s *Service) CreateCard(ctx context.Context, userID, projectID uuid.UUID, in api.CardCreate) (api.Card, error) {
	out, err := s.CreateCards(ctx, userID, projectID, []api.CardCreate{in})
	if err != nil {
		return api.Card{}, err
	}
	return out[0], nil
}

// CreateCards inserts the whole batch or rolls it back if any card is invalid.
func (s *Service) CreateCards(ctx context.Context, userID, projectID uuid.UUID, cards []api.CardCreate) ([]api.Card, error) {
	out := make([]api.Card, 0, len(cards))
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := checkProject(ctx, q, userID, projectID); err != nil {
			return err
		}
		for _, in := range cards {
			p := sqlc.InsertCardParams{UserID: userID, ProjectID: projectID, Source: "manual",
				Kind: string(in.Kind), Front: strings.TrimSpace(in.Front)}
			if in.Back != nil {
				p.Back = strings.TrimSpace(*in.Back)
			}
			if err := practice.ValidateCard(p.Kind, p.Front, p.Back); err != nil {
				return err
			}
			if in.AnnotationId != nil {
				a, err := q.LockAnnotation(ctx, sqlc.LockAnnotationParams{ID: *in.AnnotationId, UserID: userID})
				if err != nil {
					return err
				}
				if a.ProjectID != projectID {
					return pgx.ErrNoRows
				}
				p.AnnotationID, p.DocumentID, p.TaskID = practice.DBUUID(in.AnnotationId), a.DocumentID, a.TaskID
			}
			row, err := q.InsertCard(ctx, p)
			if err != nil {
				return err
			}
			out = append(out, practice.Card(row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) UpdateCard(ctx context.Context, userID, id uuid.UUID, in api.CardUpdate) (api.Card, error) {
	var row sqlc.Card
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		locked, err := q.LockPracticeCard(ctx, sqlc.LockPracticeCardParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		c := locked.Card
		p := sqlc.UpdatePracticeCardParams{ID: id, UserID: userID, Front: c.Front, Back: c.Back, Suspended: c.Suspended}
		if in.Front != nil {
			p.Front = strings.TrimSpace(*in.Front)
		}
		if in.Back != nil {
			p.Back = strings.TrimSpace(*in.Back)
		}
		if in.Suspended != nil {
			p.Suspended = *in.Suspended
		}
		if err := practice.ValidateCard(c.Kind, p.Front, p.Back); err != nil {
			return err
		}
		row, err = q.UpdatePracticeCard(ctx, p)
		return err
	})
	return practice.Card(row), err
}

func (s *Service) DeleteCard(ctx context.Context, userID, id uuid.UUID) error {
	n, err := s.q.DeletePracticeCard(ctx, sqlc.DeletePracticeCardParams{ID: id, UserID: userID})
	if n == 0 && err == nil {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Service) ReviewCard(ctx context.Context, userID, id uuid.UUID, in api.ReviewInput) (api.ReviewCard, error) {
	var out api.ReviewCard
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		locked, err := q.LockPracticeCard(ctx, sqlc.LockPracticeCardParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		now := s.now().UTC().Truncate(time.Microsecond)
		row, err := practice.Schedule(ctx, q, locked.Card, in, now)
		if err == nil {
			out = practice.ReviewCard(row, locked.ProjectTitle, now)
		}
		return err
	})
	return out, err
}

func (s *Service) localNow(zone *string) (time.Time, error) {
	name := practice.DefaultZone
	if zone != nil {
		name = *zone
	}
	loc, err := time.LoadLocation(name)
	if err != nil || name == "" || name == "Local" {
		return time.Time{}, practice.InvalidInput("منطقهٔ زمانی معتبر نیست.")
	}
	return s.now().In(loc), nil
}

func (s *Service) Queue(ctx context.Context, userID uuid.UUID, input api.GetReviewQueueParams) (api.ReviewQueue, error) {
	out := api.ReviewQueue{Cards: []api.ReviewCard{}, NewLimit: practice.NewLimit}
	now, err := s.localNow(input.Tz)
	if err != nil {
		return out, err
	}
	limit := 30
	if input.Limit != nil {
		limit = *input.Limit
	}
	if limit < 1 || limit > 100 {
		return out, practice.InvalidInput("تعداد کارت‌ها باید بین ۱ و ۱۰۰ باشد.")
	}
	asOf := now.UTC().Truncate(time.Microsecond)
	start, end := practice.DayBounds(now)
	pid := practice.DBUUID(input.ProjectId)
	err = s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if input.ProjectId != nil {
			if err := checkProject(ctx, q, userID, *input.ProjectId); err != nil {
				return err
			}
		}
		reviews, err := q.CountPracticeReviews(ctx, sqlc.CountPracticeReviewsParams{
			UserID: userID, ProjectID: pid, DayStart: start, DayEnd: end,
		})
		if err != nil {
			return err
		}
		counts, err := q.CountPracticeCards(ctx, sqlc.CountPracticeCardsParams{UserID: userID, ProjectID: pid, AsOf: asOf})
		if err != nil {
			return err
		}
		out.DueCount, out.ReviewedToday = int(counts.DueCount), int(reviews.ReviewedToday)
		out.NewCount = min(practice.NewRemaining(reviews), int(counts.NewCount))
		if out.DueCount > 0 {
			rows, err := q.ListDuePracticeCards(ctx, sqlc.ListDuePracticeCardsParams{
				UserID: userID, ProjectID: pid, AsOf: asOf, RowLimit: int32(limit),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				out.Cards = append(out.Cards, practice.ReviewCard(row.Card, row.ProjectTitle, asOf))
			}
		}
		if n := min(limit-len(out.Cards), out.NewCount); n > 0 {
			rows, err := q.ListNewPracticeCards(ctx, sqlc.ListNewPracticeCardsParams{UserID: userID, ProjectID: pid, RowLimit: int32(n)})
			if err != nil {
				return err
			}
			for _, row := range rows {
				out.Cards = append(out.Cards, practice.ReviewCard(row.Card, row.ProjectTitle, asOf))
			}
		}
		return nil
	})
	return out, err
}

func (s *Service) GenerateCards(ctx context.Context, userID, projectID uuid.UUID, input api.CardGenerateInput) (api.CardBatch, error) {
	if err := checkProject(ctx, s.q, userID, projectID); err != nil {
		return api.CardBatch{}, err
	}
	if _, err := practice.LoadCardMaterial(ctx, s.q, userID, projectID, input); err != nil {
		return api.CardBatch{}, err
	}
	if err := s.ai.Preflight(ctx, userID, ai.Weak); err != nil {
		return api.CardBatch{}, err
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return api.CardBatch{}, err
	}
	var row sqlc.CardBatch
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, err = s.q.WithTx(tx).InsertCardBatch(ctx, sqlc.InsertCardBatchParams{UserID: userID, ProjectID: projectID, Input: raw})
		if err != nil {
			return err
		}
		return s.jobs.EnqueuePractice(ctx, tx, jobs.CardGenerateArgs{UserID: userID, BatchID: row.ID})
	})
	return practice.Batch(row), err
}

func (s *Service) Batch(ctx context.Context, userID, id uuid.UUID) (api.CardBatch, error) {
	var out api.CardBatch
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		row, err := q.GetCardBatch(ctx, sqlc.GetCardBatchParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		out = practice.Batch(row)
		if row.Status == "ready" {
			cards, err := q.ListBatchCards(ctx, sqlc.ListBatchCardsParams{UserID: userID, BatchID: practice.DBUUID(&id)})
			out.Cards = cardList(cards)
			return err
		}
		return nil
	})
	return out, err
}

func (s *Service) Quiz(ctx context.Context, userID, projectID uuid.UUID, zone *string) (api.Quiz, error) {
	now, err := s.localNow(zone)
	if err != nil {
		return api.Quiz{}, err
	}
	date, _ := practice.DayBounds(now)
	return s.quizForDate(ctx, userID, projectID, date)
}

func (s *Service) quizForDate(ctx context.Context, userID, projectID uuid.UUID, date time.Time) (api.Quiz, error) {
	out := api.Quiz{ProjectId: projectID, Date: openapi.Date{Time: date}, Status: "none", Items: []api.QuizItem{}}
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if err := checkProject(ctx, q, userID, projectID); err != nil {
			return err
		}
		row, err := q.GetQuizByDay(ctx, sqlc.GetQuizByDayParams{UserID: userID, ProjectID: projectID, LocalDate: date})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out = practice.Quiz(row)
		if row.Status == "ready" || row.Status == "completed" {
			items, err := q.ListPracticeQuizItems(ctx, sqlc.ListPracticeQuizItemsParams{UserID: userID, QuizID: row.ID})
			if err != nil {
				return err
			}
			for _, item := range items {
				out.Items = append(out.Items, practice.QuizItem(item))
			}
		}
		return nil
	})
	return out, err
}

func (s *Service) StartQuiz(ctx context.Context, userID, projectID uuid.UUID, zone *string) (api.Quiz, error) {
	now, err := s.localNow(zone)
	if err != nil {
		return api.Quiz{}, err
	}
	date, _ := practice.DayBounds(now)
	current, err := s.quizForDate(ctx, userID, projectID, date)
	if err != nil || (current.Status != "none" && current.Status != "failed") {
		return current, err
	}
	if err := s.ai.Preflight(ctx, userID, ai.Medium); err != nil {
		// A concurrent start may have already spent the last request in the quota.
		existing, readErr := s.quizForDate(ctx, userID, projectID, date)
		if readErr != nil || (existing.Status != "none" && existing.Status != "failed") {
			return existing, readErr
		}
		return api.Quiz{}, err
	}
	var row sqlc.Quiz
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		row, err = s.q.WithTx(tx).BeginPracticeQuiz(ctx, sqlc.BeginPracticeQuizParams{UserID: userID, ProjectID: projectID, LocalDate: date})
		if err != nil {
			return err
		}
		return s.jobs.EnqueuePractice(ctx, tx, jobs.QuizGenerateArgs{UserID: userID, QuizID: row.ID, GenerationID: row.GenerationID})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return s.quizForDate(ctx, userID, projectID, date)
	}
	return practice.Quiz(row), err
}

var errAlreadyAnswered = errors.New("quiz item already answered")

func (s *Service) AnswerQuiz(ctx context.Context, userID, itemID uuid.UUID, input api.QuizAnswerInput) (api.QuizItem, error) {
	var row sqlc.QuizItem
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		parent, err := q.LockPracticeQuizForItem(ctx, sqlc.LockPracticeQuizForItemParams{ID: itemID, UserID: userID})
		if err != nil {
			return err
		}
		row, err = q.GetPracticeQuizItem(ctx, sqlc.GetPracticeQuizItemParams{ID: itemID, UserID: userID})
		if err != nil {
			return err
		}
		if row.GradingStatus != "unanswered" {
			return errAlreadyAnswered
		}
		answer, err := practice.PrepareAnswer(row, input)
		if err != nil {
			return err
		}
		row, err = q.AnswerPracticeQuizItem(ctx, sqlc.AnswerPracticeQuizItemParams{
			ID: itemID, UserID: userID, AnswerChoiceIndex: answer.Choice, AnswerText: answer.Text,
		})
		if err != nil {
			return err
		}
		if answer.Grade == nil {
			return s.jobs.EnqueuePractice(ctx, tx, jobs.QuizGradeArgs{UserID: userID, ItemID: itemID})
		}
		row, err = practice.SaveGrade(ctx, q, parent.Quiz, row, *answer.Grade)
		return err
	})
	if err != nil {
		return api.QuizItem{}, err
	}
	return practice.QuizItem(row), nil
}
