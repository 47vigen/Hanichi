// Package jobs defines the background jobs (River on Postgres) and their workers.
// The API server only inserts jobs; cmd/worker runs them.
package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

const (
	QueueIngest = "ingest"
	QueueAI     = "ai"
)

// IngestArgs asks the worker to read one source into documents and chunks.
type IngestArgs struct {
	SourceID uuid.UUID `json:"source_id"`
	UserID   uuid.UUID `json:"user_id"`
}

func (IngestArgs) Kind() string { return "ingest_source" }

func (IngestArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueIngest, MaxAttempts: 3}
}

// TitleArgs asks the worker to name a project from its goal with the weak AI tier.
type TitleArgs struct {
	ProjectID uuid.UUID `json:"project_id"`
	UserID    uuid.UUID `json:"user_id"`
}

func (TitleArgs) Kind() string { return "title_project" }

func (TitleArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 2}
}

// Enqueuer is what the API handlers use to schedule work. Every method inserts the job
// inside the caller's transaction, so a job never exists without the row it refers to.
type Enqueuer interface {
	EnqueueIngest(ctx context.Context, tx pgx.Tx, userID, sourceID uuid.UUID) error
	EnqueueTitle(ctx context.Context, tx pgx.Tx, userID, projectID uuid.UUID) error
	// EnqueueAssess schedules one stage of the level test: "mapping", "questioning" or "grading".
	EnqueueAssess(ctx context.Context, tx pgx.Tx, stage string, userID, assessmentID uuid.UUID) error
}

// Inserter is an insert-only River client: it never works jobs.
type Inserter struct {
	client *river.Client[pgx.Tx]
}

var _ Enqueuer = (*Inserter)(nil)

func NewInserter(pool *pgxpool.Pool, log *slog.Logger) (*Inserter, error) {
	c, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Logger: log})
	if err != nil {
		return nil, fmt.Errorf("river insert client: %w", err)
	}
	return &Inserter{client: c}, nil
}

func (i *Inserter) EnqueueIngest(ctx context.Context, tx pgx.Tx, userID, sourceID uuid.UUID) error {
	_, err := i.client.InsertTx(ctx, tx, IngestArgs{SourceID: sourceID, UserID: userID}, nil)
	return err
}

func (i *Inserter) EnqueueTitle(ctx context.Context, tx pgx.Tx, userID, projectID uuid.UUID) error {
	_, err := i.client.InsertTx(ctx, tx, TitleArgs{ProjectID: projectID, UserID: userID}, nil)
	return err
}

func (i *Inserter) EnqueueAssess(ctx context.Context, tx pgx.Tx, stage string, userID, assessmentID uuid.UUID) error {
	var args river.JobArgs
	switch stage {
	case StageMapping:
		args = AssessMapArgs{AssessmentID: assessmentID, UserID: userID}
	case StageQuestioning:
		args = AssessQuestionsArgs{AssessmentID: assessmentID, UserID: userID}
	case StageGrading:
		args = AssessGradeArgs{AssessmentID: assessmentID, UserID: userID}
	default:
		return fmt.Errorf("unknown assessment stage %q", stage)
	}
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

func (i *Inserter) EnqueuePlan(ctx context.Context, tx pgx.Tx, args PlanGenerateArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}

func (i *Inserter) EnqueueLesson(ctx context.Context, tx pgx.Tx, args LessonGenerateArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}
