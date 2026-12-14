package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

type PodcastArgs struct {
	PodcastID uuid.UUID `json:"podcast_id"`
	UserID    uuid.UUID `json:"user_id"`
	Minutes   int       `json:"minutes"`
}

func (PodcastArgs) Kind() string { return "generate_podcast" }

func (PodcastArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueAI, MaxAttempts: 3}
}

func (i *Inserter) EnqueuePodcast(ctx context.Context, tx pgx.Tx, args PodcastArgs) error {
	_, err := i.client.InsertTx(ctx, tx, args, nil)
	return err
}
