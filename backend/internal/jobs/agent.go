package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
)

// ParkForAgent preserves the domain state and River attempt budget while MCP prepares a reply.
func ParkForAgent(err error) error {
	var awaiting *ai.ErrAwaitingAgent
	if !errors.As(err, &awaiting) {
		return nil
	}
	delay := 10 * time.Second
	if !awaiting.CreatedAt.IsZero() {
		delay = max(delay, time.Since(awaiting.CreatedAt)/2)
	}
	return river.JobSnooze(min(delay, time.Hour))
}

type wakeAgentArgs struct {
	RiverJobID int64 `json:"river_job_id"`
}

func (wakeAgentArgs) Kind() string { return "wake_agent_job" }

// ResumeAgentJob makes a parked job immediately eligible in the submission transaction.
// When submission beats River's transition to scheduled, a separate job closes that race.
func (i *Inserter) ResumeAgentJob(ctx context.Context, tx pgx.Tx, id int64) error {
	row, err := i.client.JobGetTx(ctx, tx, id)
	if errors.Is(err, rivertype.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	switch row.State {
	case rivertype.JobStateScheduled, rivertype.JobStateRetryable:
		row, err = i.client.JobRetryTx(ctx, tx, id)
		if err != nil {
			return err
		}
	case rivertype.JobStateRunning:
	default:
		return nil
	}
	if row.State == rivertype.JobStateRunning {
		_, err = i.client.InsertTx(ctx, tx, wakeAgentArgs{RiverJobID: id}, &river.InsertOpts{
			Queue: QueueAI, ScheduledAt: time.Now().Add(2 * time.Second),
		})
	}
	return err
}

type wakeAgentWorker struct {
	river.WorkerDefaults[wakeAgentArgs]
}

func (*wakeAgentWorker) Work(ctx context.Context, job *river.Job[wakeAgentArgs]) error {
	client := river.ClientFromContext[pgx.Tx](ctx)
	row, err := client.JobGet(ctx, job.Args.RiverJobID)
	if errors.Is(err, rivertype.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	switch row.State {
	case rivertype.JobStateScheduled, rivertype.JobStateRetryable:
		row, err = client.JobRetry(ctx, row.ID)
		if err != nil {
			return err
		}
	case rivertype.JobStateRunning:
	default:
		return nil
	}
	if row.State == rivertype.JobStateRunning {
		return river.JobSnooze(5 * time.Second)
	}
	return nil
}
