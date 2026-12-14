package ai

import (
	"context"

	"google.golang.org/genai"
)

type googleProvider struct {
	client *genai.Client
	model  string
}

func newGoogle(ctx context.Context, s Setting) (Provider, error) {
	c, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: s.APIKey, Backend: genai.BackendGeminiAPI})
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
	res, err := p.client.Models.GenerateContent(ctx, p.model, genai.Text(req.User), cfg)
	if err != nil {
		return Response{}, err
	}
	out := Response{Text: res.Text()}
	if u := res.UsageMetadata; u != nil {
		out.InputTokens = int(u.PromptTokenCount)
		out.OutputTokens = int(u.CandidatesTokenCount + u.ThoughtsTokenCount)
	}
	return out, nil
}
