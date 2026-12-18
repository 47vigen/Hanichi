package projects

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

func TestDiscoverSourcesSite(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			writeDiscoveryHTML(w, `<nav><a href="/learn/basics.html">Learn more</a><a href="/docs/">Docs</a>`+
				`<a href="/tutorial/dead-nav">Tutorial</a><a href="/login">Sign in</a><a href="https://youtube.com/watch?v=1">Video</a></nav>`)
		case "/llms.txt":
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			fmt.Fprint(w, `# Atlas resource index
> This index collects documentation, reference material, and introductory tutorials for Atlas.
- [Atlas First Steps](/guide/first-steps): An introduction with worked examples.
- [Atlas API](/api/(latest)) - The current Atlas API reference.
- [Obsolete guide](/guide/dead-llms) - A guide that was removed.
`)
		case "/sitemap.xml":
			fmt.Fprint(w, `<sitemapindex><sitemap><loc>/products.xml</loc></sitemap><sitemap><loc>/docs-sitemap.xml</loc></sitemap></sitemapindex>`)
		case "/docs-sitemap.xml":
			fmt.Fprintf(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>http://%s/manual</loc></url>`+
				`<url><loc>/docs/#top</loc></url><url><loc>/reference/dead-sitemap</loc></url></urlset>`, r.Host)
		case "/guide/first-steps", "/api/(latest)":
			writeDiscoveryHTML(w, `<title>Atlas Tutorials</title><main>Tutorial contents</main>`)
		case "/docs/":
			writeDiscoveryHTML(w, `<title>Atlas Documentation</title><main>Documentation contents</main>`)
		case "/learn/basics.html":
			writeDiscoveryHTML(w, `<title>Atlas Basics</title><main>Learning contents</main>`)
		case "/manual":
			fmt.Fprint(w, "# Core Atlas Manual\nText manual contents")
		case "/search", "/login", "/products.xml":
			t.Errorf("unexpected request to %s", r.URL.Path)
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	model := discoveryModel(func(_ context.Context, _ uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
		if tier != ai.Medium || !strings.Contains(req.User, "An introduction with worked examples.") ||
			!strings.Contains(req.User, "The current Atlas API reference.") {
			t.Errorf("missing llms.txt descriptions in ranking request: %s", req.User)
		}
		return ai.Response{Text: `{"suggestions":[]}`}, nil
	})
	svc := discoveryTestService(site, model)
	result, err := svc.DiscoverSources(t.Context(), uuid.New(), api.DiscoverSourcesInput{Query: new("Atlas at (" + site.URL + "/)")})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		title string
		kind  api.SuggestedSourceKind
		crawl bool
	}{
		"/llms.txt":          {"Atlas resource index", api.SuggestedSourceKindReference, false},
		"/docs/":             {"Atlas Documentation", api.SuggestedSourceKindDocs, true},
		"/guide/first-steps": {"Atlas First Steps", api.SuggestedSourceKindGuide, false},
		"/api/(latest)":      {"Atlas API", api.SuggestedSourceKindReference, false},
		"/manual":            {"Core Atlas Manual", api.SuggestedSourceKindDocs, true},
		"/learn/basics.html": {"Atlas Basics", api.SuggestedSourceKindGuide, false},
	}
	for _, source := range result.Suggestions {
		path := strings.TrimPrefix(source.Url, site.URL)
		expected, exists := want[path]
		if !exists || source.Title != expected.title || source.Kind != expected.kind || source.Crawl != expected.crawl ||
			source.AlreadyAdded || source.Description == "" || source.Domain != "127.0.0.1" {
			t.Errorf("unexpected suggestion: %+v", source)
		}
		delete(want, path)
	}
	if len(want) != 0 {
		t.Errorf("missing suggestions: %v", want)
	}
}

