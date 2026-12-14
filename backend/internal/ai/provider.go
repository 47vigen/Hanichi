// Package ai is a small provider-agnostic layer over the official LLM SDKs,
// plus per-tier settings resolution and the daily quota for the server's default keys.
package ai

import "context"

// Tier is the capability level a task asks for; the user (or the server) decides which model serves it.
type Tier string

const (
	Strong Tier = "strong"
	Medium Tier = "medium"
	Weak   Tier = "weak"
)

// Tiers lists every tier in display order.
var Tiers = []Tier{Strong, Medium, Weak}

func (t Tier) Valid() bool { return t == Strong || t == Medium || t == Weak }

// Kind names a provider integration.
type Kind string

const (
	Anthropic        Kind = "anthropic"
	OpenAI           Kind = "openai"
	Google           Kind = "google"
	OpenRouter       Kind = "openrouter"
	OpenAICompatible Kind = "openai_compatible"
)

func (k Kind) Valid() bool {
	switch k {
	case Anthropic, OpenAI, Google, OpenRouter, OpenAICompatible:
		return true
	}
	return false
}

const openRouterBaseURL = "https://openrouter.ai/api/v1"

// Setting is everything needed to reach one model. APIKey is a secret: never log or return it.
type Setting struct {
	Kind    Kind
	Model   string
	BaseURL string
	APIKey  string
}

// Request is a single-turn text completion.
type Request struct {
	System    string
	User      string
	MaxTokens int
}

type Response struct {
	Text         string
	InputTokens  int
	OutputTokens int
}

// Provider is implemented once per SDK.
type Provider interface {
	Complete(ctx context.Context, req Request) (Response, error)
}

// NewProvider builds the SDK client for a setting. Custom endpoints may not reach private addresses.
func NewProvider(ctx context.Context, s Setting) (Provider, error) {
	return newProvider(ctx, s, false)
}

func newProvider(ctx context.Context, s Setting, allowPrivate bool) (Provider, error) {
	switch s.Kind {
	case Anthropic:
		return newAnthropic(s), nil
	case OpenAI, OpenRouter:
		return newOpenAI(s, nil), nil
	case OpenAICompatible:
		return newOpenAI(s, endpointClient(s.BaseURL, allowPrivate)), nil
	case Google:
		return newGoogle(ctx, s)
	}
	return nil, errUnknownProvider
}
