package reading

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestContext(t *testing.T) {
	t.Run("UTF-16", func(t *testing.T) {
		doc := "😀 ﻣﺘﻦ **کش**"
		got := Context(doc, Passage{Exact: "کش", Start: 7, End: 9})
		if !strings.Contains(got, "ﻣﺘﻦ کش") || strings.Contains(got, "**") {
			t.Fatalf("context = %q", got)
		}
		if pos := byteOffset("😀 ﻣﺘﻦ کش", 7); pos != len("😀 ﻣﺘﻦ ") {
			t.Fatalf("byte offset = %d", pos)
		}
	})
	t.Run("reanchor among repeated rendered quotes", func(t *testing.T) {
		doc := "First: a **cache** exists.\n\n" + strings.Repeat("x", 7000) + "\n\n" +
			"Second: a **cache** exists. This sentence is nearby."
		got := Context(doc, Passage{Exact: "a cache exists", Prefix: "Second: ", Start: 0, End: 3})
		if strings.Contains(got, "First") || !strings.Contains(got, "This sentence is nearby.") {
			t.Fatalf("matched wrong occurrence")
		}
	})
	t.Run("whitespace drift", func(t *testing.T) {
		doc := strings.Repeat("ش", 13000) + "\n\nUse **the cache**.\n\nThen refresh."
		got := Context(doc, Passage{Exact: "Use the cache. Then refresh.", Start: 20, End: 25})
		if !strings.Contains(got, "Then refresh.") || utf8.RuneCountInString(got) > 3100 {
			t.Fatalf("expected short context from the end of the document")
		}
	})
	t.Run("whole document and missing passage", func(t *testing.T) {
		doc := strings.Repeat("ژ", 13000)
		for _, p := range []Passage{{}, {Exact: "missing", Start: 4, End: 10}} {
			got := Context(doc, p)
			if got != strings.Repeat("ژ", 12000) {
				t.Fatal("expected the first 12,000 characters")
			}
		}
	})
}
