package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

type LearnerPreflighter interface {
	Preflight(context.Context, uuid.UUID, ai.Tier) error
}

func MemoryTier(ctx context.Context, pre LearnerPreflighter, userID uuid.UUID) (ai.Tier, error) {
	err := pre.Preflight(ctx, userID, ai.Strong)
	if errors.Is(err, ai.ErrNotConfigured) {
		return ai.Medium, pre.Preflight(ctx, userID, ai.Medium)
	}
	return ai.Strong, err
}

type MemoryRefreshArgs struct {
	UserID    uuid.UUID `json:"user_id" river:"unique"`
	AttemptID uuid.UUID `json:"attempt_id"`
	Tier      ai.Tier   `json:"tier"`
}

func (MemoryRefreshArgs) Kind() string                 { return "learner_memory_refresh" }
func (MemoryRefreshArgs) InsertOpts() river.InsertOpts { return learnerAIOpts() }

type PlanReviewArgs struct {
	UserID   uuid.UUID `json:"user_id"`
	ReviewID uuid.UUID `json:"review_id"`
}

func (PlanReviewArgs) Kind() string                 { return "learner_plan_review" }
func (PlanReviewArgs) InsertOpts() river.InsertOpts { return learnerAIOpts() }

type TaskExamplesArgs struct {
	UserID    uuid.UUID  `json:"user_id"`
	TaskID    uuid.UUID  `json:"task_id"`
	AttemptID uuid.UUID  `json:"attempt_id"`
	ConceptID *uuid.UUID `json:"concept_id,omitempty"`
	Hint      string     `json:"hint,omitempty"`
}

func (TaskExamplesArgs) Kind() string                 { return "learner_task_examples" }
func (TaskExamplesArgs) InsertOpts() river.InsertOpts { return learnerAIOpts() }

// MemoryQuestionArgs answers one "ask my memory" question.
type MemoryQuestionArgs struct {
	UserID     uuid.UUID `json:"user_id"`
	QuestionID uuid.UUID `json:"question_id"`
	Tier       ai.Tier   `json:"tier"`
}

func (MemoryQuestionArgs) Kind() string                 { return "learner_memory_question" }
func (MemoryQuestionArgs) InsertOpts() river.InsertOpts { return learnerAIOpts() }

// InsightsArgs writes the AI advice for the managers of one team project.
type InsightsArgs struct {
	TeamProjectID uuid.UUID `json:"team_project_id"`
	AttemptID     uuid.UUID `json:"attempt_id"`
	RequestedBy   uuid.UUID `json:"requested_by"`
	Tier          ai.Tier   `json:"tier"`
}

func (InsightsArgs) Kind() string                 { return "team_project_insights" }
func (InsightsArgs) InsertOpts() river.InsertOpts { return learnerAIOpts() }

func learnerAIOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

func (i *Inserter) RequestMemoryRefresh(ctx context.Context, tx pgx.Tx, userID uuid.UUID, tier ai.Tier, manual bool) (bool, error) {
	var started bool
	err := pgx.BeginFunc(ctx, tx, func(savepoint pgx.Tx) error {
		var err error
		started, err = i.requestMemoryRefresh(ctx, savepoint, userID, tier, manual)
		return err
	})
	if errors.Is(err, errDuplicateMemoryJob) {
		return false, nil
	}
	return started, err
}

func (i *Inserter) requestMemoryRefresh(ctx context.Context, tx pgx.Tx, userID uuid.UUID, tier ai.Tier, manual bool) (bool, error) {
	attempt, err := sqlc.New(tx).RequestLearnerMemory(ctx, sqlc.RequestLearnerMemoryParams{
		UserID: userID, AttemptID: uuid.New(), Manual: manual,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	opts := learnerAIOpts()
	if !manual {
		opts.UniqueOpts = river.UniqueOpts{ByArgs: true, ByPeriod: 6 * time.Hour}
	}
	result, err := i.client.InsertTx(ctx, tx, MemoryRefreshArgs{UserID: userID, AttemptID: attempt, Tier: tier}, &opts)
	if err == nil && result.UniqueSkippedAsDuplicate {
		// Roll back the status change if River already has a matching job.
		return false, errDuplicateMemoryJob
	}
	return err == nil, err
}

var errDuplicateMemoryJob = errors.New("duplicate learner memory job")

func (i *Inserter) EnqueuePlanReview(ctx context.Context, tx pgx.Tx, args PlanReviewArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

func (i *Inserter) EnqueueTaskExamples(ctx context.Context, tx pgx.Tx, args TaskExamplesArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

func (i *Inserter) EnqueueMemoryQuestion(ctx context.Context, tx pgx.Tx, args MemoryQuestionArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

func (i *Inserter) EnqueueInsights(ctx context.Context, tx pgx.Tx, args InsightsArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}
