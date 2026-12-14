package ingest

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

const lorem = "This page explains one idea of the library in plain words so that a reader can follow it without any prior knowledge of the topic. "

func page(title string, links ...string) string {
	var a strings.Builder
	for _, l := range links {
		fmt.Fprintf(&a, `<li><a href="%s">link %s</a></li>`, l, l)
	}
	return fmt.Sprintf(`<!doctype html><html><head><title>%[1]s</title></head><body>
<nav><ul>%[2]s</ul></nav>
<article><h1>%[1]s</h1>
<p>%[3]s%[3]s</p><p>%[3]s%[3]s</p>
<h2>Usage</h2><p>%[3]s</p>
<pre><code class="language-ts">const x = 1;
</code></pre>
<p>See <a href="/docs/guide/relative">the relative page</a> too.</p>
</article></body></html>`, title, a.String(), lorem)
}

type site struct {
	srv  *httptest.Server
	mu   sync.Mutex
	hits []string
}

func newSite(t *testing.T, pages map[string]string, robots string) *site {
	t.Helper()
	s := &site{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.hits = append(s.hits, r.URL.Path)
		s.mu.Unlock()
		if r.URL.Path == "/robots.txt" {
			if robots == "" {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(robots))
			return
		}
		if r.URL.Path == "/docs/image.png" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG"))
			return
		}
		body, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *site) hit(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, h := range s.hits {
		if h == path {
			return true
		}
	}
	return false
}

func urls(docs []Document) []string {
	var out []string
	for _, d := range docs {
		u, _ := url.Parse(d.URL)
		out = append(out, u.Path)
	}
	return out
}

func crawl(t *testing.T, s *site, startPath string, crawlOn bool, cfg CrawlConfig) ([]Document, error) {
	t.Helper()
	cfg.Delay = -1
	c := NewCrawler(s.srv.Client(), cfg, nil)
	start, err := ParseStartURL(s.srv.URL + startPath)
	if err != nil {
		t.Fatal(err)
	}
	return c.Crawl(context.Background(), start, crawlOn, nil)
}

func TestCrawlScopesLinks(t *testing.T) {
	s := newSite(t, map[string]string{
		"/docs/intro":          page("Intro", "/docs/a", "/docs/b#section", "/other/x", "https://elsewhere.example/docs/y", "/docs/a", "/docs/image.png", "mailto:a@b.c", "/documents/z", "/docs"),
		"/docs/a":              page("A", "/docs/sub/deep", "/docs/intro"),
		"/docs/b":              page("B"),
		"/docs/sub/deep":       page("Deep"),
		"/docs/guide/relative": page("Relative"),
		"/other/x":             page("Other"),
		"/documents/z":         page("Z"),
	}, "")
	docs, err := crawl(t, s, "/docs/intro", true, CrawlConfig{})
	if err != nil {
		t.Fatal(err)
	}
	got := urls(docs)
	want := []string{"/docs/intro", "/docs/a", "/docs/b", "/docs/guide/relative", "/docs/sub/deep"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("pages = %v, want %v (breadth-first order)", got, want)
	}
	for _, bad := range []string{"/other/x", "/documents/z", "/docs/image.png"} {
		if s.hit(bad) {
			t.Errorf("%s must not be requested", bad)
		}
	}
	if !strings.Contains(docs[0].Markdown, "```ts") || !strings.Contains(docs[0].Markdown, "## Usage") {
		t.Errorf("markdown lost headings or code language:\n%s", docs[0].Markdown)
	}
	if docs[0].Title != "Intro" {
		t.Errorf("title = %q", docs[0].Title)
	}
	if !strings.Contains(docs[0].Markdown, s.srv.URL+"/docs/guide/relative") {
		t.Errorf("links must be absolute:\n%s", docs[0].Markdown)
	}
}

