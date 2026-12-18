package ingest

import (
	"fmt"
	"strings"
	"testing"
)

func para(n int, word string) string {
	w := make([]string, n)
	for i := range w {
		w[i] = fmt.Sprintf("%s%d", word, i)
	}
	return strings.Join(w, " ") + "."
}

func TestChunkMarkdownHeadingPaths(t *testing.T) {
	md := strings.Join([]string{
		"# فصل ۲",
		"",
		"## useQuery",
		"",
		para(200, "alpha"),
		"",
		"### Options",
		"",
		para(200, "beta"),
		"",
		"## useMutation",
		"",
		para(200, "gamma"),
	}, "\n")
	chunks := ChunkMarkdown(md, "doc", "")
	if len(chunks) < 2 {
		t.Fatalf("want several chunks, got %d", len(chunks))
	}
	want := []string{"فصل ۲ › useQuery", "فصل ۲ › useMutation"}
	got := map[string]bool{}
	for _, c := range chunks {
		got[c.HeadingPath] = true
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("missing heading path %q in %v", w, got)
		}
	}
	// The chunk under "Options" is long enough to start its own chunk.
	if !got["فصل ۲ › useQuery › Options"] {
		t.Errorf("missing nested path in %v", got)
	}
	for i, c := range chunks {
		if c.Ord != i {
			t.Errorf("chunk %d has ord %d", i, c.Ord)
		}
	}
}

func TestChunkMarkdownSizeBounds(t *testing.T) {
	var parts []string
	for i := 0; i < 40; i++ {
		parts = append(parts, para(120, fmt.Sprintf("w%d_", i)))
	}
	chunks := ChunkMarkdown(strings.Join(parts, "\n\n"), "doc", "")
	if len(chunks) < 4 {
		t.Fatalf("4800 words should give several chunks, got %d", len(chunks))
	}
	total := 0
	for i, c := range chunks {
		w := words(c.Content)
		total += w
		if w > MaxWords {
			t.Errorf("chunk %d has %d words (> %d)", i, w, MaxWords)
		}
		// All but the last chunk reach the target size.
		if i < len(chunks)-1 && w < TargetWords {
			t.Errorf("chunk %d has only %d words", i, w)
		}
	}
	if total != 4800 {
		t.Errorf("words lost or duplicated: %d != 4800", total)
	}
	if chunks[0].HeadingPath != "doc" {
		t.Errorf("fallback heading path = %q", chunks[0].HeadingPath)
	}
}

func TestChunkMarkdownRootAndSmallSections(t *testing.T) {
	md := "# Intro\n\nshort text here.\n\n## Detail\n\nmore short text.\n"
	chunks := ChunkMarkdown(md, "Page", "Intro")
	if len(chunks) != 1 {
		t.Fatalf("small sections stay together, got %d chunks: %+v", len(chunks), chunks)
	}
	if got := chunks[0].HeadingPath; got != "Intro" {
		t.Errorf("path = %q (root equal to the h1 must not repeat)", got)
	}
	chunks = ChunkMarkdown("## Part\n\ntext", "Page", "Site title")
	if got := chunks[0].HeadingPath; got != "Site title › Part" {
		t.Errorf("path = %q", got)
	}
}

func TestChunkMarkdownSplitOnAllHeadings(t *testing.T) {
	md := "### فاز ۱: API\n\nتوضیح کوتاه فاز یک.\n\n### فاز ۲: دیتابیس\n\nتوضیح کوتاه فاز دو.\n\n### فاز ۳: کشینگ\n\nتوضیح کوتاه فاز سه.\n"
	chunks := ChunkMarkdownWithOptions(md, "نقشه راه", "", ChunkOptions{SplitOnAllHeadings: true})
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks (one per short phase), got %d: %+v", len(chunks), chunks)
	}
	want := []string{"فاز ۱: API", "فاز ۲: دیتابیس", "فاز ۳: کشینگ"}
	for i, w := range want {
		if chunks[i].HeadingPath != w {
			t.Errorf("chunk %d headingPath = %q, want %q", i, chunks[i].HeadingPath, w)
		}
	}
}

