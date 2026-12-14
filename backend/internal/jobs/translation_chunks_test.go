package jobs

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTranslationChunks(t *testing.T) {
	first := strings.Repeat("متن ", 750) + "\r\n\r\n"
	second := "## Heading\n" + strings.Repeat("Text ", 600) + "\n"
	fenced := "~~~~go\n" + strings.Repeat("line of code\n", 350) + "\n~~~\n# Still code\n\n" + strings.Repeat("more code\n", 180) + "~~~~\n"
	quoted := "> ````\n>\n> " + strings.Repeat("code ", 1300) + "\n>\n> ```\n>\n> ````\n"
	third := "\n## Next heading\n" + strings.Repeat("More text. ", 270)

	for _, tc := range []struct {
		name, source string
		want         []string
		oversized    string
	}{
		{name: "paragraphs", source: first + second, want: []string{first, second}},
		{name: "headings", source: second + third[1:], want: []string{second, third[1:]}},
		{name: "fence markers and blank lines", source: first + fenced + third, want: []string{first, fenced + "\n", third[1:]}, oversized: fenced},
		{name: "nested fence", source: first + quoted + third, want: []string{first, quoted + "\n", third[1:]}, oversized: quoted},
		{name: "unclosed fence", source: first + "```\n\n" + third + second, want: []string{first, "```\n\n" + third + second}, oversized: "```"},
		{name: "empty document"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chunks := translationChunks(tc.source)
			if strings.Join(chunks, "") != tc.source {
				t.Fatal("joining chunks changed the source")
			}
			if !slices.Equal(chunks, tc.want) {
				t.Errorf("chunk lengths = %v, want %v", chunkLengths(chunks), chunkLengths(tc.want))
			}
			for _, chunk := range chunks {
				if size := utf8.RuneCountInString(chunk); size > translationChunkSize &&
					(tc.oversized == "" || !strings.Contains(chunk, tc.oversized)) {
					t.Errorf("chunk of %d characters exceeds the target", size)
				}
			}
		})
	}
}

func chunkLengths(chunks []string) []int {
	lengths := make([]int, len(chunks))
	for i, chunk := range chunks {
		lengths[i] = utf8.RuneCountInString(chunk)
	}
	return lengths
}

func TestTranslationCodeOnly(t *testing.T) {
	for _, source := range []string{"\n\n", "~~~ts\nconst n = 1;\n~~~\n", "    indent()\n", "`inline()` `more()`", "> ```\n> a\n> ```\n"} {
		if !translationCodeOnly(source) {
			t.Errorf("expected code only for %q", source)
		}
	}
	if translationCodeOnly("# Heading\n\n```\nf()\n```\n") {
		t.Error("prose with a code fence needs translation")
	}
}
