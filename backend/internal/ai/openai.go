package ai

import (
	"context"
	"net/http"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// openAIProvider also serves OpenRouter and any OpenAI-compatible endpoint.
type openAIProvider struct {
	client openai.Client
	model  string
	kind   Kind
}

func newOpenAI(s Setting, httpClient *http.Client) Provider {
	opts := []option.RequestOption{option.WithAPIKey(s.APIKey), option.WithMaxRetries(1)}
	if httpClient != nil {
		opts = append(opts, option.WithHTTPClient(httpClient))
	}
	switch s.Kind {
	case OpenRouter:
		opts = append(opts, option.WithBaseURL(openRouterBaseURL))
	case OpenAICompatible:
		opts = append(opts, option.WithBaseURL(s.BaseURL))
	}
	return &openAIProvider{client: openai.NewClient(opts...), model: s.Model, kind: s.Kind}
}

func (p *openAIProvider) Complete(ctx context.Context, req Request) (Response, error) {
	var msgs []openai.ChatCompletionMessageParamUnion
	if req.System != "" {
		msgs = append(msgs, openai.SystemMessage(req.System))
	}
	msgs = append(msgs, openai.UserMessage(req.User))

	params := openai.ChatCompletionNewParams{Model: p.model, Messages: msgs}
	if p.kind == OpenAICompatible {
		// Most third-party servers only know the classic parameter.
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	} else {
		params.MaxCompletionTokens = openai.Int(int64(req.MaxTokens))
	}
	res, err := p.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return Response{}, err
	}
	out := Response{InputTokens: int(res.Usage.PromptTokens), OutputTokens: int(res.Usage.CompletionTokens)}
	if len(res.Choices) > 0 {
		out.Text = res.Choices[0].Message.Content
	}
	return out, nil
}
