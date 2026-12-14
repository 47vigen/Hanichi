package ai

import (
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v3"
)

type CatalogModel struct {
	ID    string
	Label string
	Tiers []Tier
}

type CatalogProvider struct {
	ID              Kind
	Name            string
	RequiresBaseURL bool
	KeyURL          string // empty when there is no single place to get a key
	Models          []CatalogModel
}

// Catalog is the suggestion list shown in settings; any model id is accepted.
// Only ids that appear as constants in the official SDKs (or that the product plan
// names) are listed. Google and OpenRouter are empty because their ids could not be
// verified from an SDK, and OpenRouter slugs are not derivable from provider ids.
var Catalog = []CatalogProvider{
	{
		// One key for many vendors' models through an OpenAI-compatible API (ids from its /v1/models).
		ID: TokenHarbor, Name: "Token Harbor", KeyURL: "https://tokenharbor.ai/",
		Models: []CatalogModel{
			{"muse-ember-1.1:free", "Muse Ember 1.1 (رایگان)", []Tier{Strong, Medium, Weak}},
			{"claude-opus-5.5", "Claude Opus 5.5", []Tier{Strong}},
			{"gpt-6.2-sol", "GPT-6.2 Sol", []Tier{Strong}},
			{"claude-sonnet-5.5", "Claude Sonnet 5.5", []Tier{Strong, Medium}},
			{"gemini-4-neon", "Gemini 4 Neon", []Tier{Medium}},
			{"kimi-k3.1-pro", "Kimi K3.1 Pro", []Tier{Medium}},
			{"qwen4-max", "Qwen 4 Max", []Tier{Medium}},
			{"claude-haiku-5.5", "Claude Haiku 5.5", []Tier{Weak}},
			{"deepseek-v4.1-flash:free", "DeepSeek V4.1 Flash (رایگان)", []Tier{Weak}},
			{"gemini-3.8-flash", "Gemini 3.8 Flash", []Tier{Weak}},
		},
	},
	{
		ID: Anthropic, Name: "Anthropic", KeyURL: "https://console.anthropic.com/settings/keys",
		Models: []CatalogModel{
			{string(anthropic.ModelClaudeOpus5_5), "Claude Opus 5.5", []Tier{Strong}},
			{string(anthropic.ModelClaudeSonnet5_5), "Claude Sonnet 5.5", []Tier{Medium}},
			{string(anthropic.ModelClaudeHaiku5_5), "Claude Haiku 5.5", []Tier{Weak}},
		},
	},
	{
		ID: OpenAI, Name: "OpenAI", KeyURL: "https://platform.openai.com/api-keys",
		Models: []CatalogModel{
			{openai.ChatModelGPT6Astra, "GPT-6 Astra", []Tier{Strong}},
			{openai.ChatModelGPT6_1Sol, "GPT-6.1 Sol", []Tier{Medium}},
			{openai.ChatModelGPT6_1Terra, "GPT-6.1 Terra", []Tier{Medium}},
			{openai.ChatModelGPT6Luna, "GPT-6 Luna", []Tier{Weak}},
		},
	},
	{ID: Google, Name: "Google Gemini", KeyURL: "https://aistudio.google.com/apikey", Models: []CatalogModel{}},
	{ID: OpenRouter, Name: "OpenRouter", KeyURL: "https://openrouter.ai/keys", Models: []CatalogModel{}},
	{ID: OpenAICompatible, Name: "سازگار با OpenAI", RequiresBaseURL: true, Models: []CatalogModel{}},
}