func TestCrawlOffReadsOnePage(t *testing.T) {
	s := newSite(t, map[string]string{
		"/docs/intro": page("Intro", "/docs/a"),
		"/docs/a":     page("A"),
	}, "")
	docs, err := crawl(t, s, "/docs/intro", false, CrawlConfig{})
	if err != nil || len(docs) != 1 {
		t.Fatalf("docs=%d err=%v", len(docs), err)
	}
	if s.hit("/robots.txt") || s.hit("/docs/a") {
		t.Errorf("hits = %v", s.hits)
	}
}

func TestCrawlDepthAndMaxPages(t *testing.T) {
	pages := map[string]string{}
	for i := 0; i < 8; i++ {
		pages[fmt.Sprintf("/docs/d%d", i)] = page(fmt.Sprintf("D%d", i), fmt.Sprintf("/docs/d%d", i+1))
	}
	s := newSite(t, pages, "")
	docs, err := crawl(t, s, "/docs/d0", true, CrawlConfig{})
	if err != nil {
		t.Fatal(err)
	}
	// Depth 0..3 inclusive.
	if len(docs) != 4 || s.hit("/docs/d4") {
		t.Errorf("pages = %v", urls(docs))
	}

	// A wide site is cut at MaxPages.
	links := make([]string, 10)
	wide := map[string]string{}
	for i := range links {
		links[i] = fmt.Sprintf("/docs/p%d", i)
		wide[links[i]] = page(fmt.Sprintf("P%d", i))
	}
	wide["/docs/root"] = page("Root", links...)
	s2 := newSite(t, wide, "")
	docs, err = crawl(t, s2, "/docs/root", true, CrawlConfig{MaxPages: 5})
	if err != nil || len(docs) != 5 {
		t.Fatalf("docs=%d err=%v", len(docs), err)
	}
}

func TestCrawlHonoursRobots(t *testing.T) {
	s := newSite(t, map[string]string{
		"/docs/intro":          page("Intro", "/docs/open", "/docs/private/secret", "/docs/q?x=1"),
		"/docs/open":           page("Open"),
		"/docs/private":        page("never"),
		"/docs/private/secret": page("Secret"),
		"/docs/q":              page("Q"),
	}, "User-agent: *\nDisallow: /docs/private/\nDisallow: /docs/q?x=\n\nUser-agent: SomeOtherBot\nDisallow: /\n")
	docs, err := crawl(t, s, "/docs/intro", true, CrawlConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(urls(docs), ","); got != "/docs/intro,/docs/open" {
		t.Errorf("pages = %s", got)
	}
	if s.hit("/docs/private/secret") {
		t.Error("disallowed page was requested")
	}

	// A robots.txt that blocks our own agent stops everything but the start page.
	s2 := newSite(t, map[string]string{
		"/docs/intro": page("Intro", "/docs/open"),
		"/docs/open":  page("Open"),
	}, "User-agent: HanichishiBot\nDisallow: /\n")
	docs, err = crawl(t, s2, "/docs/intro", true, CrawlConfig{})
	if err != nil || len(docs) != 1 {
		t.Fatalf("docs=%d err=%v", len(docs), err)
	}
}

func TestCrawlStartPageErrors(t *testing.T) {
	s := newSite(t, map[string]string{"/docs/empty": `<html><body><p>hi</p></body></html>`}, "")
	if _, err := crawl(t, s, "/docs/missing", true, CrawlConfig{}); err == nil || UserMessage(err) != "سایت صفحه را برنگرداند (کد ۴۰۴)." {
		t.Errorf("404: err=%v msg=%q", err, UserMessage(err))
	}
	if _, err := crawl(t, s, "/docs/empty", true, CrawlConfig{}); !isErr(err, ErrNoContent) {
		t.Errorf("empty page: %v", err)
	}
	if _, err := crawl(t, s, "/docs/image.png", true, CrawlConfig{}); !isErr(err, ErrNotHTML) {
		t.Errorf("image: %v", err)
	}
	big := newSite(t, map[string]string{"/docs/big": "<html><body>" + strings.Repeat("<p>"+lorem+"</p>", 200) + "</body></html>"}, "")
	if _, err := crawl(t, big, "/docs/big", true, CrawlConfig{MaxBodyBytes: 1000}); !isErr(err, ErrTooLarge) {
		t.Errorf("too large: %v", err)
	}
}

func TestCrawlSkipsFailingLaterPages(t *testing.T) {
	s := newSite(t, map[string]string{
		"/docs/intro": page("Intro", "/docs/gone", "/docs/ok"),
		"/docs/ok":    page("OK"),
	}, "")
	docs, err := crawl(t, s, "/docs/intro", true, CrawlConfig{})
	if err != nil || len(docs) != 3-1 {
		t.Fatalf("docs=%v err=%v", urls(docs), err)
	}
}

func TestCrawlRequestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer srv.Close()
	c := NewCrawler(srv.Client(), CrawlConfig{Delay: -1, RequestTimeout: 100 * time.Millisecond}, nil)
	start, _ := ParseStartURL(srv.URL + "/slow")
	_, err := c.Crawl(context.Background(), start, true, nil)
	if err == nil || UserMessage(err) != "پردازش بیش از حد طول کشید و متوقف شد." {
		t.Errorf("err = %v, msg = %q", err, UserMessage(err))
	}
}

