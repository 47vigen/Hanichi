package ai

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type anthropicProvider struct {
	client anthropic.Client
	model  string
}

func newAnthropic(s Setting, httpClient *http.Client) Provider {
	opts := []option.RequestOption{option.WithAPIKey(s.APIKey), option.WithMaxRetries(1)}
	if httpClient != nil {
		opts = append(opts, option.WithHTTPClient(httpClient))
	}
	if s.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(s.BaseURL))
	}
	return &anthropicProvider{
		client: anthropic.NewClient(opts...),
		model:  s.Model,
	}
}

func (p *anthropicProvider) Complete(ctx context.Context, req Request) (Response, error) {
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: int64(req.MaxTokens),
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.User))},
	}
	if req.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: req.System}}
	}
	if req.JSON != nil {
		// Native structured output (output_config.format). A model or schema the API
		// refuses (400) is retried as plain text: the prompt describes the JSON anyway.
		params.OutputConfig = anthropic.OutputConfigParam{Format: anthropic.JSONOutputFormatParam{Schema: req.JSON.Schema}}
	}
	msg, err := p.client.Messages.New(ctx, params)
	var apiErr *anthropic.Error
	if err != nil && req.JSON != nil && errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest {
		params.OutputConfig = anthropic.OutputConfigParam{}
		msg, err = p.client.Messages.New(ctx, params)
	}
	if err != nil {
		return Response{}, err
	}
	var text strings.Builder
	for _, b := range msg.Content {
		if b.Type == "text" {
			text.WriteString(b.Text)
		}
	}
	return Response{
		Text: text.String(), InputTokens: int(msg.Usage.InputTokens), OutputTokens: int(msg.Usage.OutputTokens),
		Truncated: msg.StopReason == anthropic.StopReasonMaxTokens,
	}, nil
}
