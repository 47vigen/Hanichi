// Package ai is a small provider-agnostic layer over the official LLM SDKs,
// plus per-tier settings resolution and the daily quota for the server's default keys.
package ai

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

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
	TokenHarbor      Kind = "tokenharbor"
	OpenAICompatible Kind = "openai_compatible"
)

func (k Kind) Valid() bool {
	switch k {
	case Anthropic, OpenAI, Google, OpenRouter, TokenHarbor, OpenAICompatible:
		return true
	}
	return false
}

const (
	openRouterBaseURL  = "https://openrouter.ai/api/v1"
	tokenHarborBaseURL = "https://tokenharbor.ai/v1"
)

// Setting is everything needed to reach one model. APIKey is a secret: never log or return it.
type Setting struct {
	Kind    Kind
	Model   string
	BaseURL string
	APIKey  string
}

// JSONSchema asks for a JSON object that matches Schema. Name is a short identifier
// ([A-Za-z0-9_-], at most 64 characters). Providers use their native structured output
// where they have one; the prompt must still describe the JSON, because some endpoints
// ignore or reject the schema and the answer is validated by the caller anyway.
//
// Keep schemas inside the subset every provider accepts: objects with every property
// required and "additionalProperties": false, no numeric or length bounds, and no
// nullable types (use an empty string or -1 as "none").
type JSONSchema struct {
	Name   string
	Schema map[string]any
}

// Request is a single-turn text completion.
type Request struct {
	SubjectID         uuid.UUID // Optional plan or task generation identity.
	Kind              string    // Optional agent job kind.
	Title             string    // Optional display title for an agent job.
	Interactive       bool      // Return an awaiting-agent error without queueing interactive probes.
	BatchContinuation bool      // Server-internal continuation batch (quota already reserved by batch 1).
	ProjectID         uuid.UUID // Optional scope for learner memory.
	System            string
	User              string
	MaxTokens         int
	// JSON, when set, requests structured output (see JSONSchema).
	JSON *JSONSchema
}

type Response struct {
	Text         string
	InputTokens  int
	OutputTokens int
	// Truncated is true when the model stopped because it hit MaxTokens (the text may be cut off).
	Truncated bool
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
	var client *http.Client
	if s.BaseURL != "" {
		client = endpointClient(s.BaseURL, allowPrivate)
	}
	switch s.Kind {
	case Anthropic:
		return newAnthropic(s, client), nil
	case OpenAI, OpenRouter, TokenHarbor, OpenAICompatible:
		return newOpenAI(s, client), nil
	case Google:
		return newGoogle(ctx, s, client)
	}
	return nil, errUnknownProvider
}
