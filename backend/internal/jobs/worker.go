package jobs

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/ingest"
	"github.com/mahtifarahani/hanichi/backend/internal/netguard"
)

// WorkerConfig is what the worker process needs on top of the database.
type WorkerConfig struct {
	UploadDir      string
	IngestWorkers  int
	IngestMaxPages int
	AI             Completer
	RegisterExtra  func(*river.Workers, *Inserter)
	PeriodicJobs   []*river.PeriodicJob
}

// NewWorkerClient builds the River client that works ingest, title and level-test jobs.
// Web fetches go through a netguard client: no private addresses, ports 80/443 only.
func NewWorkerClient(pool *pgxpool.Pool, cfg WorkerConfig, log *slog.Logger) (*river.Client[pgx.Tx], error) {
	q := sqlc.New(pool)
	httpClient := netguard.NewClient(netguard.Policy{HeaderTimeout: 20 * time.Second})

	workers := river.NewWorkers()
	river.AddWorker(workers, &wakeAgentWorker{})
	river.AddWorker(workers, &IngestWorker{
		Pool:    pool,
		Queries: q,
		Crawler: ingest.NewCrawler(httpClient, ingest.CrawlConfig{MaxPages: cfg.IngestMaxPages}, log),
		PDF:     ingest.PDFReader{}, Uploads: filestore.Store{Dir: cfg.UploadDir}, Log: log,
	})
	river.AddWorker(workers, &TitleWorker{Queries: q, AI: cfg.AI, Log: log})
	assessRunner := &AssessRunner{Pool: pool, Queries: q, AI: cfg.AI, Log: log}
	river.AddWorker(workers, &AssessMapWorker{R: assessRunner})
	river.AddWorker(workers, &AssessQuestionsWorker{R: assessRunner})
	river.AddWorker(workers, &AssessGradeWorker{R: assessRunner})
	inserter, err := NewInserter(pool, log)
	if err != nil {
		return nil, err
	}
	planningRunner := &PlanningRunner{Pool: pool, Queries: q, AI: cfg.AI, Log: log, Jobs: inserter}
	river.AddWorker(workers, &PlanGenerateWorker{R: planningRunner})
	river.AddWorker(workers, &LessonGenerateWorker{R: planningRunner})
	river.AddWorker(workers, &DocQuestionWorker{Queries: q, AI: cfg.AI})
	river.AddWorker(workers, &DocTranslationWorker{Queries: q, AI: cfg.AI})
	practiceRunner := &PracticeRunner{Pool: pool, Queries: q, AI: cfg.AI}
	river.AddWorker(workers, &CardGenerateWorker{R: practiceRunner})
	river.AddWorker(workers, &QuizGenerateWorker{R: practiceRunner})
	river.AddWorker(workers, &QuizGradeWorker{R: practiceRunner})
	river.AddWorker(workers, &ExerciseGenerateWorker{R: practiceRunner})
	river.AddWorker(workers, &CodeReviewWorker{R: practiceRunner})

	if cfg.RegisterExtra != nil {
		cfg.RegisterExtra(workers, inserter)
	}

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			QueueIngest: {MaxWorkers: cfg.IngestWorkers},
			QueueAI:     {MaxWorkers: 4},
		},
		Workers:      workers,
		PeriodicJobs: cfg.PeriodicJobs,
		Logger:       log,
		// Longer than the ingest and translation timeouts.
		RescueStuckJobsAfter: ingestTimeout + 10*time.Minute,
	})
	if err != nil {
		return nil, fmt.Errorf("river worker client: %w", err)
	}
	return client, nil
}
