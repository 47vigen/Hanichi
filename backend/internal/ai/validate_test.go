package ai

import (
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestNormalizeBaseURL(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"https://api.example.com/v1", "https://api.example.com/v1", false},
		{"https://api.example.com/v1/", "https://api.example.com/v1", false},
		{"  https://api.example.com  ", "https://api.example.com", false},
		{"http://localhost:11434/v1", "http://localhost:11434/v1", false},
		{"http://127.0.0.1:8000", "http://127.0.0.1:8000", false},
		{"http://example.com/v1", "", true},
		{"http://localhost.evil.com", "", true},
		{"ftp://example.com", "", true},
		{"https://user:pass@example.com", "", true},
		{"https://example.com/v1?x=1", "", true},
		{"example.com/v1", "", true},
		{"https://", "", true},
		{"", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := normalizeBaseURL(tt.in)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %q, %v; want %q, wantErr %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestValidateSave(t *testing.T) {
	key := "sk-abcdefghij"
	anth := &storedKey{Kind: Anthropic}
	compat := &storedKey{Kind: OpenAICompatible, BaseURL: "https://llm.example.com/v1"}

	tests := []struct {
		name       string
		in         SaveInput
		stored     *storedKey
		wantErr    bool
		wantKey    bool // returned input carries a new key
		wantBaseNN bool // returned input carries a base URL
	}{
		{"new anthropic key", SaveInput{Kind: Anthropic, Model: "claude-opus-5-5", APIKey: &key}, nil, false, true, false},
		{"unknown provider", SaveInput{Kind: "foo", Model: "m", APIKey: &key}, nil, true, false, false},
		{"empty model", SaveInput{Kind: OpenAI, Model: "  ", APIKey: &key}, nil, true, false, false},
		{"model too long", SaveInput{Kind: OpenAI, Model: strings.Repeat("m", 121), APIKey: &key}, nil, true, false, false},
		{"short key", SaveInput{Kind: OpenAI, Model: "m", APIKey: ptr("short")}, nil, true, false, false},
		{"key too long", SaveInput{Kind: OpenAI, Model: "m", APIKey: ptr(strings.Repeat("k", 401))}, nil, true, false, false},
		{"key trimmed", SaveInput{Kind: OpenAI, Model: "m", APIKey: ptr("  sk-abcdefghij\n")}, nil, false, true, false},
		{"no key and nothing stored", SaveInput{Kind: Anthropic, Model: "m"}, nil, true, false, false},
		{"blank key and nothing stored", SaveInput{Kind: Anthropic, Model: "m", APIKey: ptr("  ")}, nil, true, false, false},
		{"omit key, same provider", SaveInput{Kind: Anthropic, Model: "claude-haiku-5-5"}, anth, false, false, false},
		{"omit key, provider changed", SaveInput{Kind: OpenAI, Model: "m"}, anth, true, false, false},
		{"compatible needs base url", SaveInput{Kind: OpenAICompatible, Model: "m", APIKey: &key}, nil, true, false, false},
		{"compatible http remote", SaveInput{Kind: OpenAICompatible, Model: "m", APIKey: &key, BaseURL: ptr("http://llm.example.com")}, nil, true, false, false},
		{"compatible https", SaveInput{Kind: OpenAICompatible, Model: "m", APIKey: &key, BaseURL: ptr("https://llm.example.com/v1/")}, nil, false, true, true},
		{"compatible http localhost", SaveInput{Kind: OpenAICompatible, Model: "m", APIKey: &key, BaseURL: ptr("http://localhost:1234/v1")}, nil, false, true, true},
		{"compatible omit key, same url", SaveInput{Kind: OpenAICompatible, Model: "m2", BaseURL: ptr("https://llm.example.com/v1")}, compat, false, false, true},
		{"compatible omit key, url changed", SaveInput{Kind: OpenAICompatible, Model: "m", BaseURL: ptr("https://other.example.com")}, compat, true, false, false},
		{"optional base url for openai", SaveInput{Kind: OpenAI, Model: "m", APIKey: &key, BaseURL: ptr("https://proxy.example.com/v1/")}, nil, false, true, true},
		{"optional base url for anthropic", SaveInput{Kind: Anthropic, Model: "m", APIKey: &key, BaseURL: ptr("https://anthropic-proxy.example.com")}, nil, false, true, true},
		{"optional base url for google", SaveInput{Kind: Google, Model: "gemini-2.5-pro", APIKey: &key, BaseURL: ptr("https://gemini-proxy.example.com")}, nil, false, true, true},
		{"invalid optional base url rejected", SaveInput{Kind: OpenAI, Model: "m", APIKey: &key, BaseURL: ptr("http://bad")}, nil, true, false, false},
		{"omit key when adding custom url fails", SaveInput{Kind: Anthropic, Model: "m", BaseURL: ptr("https://proxy.example.com")}, anth, true, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateSave(tt.in, tt.stored)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				if _, ok := err.(*ValidationError); !ok {
					t.Fatalf("want *ValidationError, got %T", err)
				}
				return
			}
			if (got.APIKey != nil) != tt.wantKey || (got.BaseURL != nil) != tt.wantBaseNN {
				t.Fatalf("key set=%v base set=%v; want %v, %v", got.APIKey != nil, got.BaseURL != nil, tt.wantKey, tt.wantBaseNN)
			}
			if got.APIKey != nil && *got.APIKey != strings.TrimSpace(*got.APIKey) {
				t.Fatal("key not trimmed")
			}
		})
	}
}

func TestKeyHint(t *testing.T) {
	tests := map[string]string{"sk-abcdefgh1234": "…1234", "abc": "…abc", "": "…"}
	for in, want := range tests {
		if got := keyHint(in); got != want {
			t.Errorf("keyHint(%q) = %q, want %q", in, got, want)
		}
	}
}
