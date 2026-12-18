package textnorm

import (
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"كتابخواني": "کتابخوانی",
		"می‌خوام":   "میخوام",
		"سلامَ":     "سلام",
		"ســلام":    "سلام",
		"React ۱۲٣": "react 123",
		"مدرسة":     "مدرسه",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGoalAndURLWords(t *testing.T) {
	if got := Goal("https://www.react.dev/learn"); got != "react dev learn" {
		t.Errorf("Goal url = %q", got)
	}
	if got := Goal("  می‌خوام   React رو یاد بگیرم! "); got != "میخوام react رو یاد بگیرم" {
		t.Errorf("Goal text = %q", got)
	}
	if got := URLWords("https://tanstack.com/query/latest"); !slices.Equal(got, []string{"tanstack", "query"}) {
		t.Errorf("URLWords = %v", got)
	}
	if URLWords("React") != nil {
		t.Error("plain text is not a URL")
	}
}

func TestUnwrapEscapedMarkdown(t *testing.T) {
	// Exact double-JSON-encoded lesson shape from MCP agent.
	raw := `"# Idempotency چیست؟\n\nفرض کن...\n\n## تعریف ساده\n\n` + "```http\\nPUT /users/5\\n{ \\\"name\\\": \\\"Sara\\\" }\\n```\""
	got := UnwrapEscapedMarkdown(raw)
	want := "# Idempotency چیست؟\n\nفرض کن...\n\n## تعریف ساده\n\n```http\nPUT /users/5\n{ \"name\": \"Sara\" }\n```"
	if got != want {
		t.Fatalf("double-encoded:\ngot:  %q\nwant: %q", got, want)
	}

	// Unquoted text with literal \n escapes and no real newlines.
	unquoted := `# Title\n\nParagraph 1\n\n## Section 2\n\n{ \"ok\": true }`
	if got := UnwrapEscapedMarkdown(unquoted); got != "# Title\n\nParagraph 1\n\n## Section 2\n\n{ \"ok\": true }" {
		t.Fatalf("unquoted escaped: %q", got)
	}

	// Normal Markdown and normal quoted one-liners must stay untouched.
	normal := "# Title\n\nUse `\\n` for newline."
	if got := UnwrapEscapedMarkdown(normal); got != normal {
		t.Fatalf("normal markdown changed: %q", got)
	}
	quote := `"Hello world"`
	if got := UnwrapEscapedMarkdown(quote); got != quote {
		t.Fatalf("plain quote changed: %q", got)
	}
}
