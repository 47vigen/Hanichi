package learner

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

func (s *Service) RegisterWorkers(workers *river.Workers, model ai.Completer, search Search, timeout time.Duration) {
	river.AddWorker(workers, &memoryWorker{s: s, model: model, timeout: timeout})
	river.AddWorker(workers, &reviewWorker{s: s, model: model, timeout: timeout})
	river.AddWorker(workers, &examplesWorker{s: s, model: model, search: search, timeout: timeout})
	river.AddWorker(workers, &sweepWorker{s: s})
	river.AddWorker(workers, &questionWorker{s: s, model: model, timeout: timeout})
	river.AddWorker(workers, &consolidateWorker{s: s, model: model})
	river.AddWorker(workers, &insightsWorker{s: s, model: model, timeout: timeout})
}

func finishJob(ctx context.Context, job *rivertype.JobRow, cause error, fail func(context.Context, string) error) error {
	if parked := jobs.ParkForAgent(cause); parked != nil {
		return parked
	}
	refuseRetry := errors.Is(cause, ai.ErrNotConfigured) || errors.Is(cause, ai.ErrQuotaExceeded) || errors.Is(cause, errPlanChanged)
	var invalid *ai.InvalidOutputError
	if !refuseRetry && !errors.As(cause, &invalid) && job.Attempt < job.MaxAttempts {
		// Worker logs should never echo model output or untrusted input.
		return errors.New("learner generation failed")
	}
	message := "آماده‌سازی انجام نشد. دوباره تلاش کنید."
	var p *problem
	if errors.As(aiProblem(cause), &p) {
		message = p.message
	}
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return fail(saveCtx, message)
}

type sweepArgs struct {
	Nightly bool `json:"nightly" river:"unique"`
}

func (sweepArgs) Kind() string { return "learner_sweep" }

type nightlySchedule struct {
	location     *time.Location
	hour, minute int
}

func (n nightlySchedule) Next(t time.Time) time.Time {
	t = t.In(n.location)
	next := time.Date(t.Year(), t.Month(), t.Day(), n.hour, n.minute, 0, 0, n.location)
	if !next.After(t) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func PeriodicJobs() ([]*river.PeriodicJob, error) {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return nil, err
	}
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
			return sweepArgs{}, &river.InsertOpts{Queue: jobs.QueueAI, MaxAttempts: 2,
				UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: 5 * time.Minute}}
		}, &river.PeriodicJobOpts{ID: "learner-ended-sessions", RunOnStart: true}),
		river.NewPeriodicJob(nightlySchedule{location: loc, hour: 3}, func() (river.JobArgs, *river.InsertOpts) {
			return sweepArgs{Nightly: true}, &river.InsertOpts{Queue: jobs.QueueAI, MaxAttempts: 2,
				UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: 24 * time.Hour}}
		}, &river.PeriodicJobOpts{ID: "learner-nightly"}),
		river.NewPeriodicJob(nightlySchedule{location: loc, hour: 3, minute: 30}, func() (river.JobArgs, *river.InsertOpts) {
			return consolidateArgs{}, &river.InsertOpts{Queue: jobs.QueueAI, MaxAttempts: 2,
				UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: 24 * time.Hour}}
		}, &river.PeriodicJobOpts{ID: "learner-consolidate"}),
	}, nil
}

type sweepWorker struct {
	river.WorkerDefaults[sweepArgs]
	s *Service
}

func (*sweepWorker) Timeout(*river.Job[sweepArgs]) time.Duration { return 2 * time.Minute }

func (w *sweepWorker) Work(ctx context.Context, job *river.Job[sweepArgs]) error {
	err := w.refreshMemories(ctx, job.Args.Nightly)
	if job.Args.Nightly {
		err = errors.Join(err, w.createReviews(ctx))
	}
	return err
}

func (w *sweepWorker) refreshMemories(ctx context.Context, nightly bool) error {
	// Heartbeats have no explicit end event. A session whose last heartbeat is
	// at least five minutes old is closed, even when the learner closes the tab.
	today, err := localDate(w.s.now(), nil)
	if err != nil {
		return err
	}
	rows, err := w.s.pool.Query(ctx, `WITH candidates AS (
		SELECT d.user_id, NULL::timestamptz AS last_seen_at FROM activity_days d
		WHERE $1::boolean AND d.local_date BETWEEN $2::date - 6 AND $2::date
		UNION ALL
		SELECT s.user_id, s.last_seen_at FROM study_sessions s
		WHERE NOT $1 AND s.last_seen_at BETWEEN now() - interval '7 days' AND now() - interval '5 minutes'
		  AND s.active_seconds > 0
	)
	SELECT DISTINCT c.user_id FROM candidates c
	LEFT JOIN learner_memories m ON m.user_id = c.user_id
	WHERE m.requested_at IS NULL OR (m.status <> 'updating'
		AND m.requested_at <= now() - interval '6 hours' AND ($1 OR c.last_seen_at > m.requested_at))`, nightly, today)
	if err != nil {
		return err
	}
	users, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var failed error
	for _, userID := range users {
		tier, err := jobs.MemoryTier(ctx, w.s.ai, userID)
		if errors.Is(err, ai.ErrNotConfigured) || errors.Is(err, ai.ErrQuotaExceeded) {
			continue
		}
		if err == nil {
			err = pgx.BeginFunc(ctx, w.s.pool, func(tx pgx.Tx) error {
				_, err := w.s.jobs.RequestMemoryRefresh(ctx, tx, userID, tier, false)
				return err
			})
		}
		failed = errors.Join(failed, err)
	}
	return failed
}

func (w *sweepWorker) createReviews(ctx context.Context) error {
	today, err := localDate(w.s.now(), nil)
	if err != nil {
		return err
	}
	rows, err := w.s.pool.Query(ctx, `SELECT p.user_id, p.project_id FROM plans p WHERE p.status = 'ready'
		AND EXISTS (SELECT 1 FROM activity_days d WHERE d.user_id = p.user_id AND d.project_id = p.project_id AND d.local_date >= $1)
		AND NOT EXISTS (SELECT 1 FROM plan_reviews r WHERE r.user_id = p.user_id AND r.project_id = p.project_id
		                AND (r.status = 'generating' OR r.created_at > now() - interval '7 days'))`, today.AddDate(0, 0, -6))
	if err != nil {
		return err
	}
	type candidate struct{ userID, projectID uuid.UUID }
	candidates, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (candidate, error) {
		var c candidate
		err := row.Scan(&c.userID, &c.projectID)
		return c, err
	})
	if err != nil {
		return err
	}
	var failed error
	for _, c := range candidates {
		_, err := w.s.CreateReview(ctx, c.userID, c.projectID, true)
		var p *problem
		if err != nil && !errors.As(err, &p) {
			failed = errors.Join(failed, err)
		}
	}
	return failed
}