func TestDiscoverSourcesWebSearch(t *testing.T) {
	var forbidden atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		switch r.URL.Path {
		case "/":
			writeDiscoveryHTML(w, `<a href="/docs">Atlas Documentation</a>`)
		case "/search":
			if got := r.URL.Query().Get("q"); (got != "learn Atlas" && got != "learn Atlas at "+base) || !strings.HasPrefix(r.UserAgent(), "Mozilla/5.0") {
				t.Errorf("search query=%q user-agent=%q", got, r.UserAgent())
			}
			writeDiscoveryHTML(w, discoverySearchResult(base+"/docs#overview", "Atlas Documentation", "Official Atlas docs")+
				discoverySearchResult(base+"/docs/", "Duplicate", "Duplicate search result")+
				discoverySearchResult(base+"/reference", "Reference", "Plain-text reference")+
				discoverySearchResult(base+"/article", "Atlas article", "News")+
				discoverySearchResult(base+"/redirect-to-login", "Private content", "Login required")+
				discoverySearchResult(base+"/login", "Sign in", "Login page")+
				discoverySearchResult(base+"/docs.bin", "Atlas download", "Binary")+
				discoverySearchResult("https://m.youtube.com/watch?v=dummy", "Video", "Video site"))
		case "/docs":
			http.Redirect(w, r, "/docs/", http.StatusFound)
		case "/docs/":
			writeDiscoveryHTML(w, `<title>Atlas Documentation</title><main>Atlas docs</main>`)
		case "/reference":
			fmt.Fprint(w, "# Atlas Command Reference\nDescription of Atlas commands and settings.")
		case "/docs.bin":
			w.Header().Set("Content-Type", "application/octet-stream")
			fmt.Fprint(w, "This should never be offered as a readable web page.")
		case "/redirect-to-login":
			http.Redirect(w, r, "/account/login", http.StatusFound)
		case "/account/login":
			writeDiscoveryHTML(w, `<title>Sign in</title>`)
		case "/login":
			forbidden.Add(1)
			writeDiscoveryHTML(w, `<title>Sign in</title>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	for _, test := range []struct{ name, query string }{
		{"topic", "learn Atlas"}, {"site with few candidates", "learn Atlas at " + site.URL},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := discoveryTestService(site, nil).DiscoverSources(t.Context(), uuid.New(), api.DiscoverSourcesInput{Query: &test.query})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Suggestions) != 2 || result.Suggestions[0].Url != site.URL+"/docs" ||
				result.Suggestions[1].Url != site.URL+"/reference" || result.Suggestions[1].Title != "Atlas Command Reference" {
				t.Errorf("suggestions = %+v", result.Suggestions)
			}
		})
	}
	if forbidden.Load() != 0 {
		t.Error("a filtered search result was fetched")
	}
}

func TestDiscoverSourcesAlreadyAdded(t *testing.T) {
	pool := dbtest.New(t)
	var goalVisited, queryVisited atomic.Bool
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/goal-page":
			goalVisited.Store(true)
			writeDiscoveryHTML(w, `<a href="/guide">Atlas Guide</a>`)
		case "/query-page":
			queryVisited.Store(true)
			writeDiscoveryHTML(w, `<a href="/docs">Atlas Documentation</a>`)
		case "/llms.txt":
			fmt.Fprint(w, "# Atlas Resources\nExplore the Atlas documentation, command reference, and the guides in this index.\n- [Atlas Reference](/reference)\n")
		case "/docs/", "/docs", "/guide", "/reference":
			writeDiscoveryHTML(w, `<title>Atlas Learning Resources</title>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	svc := NewService(pool, nil, filestore.Store{}, slog.New(slog.DiscardHandler), WithDiscovery(nil, site.Client(), site.URL+"/search"))
	userID := dbtest.User(t, svc.q, "learner@example.test")
	project, err := svc.q.CreateProject(t.Context(), sqlc.CreateProjectParams{UserID: userID, Title: "Atlas", Goal: "Learn from " + site.URL + "/goal-page"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.q.CreateSource(t.Context(), sqlc.CreateSourceParams{
		ProjectID: project.ID, UserID: userID, Kind: "url", Title: "Existing docs", Url: text(site.URL + "/docs/#intro"),
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := svc.DiscoverSources(t.Context(), userID, api.DiscoverSourcesInput{ProjectId: &project.ID, Query: new("Check " + site.URL + "/query-page")})
	if err != nil {
		t.Fatal(err)
	}
	if !goalVisited.Load() || !queryVisited.Load() {
		t.Errorf("queries were not both probed: goal=%v query=%v", goalVisited.Load(), queryVisited.Load())
	}
	if len(result.Suggestions) < 2 {
		t.Fatalf("suggestions = %+v", result.Suggestions)
	}
	for i, source := range result.Suggestions {
		isDocs := source.Url == site.URL+"/docs"
		if source.AlreadyAdded != isDocs || isDocs != (i == len(result.Suggestions)-1) {
			t.Errorf("suggestion %d: %+v", i, source)
		}
	}
}

func TestDiscoverSourcesAIRanking(t *testing.T) {
	var rawSearch, expandedSearch, secondSearch atomic.Bool
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		switch r.URL.Path {
		case "/search":
			switch r.URL.Query().Get("q") {
			case "learn Atlas":
				rawSearch.Store(true)
				writeDiscoveryHTML(w, discoverySearchResult(base+"/docs", "Atlas Documentation", "Atlas introduction with examples")+
					discoverySearchResult(base+"/guide/dead", "Dead guide", "This URL should be dropped"))
			case "atlas tutorial":
				expandedSearch.Store(true)
				writeDiscoveryHTML(w, discoverySearchResult(base+"/guide/first", "Atlas Quick Start", "A hands-on tutorial"))
			case "راهنمای اطلس":
				secondSearch.Store(true)
				writeDiscoveryHTML(w, "No results")
			default:
				t.Errorf("unexpected search query %q", r.URL.RawQuery)
			}
		case "/docs", "/guide/first", "/reference":
			writeDiscoveryHTML(w, `<title>Atlas</title><main>Learning material</main>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	userID := uuid.New()
	model := discoveryModel(func(_ context.Context, user uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
		if userID != user || req.JSON == nil {
			t.Fatalf("invalid model request: user=%s schema=%v", user, req.JSON)
		}
		switch tier {
		case ai.Weak:
			return discoveryJSON(t, discoveryExpansion{Queries: []string{"atlas tutorial", "راهنمای اطلس"}, URLs: []string{site.URL + "/reference"}}), nil
		case ai.Medium:
			if !strings.Contains(req.User, "Atlas introduction with examples") || !strings.Contains(req.User, site.URL+"/reference") || strings.Contains(req.User, "/guide/dead") {
				t.Errorf("unexpected candidate data given to the model: %s", req.User)
			}
			return discoveryJSON(t, discoveryRanking{Suggestions: []discoveryRankItem{
				{URL: site.URL + "/invented", Title: "Invented", Kind: api.SuggestedSourceKindDocs},
				{URL: site.URL + "/docs/", Title: "Altered URL", Kind: api.SuggestedSourceKindDocs},
				{URL: site.URL + "/guide/dead", Title: "Dead guide", Kind: api.SuggestedSourceKindGuide},
				{URL: site.URL + "/guide/first", Title: "Atlas fundamentals", Description: "این راهنما مفاهیم پایهٔ اطلس را آموزش می‌دهد.", Kind: api.SuggestedSourceKindGuide},
				{URL: site.URL + "/guide/first", Title: "Duplicate", Kind: api.SuggestedSourceKindGuide},
			}}), nil
		default:
			t.Fatalf("unexpected AI tier %q", tier)
			return ai.Response{}, nil
		}
	})
	result, err := discoveryTestService(site, model).DiscoverSources(t.Context(), userID, api.DiscoverSourcesInput{Query: new("learn Atlas")})
	if err != nil {
		t.Fatal(err)
	}
	if !rawSearch.Load() || !expandedSearch.Load() || !secondSearch.Load() || len(result.Suggestions) != 1 ||
		result.Suggestions[0].Url != site.URL+"/guide/first" || result.Suggestions[0].Title != "Atlas fundamentals" ||
		result.Suggestions[0].Description != "این راهنما مفاهیم پایهٔ اطلس را آموزش می‌دهد." {
		t.Errorf("suggestions = %+v, search queries ran: %v %v %v", result.Suggestions, rawSearch.Load(), expandedSearch.Load(), secondSearch.Load())
	}
}

func TestDiscoverSourcesFallsBackAfterAI(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search" {
			writeDiscoveryHTML(w, discoverySearchResult("http://"+r.Host+"/docs", "Atlas Docs", "Atlas learning resources"))
			return
		}
		writeDiscoveryHTML(w, `<title>Atlas Documentation</title>`)
	}))
	defer site.Close()
	for _, test := range []struct {
		name string
		rank ai.Response
		err  error
	}{
		{name: "quota exceeded", err: ai.ErrQuotaExceeded},
		{name: "empty ranking", rank: ai.Response{Text: `{"suggestions":[]}`}},
		{name: "unverified ranking", rank: ai.Response{Text: `{"suggestions":[{"url":"https://invalid.test/docs"}]}`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls []ai.Tier
			model := discoveryModel(func(_ context.Context, _ uuid.UUID, tier ai.Tier, _ ai.Request) (ai.Response, error) {
				calls = append(calls, tier)
				if tier == ai.Weak {
					return ai.Response{}, ai.ErrNotConfigured
				}
				return test.rank, test.err
			})
			result, err := discoveryTestService(site, model).DiscoverSources(t.Context(), uuid.New(), api.DiscoverSourcesInput{Query: new("learn Atlas")})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(calls, []ai.Tier{ai.Weak, ai.Medium}) || len(result.Suggestions) != 1 ||
				result.Suggestions[0].Url != site.URL+"/docs" || result.Suggestions[0].Description == "" || !result.Suggestions[0].Crawl {
				t.Errorf("AI tiers = %v, suggestions = %+v", calls, result.Suggestions)
			}
		})
	}
}

func TestDiscoverSourcesDefaultClientBlocksPrivateTargets(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("default discovery client reached a loopback server")
	}))
	defer site.Close()
	svc := NewService(nil, nil, filestore.Store{}, slog.New(slog.DiscardHandler), WithDiscovery(nil, nil, site.URL+"/search"))
	result, err := svc.DiscoverSources(t.Context(), uuid.New(), api.DiscoverSourcesInput{Query: &site.URL})
	if err != nil || result.Suggestions == nil || len(result.Suggestions) != 0 {
		t.Errorf("result = %+v, err = %v", result, err)
	}
}

func TestDiscoverSourcesHandler(t *testing.T) {
	handler := NewHandler(nil)
	response, err := handler.DiscoverSources(t.Context(), api.DiscoverSourcesRequestObject{})
	if _, ok := response.(api.DiscoverSources401JSONResponse); !ok || err != nil {
		t.Errorf("anonymous response = %T, err = %v", response, err)
	}

	t.Run("authenticated", func(t *testing.T) {
		pool := dbtest.New(t)
		svc := NewService(pool, nil, filestore.Store{}, slog.New(slog.DiscardHandler))
		handler := NewHandler(svc)
		authSvc, err := auth.NewService(svc.q, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		_, token, err := authSvc.Register(t.Context(), "reader@example.test", "Reader", "password-123")
		if err != nil {
			t.Fatal(err)
		}
		owner := dbtest.User(t, svc.q, "owner@example.test")
		project, err := svc.q.CreateProject(t.Context(), sqlc.CreateProjectParams{UserID: owner, Title: "Private", Goal: "Private"})
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range []struct {
			name string
			body *api.DiscoverSourcesInput
			want int
		}{
			{name: "empty", body: &api.DiscoverSourcesInput{}, want: 400},
			{name: "blank", body: &api.DiscoverSourcesInput{Query: new(" \n\t ")}, want: 400},
			{name: "missing project", body: &api.DiscoverSourcesInput{ProjectId: new(uuid.New()), Query: new("Atlas")}, want: 404},
			{name: "other user's project", body: &api.DiscoverSourcesInput{ProjectId: &project.ID}, want: 404},
		} {
			t.Run(test.name, func(t *testing.T) {
				r := httptest.NewRequest(http.MethodPost, "/api/sources/discover", nil)
				r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
				w := httptest.NewRecorder()
				auth.Middleware(authSvc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					resp, err := handler.DiscoverSources(r.Context(), api.DiscoverSourcesRequestObject{Body: test.body})
					if err != nil {
						t.Fatal(err)
					}
					if err := resp.VisitDiscoverSourcesResponse(w); err != nil {
						t.Fatal(err)
					}
				})).ServeHTTP(w, r)
				if w.Code != test.want {
					t.Errorf("status = %d, want %d: %s", w.Code, test.want, w.Body)
				}
			})
		}
	})
}

func TestDiscoveryURLKey(t *testing.T) {
	for _, raw := range []string{"https://WWW.Example.com/docs/#intro", "https://www.example.com/docs"} {
		u, err := url.Parse(raw)
		if err != nil || discoveryURLKey(u) != "https://www.example.com/docs" || discoveryDomain(u) != "example.com" {
			t.Errorf("unexpected normalization for %q: %v", raw, err)
		}
	}
}

type discoveryModel func(context.Context, uuid.UUID, ai.Tier, ai.Request) (ai.Response, error)

func (model discoveryModel) Complete(ctx context.Context, user uuid.UUID, tier ai.Tier, req ai.Request) (ai.Response, error) {
	return model(ctx, user, tier, req)
}

func discoveryTestService(site *httptest.Server, model ai.Completer) *Service {
	return NewService(nil, nil, filestore.Store{}, slog.New(slog.DiscardHandler), WithDiscovery(model, site.Client(), site.URL+"/search"))
}

func discoveryJSON(t *testing.T, value any) ai.Response {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return ai.Response{Text: string(b)}
}

func writeDiscoveryHTML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, "<!doctype html><html>"+body+"</html>")
}

func discoverySearchResult(target, title, snippet string) string {
	href := html.EscapeString("//duckduckgo.com/l/?uddg=" + url.QueryEscape(target) + "&rut=unused")
	return fmt.Sprintf(`<div class="result"><h2><a class="result__a" href="%s">%s</a></h2>`+
		`<a class="result__snippet">%s</a></div>`, href, html.EscapeString(title), html.EscapeString(snippet))
}
