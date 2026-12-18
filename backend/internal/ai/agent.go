package ai

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

const AwaitingAgentMessage = "این درخواست منتظر مدل متصل از طریق MCP است."

// ErrAwaitingAgent is returned immediately when a completion needs an MCP agent.
type ErrAwaitingAgent struct {
	JobID     uuid.UUID
	CreatedAt time.Time
}

func (*ErrAwaitingAgent) Error() string { return "ai: awaiting agent" }

type riverJobKey struct{}

func WithRiverJob(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, riverJobKey{}, id)
}

type agentStore interface {
	GetMCPMode(context.Context, uuid.UUID) (string, error)
	ConsumeAgentCompletion(context.Context, sqlc.ConsumeAgentCompletionParams) (string, error)
	UpsertAgentJob(context.Context, sqlc.UpsertAgentJobParams) (sqlc.UpsertAgentJobRow, error)
	ExpireOtherAgentJobs(context.Context, sqlc.ExpireOtherAgentJobsParams) error
	ConsumeFreshAgentCompletion(context.Context, sqlc.ConsumeFreshAgentCompletionParams) (string, error)
	GetOpenAgentJobForRiverJob(context.Context, sqlc.GetOpenAgentJobForRiverJobParams) (sqlc.GetOpenAgentJobForRiverJobRow, error)
}

func (s *Service) generationMode(ctx context.Context, userID uuid.UUID) (string, error) {
	if q, ok := s.q.(agentStore); ok {
		return q.GetMCPMode(ctx, userID)
	}
	return "server", nil
}

func (s *Service) completeWithAgent(ctx context.Context, userID uuid.UUID, tier Tier, req Request) (Response, error) {
	if req.Interactive {
		return Response{}, &ErrAwaitingAgent{}
	}
	q := s.q.(agentStore)
	riverID, _ := ctx.Value(riverJobKey{}).(int64)
	var schema []byte
	var err error
	if req.JSON != nil {
		schema, err = json.Marshal(req.JSON.Schema)
		if err != nil {
			return Response{}, err
		}
	}

	// Use the caller's prompt for identity so profile or persona edits while a worker is
	// parked do not discard an answer. The queued prompt includes the context at creation.
	payload, err := json.Marshal([]any{req.SubjectID, req.ProjectID, req.System, req.User, json.RawMessage(schema), req.MaxTokens})
	if err != nil {
		return Response{}, err
	}
	hash := sha256.Sum256(payload)
	key := sqlc.ConsumeAgentCompletionParams{UserID: userID, Tier: string(tier), RiverJobID: riverID, Fingerprint: hash[:]}
	consume := func() (Response, error) {
		output, err := q.ConsumeAgentCompletion(ctx, key)
		return Response{Text: output}, err
	}
	if out, err := consume(); !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	kind, title := agentLabel(req.Kind, req.Title)
	if riverID != 0 {
		// Prompts can change between runs of a parked job (fresh web results, new activity).
		// Hand over the reply submitted for this River job anyway, and keep its open job
		// instead of replacing it, so an agent's claim is never expired by a re-run.
		output, err := q.ConsumeFreshAgentCompletion(ctx, sqlc.ConsumeFreshAgentCompletionParams{
			UserID: userID, Tier: string(tier), RiverJobID: riverID, Kind: kind,
		})
		if err == nil {
			return Response{Text: output}, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Response{}, err
		}
		open, err := q.GetOpenAgentJobForRiverJob(ctx, sqlc.GetOpenAgentJobForRiverJobParams{
			UserID: userID, Tier: string(tier), RiverJobID: riverID, Kind: kind,
		})
		if err == nil {
			return Response{}, &ErrAwaitingAgent{JobID: open.ID, CreatedAt: open.CreatedAt}
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Response{}, err
		}
	}
	req = s.withLearningContext(ctx, userID, req)
	job, err := q.UpsertAgentJob(ctx, sqlc.UpsertAgentJobParams{
		UserID: userID, Tier: string(tier), RiverJobID: riverID, Fingerprint: hash[:],
		Kind: kind, Title: title, SubjectID: req.SubjectID, ProjectID: req.ProjectID, SystemPrompt: req.System,
		UserContent: req.User, JsonSchema: schema, MaxTokens: int32(req.MaxTokens),
	})
	if err != nil {
		return Response{}, err
	}
	if job.Status == "done" {
		return consume() // Submission raced with the first lookup.
	}
	if riverID != 0 {
		if err := q.ExpireOtherAgentJobs(ctx, sqlc.ExpireOtherAgentJobsParams{UserID: userID, RiverJobID: riverID, ID: job.ID}); err != nil {
			return Response{}, err
		}
	}
	return Response{}, &ErrAwaitingAgent{JobID: job.ID, CreatedAt: job.CreatedAt}
}

func (s *Service) withLearningContext(ctx context.Context, userID uuid.UUID, req Request) Request {
	if req.MaxTokens > 32 && req.System != "" {
		req.System += coachPersonaPrompt(s.activePersona(ctx, userID))
		req.System += s.learnerMemoryPrompt(ctx, userID, req.ProjectID)
	}
	return req
}

func agentLabel(kind, title string) (string, string) {
	labels := map[string]string{
		"lesson": "ساخت درس", "plan": "ساخت برنامهٔ یادگیری",
		"plan_part_2": "ادامهٔ ساخت برنامهٔ یادگیری (بخش ۲)",
		"plan_part_3": "ادامهٔ ساخت برنامهٔ یادگیری (بخش ۳)",
		"plan_part_4": "ادامهٔ ساخت برنامهٔ یادگیری (بخش ۴)",
		"quiz": "آزمون",
		"cards": "ساخت فلش‌کارت", "exercise": "ساخت تمرین", "examples": "ساخت مثال",
		"memory": "به‌روزرسانی حافظهٔ یادگیرنده", "plan_review": "بازبینی برنامه",
		"translation": "ترجمهٔ سند", "assessment": "آزمون سطح‌سنجی", "review": "بازبینی تمرین",
	}
	label, ok := labels[kind]
	if !ok {
		kind, label = "other", "درخواست مدل"
	}
	if title = strings.TrimSpace(title); title != "" {
		return kind, title
	}
	return kind, label
}