func isErr(err, target error) bool {
	return err != nil && strings.Contains(err.Error(), target.Error())
}

func TestScopeFor(t *testing.T) {
	u := func(s string) *url.URL { x, _ := url.Parse(s); return x }
	tests := []struct {
		name, start, final, prefix string
	}{
		{"file in a directory", "https://x.dev/docs/intro", "https://x.dev/docs/intro", "/docs/"},
		{"directory with slash", "https://x.dev/docs/en/", "https://x.dev/docs/en/", "/docs/en/"},
		{"root", "https://x.dev/", "https://x.dev/", "/"},
		{"root without path", "https://x.dev", "https://x.dev", "/"},
		{"redirects deeper: start is the directory", "https://x.dev/query/latest", "https://x.dev/query/latest/docs/overview", "/query/latest/"},
		{"version segment is a directory", "https://x.dev/query/latest", "https://x.dev/query/latest", "/query/latest/"},
		{"semver segment", "https://x.dev/docs/v5", "https://x.dev/docs/v5", "/docs/v5/"},
		{"plain segment stays a file", "https://x.dev/docs/latest-news", "https://x.dev/docs/latest-news", "/docs/"},
		{"redirect elsewhere", "https://x.dev/old/page", "https://x.dev/new/area/page", "/new/area/"},
		{"redirect to another host", "https://x.dev/docs/a", "https://www.x.dev/docs/a", "/docs/"},
	}
	for _, tt := range tests {
		sc := scopeFor(u(tt.start), u(tt.final))
		if sc.prefix != tt.prefix {
			t.Errorf("%s: prefix = %q, want %q", tt.name, sc.prefix, tt.prefix)
		}
		if sc.host != strings.ToLower(u(tt.final).Host) {
			t.Errorf("%s: host = %q", tt.name, sc.host)
		}
	}
	sc := scopeFor(u("https://x.dev/docs/intro"), u("https://x.dev/docs/intro"))
	for link, want := range map[string]bool{
		"https://x.dev/docs/a":     true,
		"https://X.dev/docs/a":     true,
		"https://x.dev/docs":       true,
		"https://x.dev/docs/":      true,
		"https://x.dev/documents":  false,
		"https://x.dev/other":      false,
		"https://y.dev/docs/a":     false,
		"https://x.dev:8080/docs/": false,
	} {
		if got := sc.contains(u(link)); got != want {
			t.Errorf("contains(%s) = %v, want %v", link, got, want)
		}
	}
}

func TestParseStartURL(t *testing.T) {
	for in, ok := range map[string]bool{
		"https://example.com/a": true, " http://example.com ": true, "ftp://example.com": false,
		"javascript:alert(1)": false, "example.com": false, "https://": false, "https://u:p@example.com/": false, "": false,
	} {
		if _, err := ParseStartURL(in); (err == nil) != ok {
			t.Errorf("ParseStartURL(%q) err = %v, want ok=%v", in, err, ok)
		}
	}
}
