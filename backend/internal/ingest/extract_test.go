package ingest

import (
	"net/url"
	"strings"
	"testing"
)

func TestParsePageFallbackOnLandingPage(t *testing.T) {
	raw := `<!doctype html><html lang="en"><head>
<title>Token Harbor - One API for AI models</title>
<meta name="description" content="One OpenAI-compatible API for GPT, Claude, Gemini, DeepSeek and more with encrypted keys and automatic failover.">
</head><body>
<header><nav><a href="/docs">Docs</a><a href="/pricing">Pricing</a></nav></header>
<main>
  <section>
    <h1>Token Harbor</h1>
    <div>One API for the world's leading AI models.</div>
    <div><span>Anthropic</span> <span>OpenAI</span> <span>Gemini</span></div>
    <div>Connect your coding agent in one command and route requests with automatic failover.</div>
  </section>
</main>
<footer><p>Copyright 2026</p></footer>
<script>console.log("should not appear");</script>
</body></html>`

	u, _ := url.Parse("https://tokenharbor.ai/")
	got, err := ParsePage([]byte(raw), u, "text/html; charset=utf-8")
	if err != nil {
		t.Fatalf("ParsePage failed: %v", err)
	}
	if !strings.Contains(got.Markdown, "One API for the world's leading AI models") {
		t.Errorf("expected hero content in markdown, got:\n%s", got.Markdown)
	}
	if strings.Contains(got.Markdown, "should not appear") || strings.Contains(got.Markdown, "Copyright 2026") {
		t.Errorf("boilerplate leaked into markdown:\n%s", got.Markdown)
	}
	if len(got.Links) < 2 {
		t.Errorf("expected links to be preserved, got %d", len(got.Links))
	}
}

func TestParsePagePlainMarkdown(t *testing.T) {
	raw := "# Token Harbor Docs\n\nToken Harbor exposes one OpenAI-compatible endpoint for GPT, Claude, Gemini, and DeepSeek models with automatic failover.\n"
	u, _ := url.Parse("https://tokenharbor.ai/llms.txt")
	got, err := ParsePage([]byte(raw), u, "text/plain; charset=utf-8")
	if err != nil {
		t.Fatalf("ParsePage plain markdown failed: %v", err)
	}
	if got.Title != "Token Harbor Docs" {
		t.Errorf("title = %q, want %q", got.Title, "Token Harbor Docs")
	}
	if !strings.Contains(got.Markdown, "automatic failover") {
		t.Errorf("unexpected markdown: %s", got.Markdown)
	}
}