func TestChunkMarkdownKeepsCodeIntact(t *testing.T) {
	code := "```ts\n# not a heading\nconst a = 1\n\nconst b = 2\n```"
	md := "## Example\n\nintro words\n\n" + code + "\n\nafter"
	chunks := ChunkMarkdown(md, "d", "")
	if len(chunks) != 1 || !strings.Contains(chunks[0].Content, code) {
		t.Fatalf("code block must stay whole: %+v", chunks)
	}
	if chunks[0].HeadingPath != "Example" {
		t.Errorf("path = %q", chunks[0].HeadingPath)
	}
}

func TestChunkMarkdownSplitsOversizedBlocks(t *testing.T) {
	// One 2500-word paragraph with sentences.
	var sb strings.Builder
	for i := 0; i < 250; i++ {
		sb.WriteString(para(10, fmt.Sprintf("s%d_", i)))
		sb.WriteString(" ")
	}
	chunks := ChunkMarkdown(sb.String(), "d", "")
	if len(chunks) < 3 {
		t.Fatalf("got %d chunks", len(chunks))
	}
	total := 0
	for _, c := range chunks {
		if w := words(c.Content); w > MaxWords {
			t.Errorf("chunk has %d words", w)
		} else {
			total += w
		}
	}
	if total != 2500 {
		t.Errorf("words = %d, want 2500", total)
	}

	// An oversized code block keeps fences on every piece.
	var lines []string
	for i := 0; i < 2000; i++ {
		lines = append(lines, fmt.Sprintf("line%d := call(arg%d)", i, i))
	}
	chunks = ChunkMarkdown("```go\n"+strings.Join(lines, "\n")+"\n```", "d", "")
	if len(chunks) < 2 {
		t.Fatalf("got %d chunks", len(chunks))
	}
	for i, c := range chunks {
		if !strings.HasPrefix(c.Content, "```go\n") || !strings.HasSuffix(c.Content, "\n```") {
			t.Errorf("chunk %d lost its fences", i)
		}
		if words(c.Content) > MaxWords {
			t.Errorf("chunk %d too long", i)
		}
	}
}

func TestChunkMarkdownHugeToken(t *testing.T) {
	chunks := ChunkMarkdown(strings.Repeat("x", MaxChars*3), "d", "")
	if len(chunks) < 3 {
		t.Fatalf("got %d chunks", len(chunks))
	}
	for _, c := range chunks {
		if n := len([]rune(c.Content)); n > MaxChars {
			t.Errorf("chunk has %d runes", n)
		}
	}
}

func TestChunkMarkdownEmpty(t *testing.T) {
	if got := ChunkMarkdown("  \n\n", "d", ""); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
	if got := ChunkMarkdown("# Only a heading", "d", ""); len(got) != 0 {
		t.Errorf("a lone heading is not a chunk: %+v", got)
	}
}

func TestLang(t *testing.T) {
	tests := []struct{ in, want string }{
		{"سلام دنیا، این یک متن فارسی است.", "fa"},
		{"Hello world, this is English text.", "en"},
		{"Mostly English with one فارسی word in a long sentence of English words here.", "en"},
		{"```js\nconst x = 'سلام سلام سلام سلام'\n```\nSome English prose after the code.", "en"},
		{"12345 ---", ""},
	}
	for _, tt := range tests {
		if got := Lang(tt.in); got != tt.want {
			t.Errorf("Lang(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestClean(t *testing.T) {
	in := "a\x00b\r\nc\xe2\x80\x8cd\x07e\ffg\xff"
	if got, want := Clean(in), "ab\nc\xe2\x80\x8cde\nfg"; got != want {
		t.Errorf("Clean = %q, want %q", got, want)
	}
}
