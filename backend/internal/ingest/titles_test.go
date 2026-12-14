package ingest

import (
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPageTitle(t *testing.T) {
	u, _ := url.Parse("https://tanstack.com/query/latest/docs/simple")
	content := strings.Repeat("A paragraph about using the query cache in a React application. ", 4)
	for _, tc := range []struct {
		name, title, metadata, heading, want string
	}{
		{"main heading", "TanStack Query Docs", "", "<header><h1>Site Navigation</h1></header><main><h1>Simple <em>Example</em></h1>", "Simple Example"},
		{"docs suffix", "React TanStack Query Simple Example | TanStack Query Docs", "", "<main>", "React TanStack Query Simple Example"},
		{"site prefix", "Site Name - Setting up the cache", `<meta property="og:site_name" content="Site Name">`, "<main>", "Setting up the cache"},
		{"URL fallback", "", "", "<main>", "tanstack.com/simple"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := "<html><head><title>" + tc.title + "</title>" + tc.metadata + "</head><body>" +
				tc.heading + "<p>" + content + "</p></main></body></html>"
			got, err := ParsePage([]byte(page), u, "text/html; charset=utf-8")
			if err != nil || got.Title != tc.want {
				t.Fatalf("title = %q, error = %v, want %q", got.Title, err, tc.want)
			}
		})
	}
}

func TestCrawlTitleCleanup(t *testing.T) {
	long := strings.Repeat("ک", 210)
	docs := []Document{
		{Title: "Overview — Acme Learning", URL: "https://acme.test/docs/intro"},
		{Title: "Overview - Acme Learning", URL: "https://acme.test/docs/getting-started/"},
		{Title: "Usage | ACME Learning", URL: "https://acme.test/docs/usage"},
		{Title: long, URL: "https://acme.test/docs/react/shared"},
		{Title: long, URL: "https://acme.test/docs/vue/shared"},
	}
	counts := map[titleEdge]int{}
	for _, doc := range docs {
		countTitleEdges(counts, doc.Title)
	}
	cleanCrawlTitles(docs, counts)
	for i, want := range []string{"Overview (intro)", "Overview (getting-started)", "Usage"} {
		if docs[i].Title != want {
			t.Errorf("title %d = %q, want %q", i, docs[i].Title, want)
		}
	}
	if docs[3].Title == docs[4].Title || !strings.HasSuffix(docs[3].Title, " (shared)") ||
		utf8.RuneCountInString(docs[4].Title) > 200 {
		t.Fatalf("long titles failed to disambiguate within the length limit: %q / %q", docs[3].Title, docs[4].Title)
	}
}
