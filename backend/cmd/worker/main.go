// Command worker runs the background jobs (source ingestion, project titles).
// It shares configuration with the API server, which only enqueues jobs.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/crypto"
	"github.com/mahtifarahani/hanichi/backend/internal/db"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/learner"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/podcast"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/projects"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/starters"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		level = slog.LevelInfo
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}

	keys, err := crypto.NewKeyring(cfg.AIMasterKey)
	if err != nil {
		return err
	}
	aiSvc, err := ai.NewService(sqlc.New(pool), keys, cfg.AI)
	if err != nil {
		return err
	}

	periodicJobs, err := learner.PeriodicJobs()
	if err != nil {
		return err
	}
	client, err := jobs.NewWorkerClient(pool, jobs.WorkerConfig{
		UploadDir:      cfg.UploadDir,
		IngestWorkers:  cfg.IngestWorkers,
		IngestMaxPages: cfg.IngestMaxPages,
		AI:             aiSvc,
		PeriodicJobs:   periodicJobs,
		RegisterExtra: func(workers *river.Workers, inserter *jobs.Inserter) {
			podcast.NewService(pool, inserter, aiSvc, keys, cfg.TTSURL, cfg.UploadDir).RegisterWorker(workers)
			starters.RegisterWorker(workers, pool, aiSvc)
			learner.NewService(pool, inserter, aiSvc).RegisterWorkers(workers, aiSvc, projects.VerifiedSearch(nil, ""), cfg.LearnerJobTimeout)
		},
	}, log)
	if err != nil {
		return err
	}
	if err := client.Start(ctx); err != nil {
		return err
	}
	log.Info("worker started", "ingest_workers", cfg.IngestWorkers, "max_pages", cfg.IngestMaxPages)

	<-ctx.Done()
	log.Info("worker stopping")

	// Let running jobs finish, then cancel what is left.
	stopCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.Stop(stopCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	if stopCtx.Err() != nil {
		cancelCtx, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel2()
		return client.StopAndCancel(cancelCtx)
	}
	return nil
}
