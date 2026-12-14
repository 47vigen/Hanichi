package ingest

import (
	"strings"
	"unicode"
)

// Clean makes text safe for Postgres and for display: valid UTF-8, no NUL or other control
// characters (newlines and tabs stay), LF line endings.
func Clean(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r == '\f' || r == '\v':
			return '\n'
		case unicode.IsControl(r) || r == 0xFEFF || r == 0x2028 || r == 0x2029:
			return -1
		}
		return r
	}, s)
}

// Lang guesses the main language from the share of Arabic-script letters: "fa" when they
// make up at least 30% of the letters, otherwise "en". Fenced code is ignored.
// It returns "" when the text has no letters at all.
func Lang(markdown string) string {
	var arabic, letters int
	inFence := false
	for _, line := range strings.Split(markdown, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, r := range line {
			if !unicode.IsLetter(r) {
				continue
			}
			letters++
			if isArabicScript(r) {
				arabic++
			}
		}
	}
	switch {
	case letters == 0:
		return ""
	case float64(arabic)/float64(letters) >= 0.3:
		return "fa"
	}
	return "en"
}

func isArabicScript(r rune) bool {
	return unicode.Is(unicode.Arabic, r)
}

// TextDocument builds the single document of a pasted-text source.
func TextDocument(title, text string) (Document, error) {
	text = strings.TrimSpace(Clean(text))
	if text == "" {
		return Document{}, ErrNoContent
	}
	return Document{Title: title, Markdown: text}, nil
}

// Document is one readable unit: a crawled page, a PDF page range or a pasted text.
type Document struct {
	Title    string
	URL      string // empty when the document has no original page
	Markdown string
}
