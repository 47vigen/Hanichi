package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/openai/openai-go/v3"
	oaiopt "github.com/openai/openai-go/v3/option"
	"google.golang.org/genai"
)

var testSchema = &JSONSchema{Name: "thing", Schema: map[string]any{
	"type": "object", "properties": map[string]any{"n": map[string]any{"type": "integer"}},
	"required": []string{"n"}, "additionalProperties": false,
}}

// recorder serves canned replies and keeps the JSON bodies it received.
type recorder struct {
	mu     sync.Mutex
	bodies []map[string]any
	reply  func(n int, body map[string]any) (int, string)
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	r.mu.Lock()
	r.bodies = append(r.bodies, m)
	n := len(r.bodies)
	r.mu.Unlock()
	status, body := r.reply(n, m)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

const oaiOK = `{"choices":[{"message":{"role":"assistant","content":"{\"n\":1}"}}],"usage":{"prompt_tokens":3,"completion_tokens":4}}`

func TestOpenAICompatibleFallsBackWhenSchemaIsRejected(t *testing.T) {
	rec := &recorder{reply: func(n int, body map[string]any) (int, string) {
		rf, _ := body["response_format"].(map[string]any)
		if rf != nil {
			return 400, `{"error":{"message":"response_format not supported"}}`
		}
		return 200, oaiOK
	}}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	p, err := newProvider(context.Background(), Setting{Kind: OpenAICompatible, Model: "m", BaseURL: srv.URL, APIKey: "k"}, true)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.Complete(context.Background(), Request{User: "u", MaxTokens: 100, JSON: testSchema})
	if err != nil || res.Text != `{"n":1}` || res.OutputTokens != 4 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if len(rec.bodies) != 3 {
		t.Fatalf("calls = %d, want schema → json_object → plain", len(rec.bodies))
	}
	rf := rec.bodies[0]["response_format"].(map[string]any)
	js := rf["json_schema"].(map[string]any)
	if rf["type"] != "json_schema" || js["name"] != "thing" || js["strict"] != true || js["schema"] == nil {
		t.Errorf("first response_format = %v", rf)
	}
	if rf := rec.bodies[1]["response_format"].(map[string]any); rf["type"] != "json_object" {
		t.Errorf("second response_format = %v", rf)
	}
	if _, has := rec.bodies[2]["response_format"]; has {
		t.Errorf("third request still has response_format")
	}
}

func TestOpenAIStrictSchemaIsNotRetriedWithoutSchema(t *testing.T) {
	rec := &recorder{reply: func(int, map[string]any) (int, string) { return 400, `{"error":{"message":"bad"}}` }}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	p := &openAIProvider{client: openai.NewClient(oaiopt.WithAPIKey("k"), oaiopt.WithBaseURL(srv.URL), oaiopt.WithMaxRetries(0)), model: "m", kind: OpenAI}
	if _, err := p.Complete(context.Background(), Request{User: "u", MaxTokens: 10, JSON: testSchema}); err == nil {
		t.Fatal("want the 400 to surface")
	}
	if len(rec.bodies) != 1 {
		t.Errorf("calls = %d, want 1 (OpenAI proper does not downgrade)", len(rec.bodies))
	}
}

func TestAnthropicSendsOutputFormatAndFallsBack(t *testing.T) {
	rec := &recorder{reply: func(n int, body map[string]any) (int, string) {
		if oc, _ := body["output_config"].(map[string]any); oc != nil {
			return 400, `{"type":"error","error":{"type":"invalid_request_error","message":"schema too complex"}}`
		}
		return 200, `{"id":"m","type":"message","role":"assistant","model":"x","content":[{"type":"text","text":"{\"n\":1}"}],"stop_reason":"end_turn","usage":{"input_tokens":5,"output_tokens":6}}`
	}}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	p := &anthropicProvider{client: anthropic.NewClient(option.WithAPIKey("k"), option.WithBaseURL(srv.URL), option.WithMaxRetries(0)), model: "claude-x"}
	res, err := p.Complete(context.Background(), Request{System: "s", User: "u", MaxTokens: 100, JSON: testSchema})
	if err != nil || res.Text != `{"n":1}` || res.InputTokens != 5 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if len(rec.bodies) != 2 {
		t.Fatalf("calls = %d", len(rec.bodies))
	}
	f := rec.bodies[0]["output_config"].(map[string]any)["format"].(map[string]any)
	if f["type"] != "json_schema" || f["schema"] == nil {
		t.Errorf("output_config.format = %v", f)
	}
	if _, has := rec.bodies[1]["output_config"]; has {
		t.Errorf("fallback request still has output_config")
	}
}

func TestGoogleSendsJSONMode(t *testing.T) {
	rec := &recorder{reply: func(int, map[string]any) (int, string) {
		return 200, `{"candidates":[{"content":{"role":"model","parts":[{"text":"{\"n\":1}"}]}}],"usageMetadata":{"promptTokenCount":2,"candidatesTokenCount":3}}`
	}}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	c, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey: "k", Backend: genai.BackendGeminiAPI, HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := &googleProvider{client: c, model: "gemini-x"}
	res, err := p.Complete(context.Background(), Request{User: "u", MaxTokens: 100, JSON: testSchema})
	if err != nil || res.Text != `{"n":1}` {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	gc, _ := rec.bodies[0]["generationConfig"].(map[string]any)
	if gc["responseMimeType"] != "application/json" || gc["responseJsonSchema"] == nil {
		t.Errorf("generationConfig = %v", gc)
	}
	if !strings.Contains(string(mustJSON(rec.bodies[0])), `"additionalProperties"`) {
		t.Errorf("schema not forwarded")
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
