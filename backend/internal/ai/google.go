package ai

import (
	"context"
	"errors"
	"net/http"

	"google.golang.org/genai"
)

type googleProvider struct {
	client *genai.Client
	model  string
}

func newGoogle(ctx context.Context, s Setting, httpClient *http.Client) (Provider, error) {
	cfg := &genai.ClientConfig{APIKey: s.APIKey, Backend: genai.BackendGeminiAPI}
	if httpClient != nil {
		cfg.HTTPClient = httpClient
	}
	if s.BaseURL != "" {
		cfg.HTTPOptions = genai.HTTPOptions{BaseURL: s.BaseURL}
	}
	c, err := genai.NewClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &googleProvider{client: c, model: s.Model}, nil
}

func (p *googleProvider) Complete(ctx context.Context, req Request) (Response, error) {
	cfg := &genai.GenerateContentConfig{MaxOutputTokens: int32(req.MaxTokens)}
	if req.System != "" {
		cfg.SystemInstruction = genai.NewContentFromText(req.System, genai.RoleUser)
	}
	if req.JSON != nil {
		cfg.ResponseMIMEType = "application/json"
		cfg.ResponseJsonSchema = req.JSON.Schema
	}
	res, err := p.client.Models.GenerateContent(ctx, p.model, genai.Text(req.User), cfg)
	var apiErr genai.APIError
	if err != nil && req.JSON != nil && errors.As(err, &apiErr) && apiErr.Code == http.StatusBadRequest {
		// The schema was refused (Gemini supports only part of JSON Schema): keep JSON mode, drop the schema.
		cfg.ResponseJsonSchema = nil
		res, err = p.client.Models.GenerateContent(ctx, p.model, genai.Text(req.User), cfg)
	}
	if err != nil {
		return Response{}, err
	}
	out := Response{Text: res.Text()}
	if len(res.Candidates) > 0 {
		out.Truncated = res.Candidates[0].FinishReason == genai.FinishReasonMaxTokens
	}
	if u := res.UsageMetadata; u != nil {
		out.InputTokens = int(u.PromptTokenCount)
		out.OutputTokens = int(u.CandidatesTokenCount + u.ThoughtsTokenCount)
	}
	return out, nil
}
