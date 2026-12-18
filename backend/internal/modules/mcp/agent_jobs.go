package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/textnorm"
)

const maxAgentReply = 512 * 1024

var (
	errAgentOutput = errors.New("پاسخ باید مطابق طرح JSON درخواست باشد و از ۵۱۲ کیلوبایت بیشتر نباشد.")
	errAgentClosed = errors.New("این درخواست دیگر منتظر پاسخ نیست.")
)

func (s *Service) ListJobs(ctx context.Context, userID uuid.UUID) ([]api.AgentJob, error) {
	if err := s.q.ExpireInactiveAgentJobs(ctx, userID); err != nil {
		return nil, err
	}
	rows, err := s.q.ListOpenAgentJobs(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]api.AgentJob, 0, len(rows))
	for _, row := range rows {
		job := api.AgentJob{Id: row.ID, Kind: api.AgentJobKind(row.Kind), Title: row.Title,
			CreatedAt: row.CreatedAt, ClaimedAt: row.ClaimedAt}
		if id, err := uuid.Parse(row.ProjectID); err == nil {
			job.ProjectId = &id
		}
		if row.ProjectTitle.Valid {
			job.ProjectTitle = &row.ProjectTitle.String
		}
		out = append(out, job)
	}
	return out, nil
}

type AgentInstructions struct {
	ID           uuid.UUID       `json:"id"`
	Kind         string          `json:"kind"`
	Title        string          `json:"title"`
	PageURL      string          `json:"pageUrl,omitempty"`
	Instructions string          `json:"instructions"`
	Input        string          `json:"input"`
	JSONSchema   json.RawMessage `json:"jsonSchema"`
	MaxTokens    int32           `json:"maxTokens"`
}

func (s *Service) appBaseURL() string {
	return strings.TrimRight(strings.TrimSuffix(s.url, "/mcp"), "/")
}

func (s *Service) jobPageURL(kind, projectID, subjectID string) string {
	base := s.appBaseURL()
	if base == "" {
		return ""
	}
	hasProject := projectID != ""
	hasSubject := subjectID != ""
	switch kind {
	case "assessment":
		if hasProject {
			return base + "/projects/" + projectID + "/assessment"
		}
	case "plan":
		if hasProject {
			return base + "/projects/" + projectID
		}
	case "lesson", "examples":
		if hasSubject {
			return base + "/tasks/" + subjectID
		}
		if hasProject {
			return base + "/projects/" + projectID
		}
	case "quiz":
		if hasProject {
			return base + "/projects/" + projectID + "/quiz"
		}
	case "cards":
		if hasProject {
			return base + "/projects/" + projectID + "/cards"
		}
	case "exercise":
		if hasSubject {
			return base + "/exercises/" + subjectID
		}
		if hasProject {
			return base + "/projects/" + projectID + "/exercises"
		}
	case "review":
		if hasProject {
			return base + "/projects/" + projectID + "/exercises"
		}
	case "plan_review":
		if hasProject && hasSubject {
			return base + "/projects/" + projectID + "/reviews/" + subjectID
		}
	case "translation":
		if hasProject && hasSubject {
			return base + "/projects/" + projectID + "/documents/" + subjectID
		}
	case "memory":
		return base + "/memory"
	}
	if hasProject {
		return base + "/projects/" + projectID
	}
	return base + "/"
}

func (s *Service) ClaimJob(ctx context.Context, userID, jobID uuid.UUID) (AgentInstructions, error) {
	if err := s.q.ExpireInactiveAgentJobs(ctx, userID); err != nil {
		return AgentInstructions{}, err
	}
	row, err := s.q.ClaimAgentJob(ctx, sqlc.ClaimAgentJobParams{ID: jobID, UserID: userID})
	if err != nil {
		return AgentInstructions{}, err
	}
	schema := json.RawMessage(row.JsonSchema)
	if len(schema) == 0 {
		schema = json.RawMessage(`{"type":"string"}`)
	}
	return AgentInstructions{ID: row.ID, Kind: row.Kind, Title: row.Title,
		PageURL: s.jobPageURL(row.Kind, row.ProjectID, row.SubjectID),
		Instructions: row.SystemPrompt, Input: row.UserContent, JSONSchema: schema, MaxTokens: row.MaxTokens}, nil
}

func validateAgentOutput(schema, raw json.RawMessage) (string, error) {
	if len(raw) == 0 || len(raw) > maxAgentReply {
		return "", errAgentOutput
	}
	if len(schema) == 0 {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil || strings.TrimSpace(text) == "" || strings.ContainsRune(text, 0) {
			return "", errAgentOutput
		}
		text = textnorm.UnwrapEscapedMarkdown(text)
		if strings.TrimSpace(text) == "" {
			return "", errAgentOutput
		}
		return text, nil
	}
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		return "", errors.New("invalid stored agent schema")
	}
	compiler := jsonschema.NewCompiler()
	const schemaID = "urn:hanichi:agent-output"
	if err := compiler.AddResource(schemaID, document); err != nil {
		return "", errors.New("invalid stored agent schema")
	}
	validator, err := compiler.Compile(schemaID)
	if err != nil {
		return "", errors.New("invalid stored agent schema")
	}
	reply, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil || validator.Validate(reply) != nil {
		return "", errAgentOutput
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return "", errAgentOutput
	}
	return compact.String(), nil
}

func (s *Service) SubmitJob(ctx context.Context, userID, jobID uuid.UUID, raw json.RawMessage) (string, error) {
	if err := s.q.ExpireInactiveAgentJobs(ctx, userID); err != nil {
		return "", err
	}
	var pageURL string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		job, err := q.LockAgentJob(ctx, sqlc.LockAgentJobParams{ID: jobID, UserID: userID})
		if err != nil {
			return err
		}
		pageURL = s.jobPageURL(job.Kind, job.ProjectID, job.SubjectID)
		if job.Status != "pending" && job.Status != "claimed" && job.Status != "done" {
			return errAgentClosed
		}
		output, err := validateAgentOutput(job.JsonSchema, raw)
		if err != nil {
			return err
		}
		if job.Status == "done" {
			stored, err := q.GetSubmittedAgentOutput(ctx, jobID)
			if err == nil && stored != output {
				return errAgentClosed
			}
			return err
		}
		if err := q.InsertAgentCompletion(ctx, sqlc.InsertAgentCompletionParams{JobID: jobID, Output: output}); err != nil {
			return err
		}
		if err := q.FinishAgentJob(ctx, sqlc.FinishAgentJobParams{ID: jobID, UserID: userID}); err != nil {
			return err
		}
		if job.RiverJobID > 0 {
			return s.jobs.ResumeAgentJob(ctx, tx, job.RiverJobID)
		}
		return nil
	})
	return pageURL, err
}
