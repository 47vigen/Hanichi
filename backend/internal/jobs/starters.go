package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

// StartersArgs asks the worker to write personalised project ideas for one user.
type StartersArgs struct {
	UserID uuid.UUID `json:"user_id"`
}

func (StartersArgs) Kind() string { return "project_starters" }

func (StartersArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

func (i *Inserter) EnqueueStarters(ctx context.Context, tx pgx.Tx, args StartersArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}
