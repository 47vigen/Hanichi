// Package podcast generates and serves private Persian audio lessons.
package podcast

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/crypto"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

var (
	errGenerating = errors.New("podcast is already generating")
	errVoice      = errors.New("voice provider is unavailable")
)

type textAI interface {
	ai.Completer
	Preflight(context.Context, uuid.UUID, ai.Tier) error
}

type Service struct {
	pool  *pgxpool.Pool
	q     *sqlc.Queries
	jobs  *jobs.Inserter
	ai    textAI
	keys  *crypto.Keyring
	tts   *speechClient
	store filestore.Store
}

func NewService(pool *pgxpool.Pool, inserter *jobs.Inserter, model textAI, keys *crypto.Keyring, ttsURL, uploadDir string) *Service {
	return &Service{
		pool: pool, q: sqlc.New(pool), jobs: inserter, ai: model,
		keys: keys, tts: newSpeechClient(ttsURL), store: filestore.Store{Dir: uploadDir},
	}
}

func (s *Service) getStepPodcast(ctx context.Context, userID, stepID uuid.UUID) (api.Podcast, error) {
	if _, err := s.q.GetPodcastStep(ctx, sqlc.GetPodcastStepParams{ID: stepID, UserID: userID}); err != nil {
		return api.Podcast{}, err
	}
	row, err := s.q.GetStepPodcast(ctx, sqlc.GetStepPodcastParams{StepID: stepID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Podcast{StepId: stepID, Status: api.PodcastStatusIdle, Transcript: []api.PodcastLine{}}, nil
	}
	if err != nil {
		return api.Podcast{}, err
	}
	return podcastResponse(row)
}

func (s *Service) queuePodcast(ctx context.Context, userID, stepID uuid.UUID, input api.PodcastCreate) (api.Podcast, error) {
	current, err := s.getStepPodcast(ctx, userID, stepID)
	if err != nil {
		return api.Podcast{}, err
	}
	if current.Status == api.PodcastStatusGenerating {
		return api.Podcast{}, errGenerating
	}
	regenerate := input.Regenerate != nil && *input.Regenerate
	if current.Status == api.PodcastStatusReady && !regenerate {
		return current, nil
	}
	if err := s.ai.Preflight(ctx, userID, ai.Medium); err != nil {
		return api.Podcast{}, err
	}
	voice, err := s.voiceRow(ctx, s.q, userID)
	if err != nil {
		return api.Podcast{}, err
	}
	if _, available := s.voiceOptions(ctx, voice); !available {
		return api.Podcast{}, errVoice
	}

	minutes := 6
	if input.Minutes != nil {
		minutes = *input.Minutes
	}
	var row sqlc.StepPodcast
	var oldPath pgtype.Text
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockPodcastStep(ctx, sqlc.LockPodcastStepParams{ID: stepID, UserID: userID}); err != nil {
			return err
		}
		previous, err := q.GetStepPodcast(ctx, sqlc.GetStepPodcastParams{StepID: stepID, UserID: userID})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return err
		case previous.Status == string(api.PodcastStatusGenerating):
			return errGenerating
		case previous.Status == string(api.PodcastStatusReady) && !regenerate:
			row = previous
			return nil
		default:
			oldPath = previous.AudioPath
			if err := q.DeletePodcast(ctx, sqlc.DeletePodcastParams{ID: previous.ID, UserID: userID}); err != nil {
				return err
			}
		}
		row, err = q.CreatePodcast(ctx, sqlc.CreatePodcastParams{StepID: stepID, UserID: userID})
		if err != nil {
			return err
		}
		return s.jobs.EnqueuePodcast(ctx, tx, jobs.PodcastArgs{PodcastID: row.ID, UserID: userID, Minutes: minutes})
	})
	if err != nil {
		return api.Podcast{}, err
	}
	if oldPath.Valid {
		if err := s.store.Remove(oldPath.String); err != nil {
			slog.WarnContext(ctx, "remove replaced podcast audio", "err", err)
		}
	}
	return podcastResponse(row)
}

func podcastResponse(row sqlc.StepPodcast) (api.Podcast, error) {
	out := api.Podcast{
		Id: &row.ID, StepId: row.StepID, Status: api.PodcastStatus(row.Status),
		CreatedAt: &row.CreatedAt, Title: textPointer(row.Title), Error: textPointer(row.Error),
	}
	if err := json.Unmarshal(row.Transcript, &out.Transcript); err != nil {
		return api.Podcast{}, fmt.Errorf("read podcast transcript: %w", err)
	}
	if row.Status == string(api.PodcastStatusGenerating) {
		progress := int(row.Progress)
		out.Progress = &progress
	}
	if row.Status == string(api.PodcastStatusReady) {
		url := "/api/podcasts/" + row.ID.String() + "/audio"
		out.AudioUrl = &url
		out.DurationSec = &row.DurationSec.Float32
	}
	return out, nil
}

func textPointer(value pgtype.Text) *string {
	if value.Valid {
		return &value.String
	}
	return nil
}

func (s *Service) audioPath(ctx context.Context, userID, podcastID uuid.UUID) (string, time.Time, error) {
	row, err := s.q.GetPodcast(ctx, sqlc.GetPodcastParams{ID: podcastID, UserID: userID})
	if err != nil {
		return "", time.Time{}, err
	}
	if row.Status != string(api.PodcastStatusReady) || !row.AudioPath.Valid {
		return "", time.Time{}, pgx.ErrNoRows
	}
	path, err := s.store.Path(row.AudioPath.String)
	return path, row.CreatedAt, err
}
