package ai

import (
	"context"
	"errors"
	"net/http"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

// openAIProvider also serves OpenRouter, Token Harbor and any OpenAI-compatible endpoint.
type openAIProvider struct {
	client       openai.Client
	model        string
	kind         Kind
	hasCustomURL bool
}

func newOpenAI(s Setting, httpClient *http.Client) Provider {
	opts := []option.RequestOption{option.WithAPIKey(s.APIKey), option.WithMaxRetries(1)}
	if httpClient != nil {
		opts = append(opts, option.WithHTTPClient(httpClient))
	}
	if s.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(s.BaseURL))
	} else {
		switch s.Kind {
		case OpenRouter:
			opts = append(opts, option.WithBaseURL(openRouterBaseURL))
		case TokenHarbor:
			opts = append(opts, option.WithBaseURL(tokenHarborBaseURL))
		}
	}
	return &openAIProvider{client: openai.NewClient(opts...), model: s.Model, kind: s.Kind, hasCustomURL: s.BaseURL != ""}
}

type jsonMode int

const (
	modeSchema jsonMode = iota // response_format json_schema, strict
	modeObject                 // response_format json_object
	modePlain                  // nothing; the prompt asks for JSON
)

// jsonModes lists the response formats to try in order. OpenAI itself supports strict
// json_schema, so a rejection there is a real error. Routers and third-party servers often
// do not, so they fall back to json_object and then to plain text.
func (p *openAIProvider) jsonModes(req Request) []jsonMode {
	switch {
	case req.JSON == nil:
		return []jsonMode{modePlain}
	case p.kind == OpenAI && !p.hasCustomURL:
		return []jsonMode{modeSchema}
	}
	return []jsonMode{modeSchema, modeObject, modePlain}
}

func (p *openAIProvider) Complete(ctx context.Context, req Request) (Response, error) {
	var msgs []openai.ChatCompletionMessageParamUnion
	if req.System != "" {
		msgs = append(msgs, openai.SystemMessage(req.System))
	}
	msgs = append(msgs, openai.UserMessage(req.User))

	modes := p.jsonModes(req)
	var lastErr error
	for i, mode := range modes {
		params := openai.ChatCompletionNewParams{Model: p.model, Messages: msgs}
		if p.kind == OpenAICompatible || p.kind == TokenHarbor {
			// Most third-party servers only know the classic parameter.
			params.MaxTokens = openai.Int(int64(req.MaxTokens))
		} else {
			params.MaxCompletionTokens = openai.Int(int64(req.MaxTokens))
		}
		switch mode {
		case modeSchema:
			params.ResponseFormat = openai.ChatCompletionNewParamsResponseFormatUnion{
				OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
					Name: req.JSON.Name, Strict: openai.Bool(true), Schema: req.JSON.Schema,
				}},
			}
		case modeObject:
			params.ResponseFormat = openai.ChatCompletionNewParamsResponseFormatUnion{OfJSONObject: &shared.ResponseFormatJSONObjectParam{}}
		}
		res, err := p.client.Chat.Completions.New(ctx, params)
		if err != nil {
			lastErr = err
			if i < len(modes)-1 && rejectedFormat(err) {
				continue
			}
			return Response{}, err
		}
		out := Response{InputTokens: int(res.Usage.PromptTokens), OutputTokens: int(res.Usage.CompletionTokens)}
		if len(res.Choices) > 0 {
			out.Text = res.Choices[0].Message.Content
			out.Truncated = res.Choices[0].FinishReason == "length"
		}
		return out, nil
	}
	return Response{}, lastErr
}

// rejectedFormat reports whether the endpoint refused the request itself (400/422),
// which is how servers answer an unsupported response_format.
func rejectedFormat(err error) bool {
	var o *openai.Error
	return errors.As(err, &o) && (o.StatusCode == http.StatusBadRequest || o.StatusCode == http.StatusUnprocessableEntity)
}
