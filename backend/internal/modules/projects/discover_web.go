package projects

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	"github.com/mahtifarahani/hanichishi/backend/internal/ingest"
)

const discoveryMaxPage = 2 << 20

type discoveryPage struct {
	url         *url.URL
	body        []byte
	status      int
	contentType string
	mediaType   string
}

func (d *sourceDiscovery) get(ctx context.Context, u *url.URL, limit int64) (discoveryPage, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return discoveryPage{}, false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	res, err := d.client.Do(req)
	if err != nil {
		return discoveryPage{}, false
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return discoveryPage{}, false
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil {
		return discoveryPage{}, false
	}
	contentType := res.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)
	return discoveryPage{url: res.Request.URL, body: body, status: res.StatusCode, contentType: contentType, mediaType: mediaType}, true
}

func (p discoveryPage) readable() bool {
	switch p.mediaType {
	case "text/html", "application/xhtml+xml", "text/markdown", "text/plain":
		return len(bytes.TrimSpace(p.body)) > 0
	}
	return false
}

func (p discoveryPage) html() *html.Node {
	if p.mediaType != "text/html" && p.mediaType != "application/xhtml+xml" {
		return nil
	}
	reader, err := charset.NewReader(bytes.NewReader(p.body), p.contentType)
	if err != nil {
		return nil
	}
	doc, _ := html.Parse(reader)
	return doc
}

func (p discoveryPage) title() string {
	if doc := p.html(); doc != nil {
		for n := range doc.Descendants() {
			if n.Type == html.ElementNode && n.Data == "title" {
				return discoveryNodeText(n)
			}
		}
	}
	if p.mediaType == "text/plain" || p.mediaType == "text/markdown" {
		for line := range strings.SplitSeq(string(p.body), "\n") {
			if heading, ok := strings.CutPrefix(strings.TrimSpace(line), "# "); ok {
				return oneLine(heading)
			}
		}
	}
	return ""
}

func discoveryAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func discoveryNodeText(n *html.Node) string {
	var text strings.Builder
	for child := range n.Descendants() {
		if child.Type == html.TextNode {
			text.WriteString(child.Data)
		}
	}
	return oneLine(text.String())
}

func hasDiscoveryClass(n *html.Node, class string) bool {
	for field := range strings.FieldsSeq(discoveryAttr(n, "class")) {
		if field == class {
			return true
		}
	}
	return false
}

var discoveryNoiseDomains = []string{
	"facebook.com", "instagram.com", "linkedin.com", "pinterest.com", "reddit.com", "tiktok.com",
	"twitter.com", "x.com", "youtu.be", "youtube.com", "accounts.google.com",
}

func usableDiscoveryURL(u *url.URL) bool {
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || len(u.String()) > 2000 {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	for _, domain := range discoveryNoiseDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return false
		}
	}
	for part := range strings.SplitSeq(strings.ToLower(u.Path), "/") {
		switch part {
		case "login", "log-in", "signin", "sign-in", "signup", "sign-up", "paywall", "subscribe", "oauth", "oauth2":
			return false
		}
	}
	return true
}

func discoveryLink(base *url.URL, raw string) *url.URL {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(raw, "#") {
		return nil
	}
	u, err := base.Parse(raw)
	if err != nil || !usableDiscoveryURL(u) {
		return nil
	}
	u.Fragment, u.RawFragment = "", ""
	return u
}

func sameDiscoverySite(a, b *url.URL) bool {
	return discoveryDomain(a) == discoveryDomain(b) && a.Port() == b.Port()
}

func (d *sourceDiscovery) siteCandidates(ctx context.Context, targets []*url.URL) []discoveryCandidate {
	ctx, cancel := context.WithTimeout(ctx, discoveryFetchTime)
	defer cancel()
	origins := make(map[string]bool)
	pages := make(map[string]bool)
	var probes []func() []discoveryCandidate
	for _, target := range targets {
		if !usableDiscoveryURL(target) {
			continue
		}
		origin := &url.URL{Scheme: target.Scheme, Host: target.Host}
		key := discoveryURLKey(origin)
		if !origins[key] {
			if len(origins) >= 3 {
				continue
			}
			origins[key] = true
			probes = append(probes,
				func() []discoveryCandidate {
					return d.llmsCandidates(ctx, origin.ResolveReference(&url.URL{Path: "/llms.txt"}))
				},
				func() []discoveryCandidate {
					return d.sitemapCandidates(ctx, origin.ResolveReference(&url.URL{Path: "/sitemap.xml"}))
				},
			)
		}
		if key := discoveryURLKey(target); len(pages) < 4 && !pages[key] {
			pages[key] = true
			probes = append(probes, func() []discoveryCandidate { return d.navigationCandidates(ctx, target) })
		}
	}
	results := make([][]discoveryCandidate, len(probes))
	var group sync.WaitGroup
	for i, probe := range probes {
		group.Go(func() { results[i] = probe() })
	}
	group.Wait()
	var candidates []discoveryCandidate
	for _, result := range results {
		candidates = append(candidates, result...)
	}
	return candidates
}

var llmsDiscoveryLink = regexp.MustCompile(`\[([^\]\n]+)\]\((?:<([^>\n]+)>|((?:[^\s()]+|\([^\s()]*\))+))\)(?:[\t ]*(?::|[-–—])[\t ]+([^\n]*))?`)

func (d *sourceDiscovery) llmsCandidates(ctx context.Context, u *url.URL) []discoveryCandidate {
	page, ok := d.get(ctx, u, 256<<10)
	if !ok || page.status != http.StatusOK || (page.mediaType != "text/plain" && page.mediaType != "text/markdown") ||
		utf8.RuneCount(bytes.TrimSpace(page.body)) < 80 {
		return nil
	}
	candidates := []discoveryCandidate{{url: u, title: page.title(), score: 85}}
	for _, link := range llmsDiscoveryLink.FindAllStringSubmatch(string(page.body), -1) {
		raw := link[2] + link[3]
		if target := discoveryLink(page.url, raw); target != nil {
			candidates = append(candidates, discoveryCandidate{
				url: target, title: oneLine(link[1]), snippet: oneLine(link[4]), score: 35 + discoveryPathScore(target),
			})
		}
	}
	candidates = orderedCandidates(candidates, nil)
	return candidates[:min(20, len(candidates))]
}

func (d *sourceDiscovery) sitemapCandidates(ctx context.Context, u *url.URL) []discoveryCandidate {
	candidates, indexes := d.readSitemap(ctx, u)
	indexes = orderedCandidates(indexes, nil)
	if len(indexes) > 0 {
		child, _ := d.readSitemap(ctx, indexes[0].url)
		candidates = append(candidates, child...)
	}
	candidates = orderedCandidates(candidates, nil)
	return candidates[:min(20, len(candidates))]
}

func (d *sourceDiscovery) readSitemap(ctx context.Context, u *url.URL) (candidates, indexes []discoveryCandidate) {
	page, ok := d.get(ctx, u, discoveryMaxPage)
	if !ok {
		return nil, nil
	}
	decoder := xml.NewDecoder(bytes.NewReader(page.body))
	root := ""
	for {
		token, err := decoder.Token()
		if err != nil {
			return candidates, indexes
		}
		if start, ok := token.(xml.StartElement); ok {
			if root == "" {
				root = start.Name.Local
				if root != "urlset" && root != "sitemapindex" {
					return nil, nil
				}
			}
			if start.Name.Local != "loc" {
				continue
			}
			var raw string
			if decoder.DecodeElement(&raw, &start) != nil {
				return candidates, indexes
			}
			if target := discoveryLink(page.url, raw); target != nil && sameDiscoverySite(page.url, target) {
				score := discoveryPathScore(target)
				if root == "sitemapindex" {
					indexes = append(indexes, discoveryCandidate{url: target, score: score})
				} else if score > 0 {
					candidates = append(candidates, discoveryCandidate{url: target, score: 20 + score})
				}
			}
		}
	}
}

func (d *sourceDiscovery) navigationCandidates(ctx context.Context, u *url.URL) []discoveryCandidate {
	page, ok := d.get(ctx, u, discoveryMaxPage)
	if !ok {
		return nil
	}
	doc := page.html()
	if doc == nil {
		return nil
	}
	var candidates []discoveryCandidate
	if score := discoveryPathScore(u); score > 0 {
		candidates = append(candidates, discoveryCandidate{url: u, score: 20 + score})
	}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" {
			continue
		}
		target := discoveryLink(page.url, discoveryAttr(n, "href"))
		if target == nil || !sameDiscoverySite(page.url, target) || discoveryURLKey(page.url) == discoveryURLKey(target) {
			continue
		}
		title := discoveryNodeText(n)
		score := discoveryPathScore(target)
		if discoveryLabelKind(title) != "" {
			score += 15
		}
		if score > 0 || (title != "" && firstSegment(target.Path) != "") {
			candidates = append(candidates, discoveryCandidate{url: target, title: title, score: 10 + score})
		}
	}
	candidates = orderedCandidates(candidates, nil)
	return candidates[:min(20, len(candidates))]
}

func (d *sourceDiscovery) search(ctx context.Context, query string) []discoveryCandidate {
	ctx, cancel := context.WithTimeout(ctx, discoveryFetchTime)
	defer cancel()
	endpoint, err := ingest.ParseStartURL(d.searchURL)
	if err != nil {
		return nil
	}
	params := endpoint.Query()
	params.Set("q", query)
	endpoint.RawQuery = params.Encode()
	page, ok := d.get(ctx, endpoint, discoveryMaxPage)
	if !ok {
		return nil
	}
	doc := page.html()
	if doc == nil {
		return nil
	}
	var candidates []discoveryCandidate
	seen := make(map[string]bool)
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" || !hasDiscoveryClass(n, "result__a") {
			continue
		}
		u := discoveryLink(page.url, discoveryAttr(n, "href"))
		if u != nil && (discoveryDomain(u) == "duckduckgo.com" || strings.HasSuffix(discoveryDomain(u), ".duckduckgo.com")) {
			u, _ = ingest.ParseStartURL(u.Query().Get("uddg"))
		}
		if u == nil || !usableDiscoveryURL(u) || seen[discoveryURLKey(u)] {
			continue
		}
		var snippet string
		for result := n.Parent; result != nil; result = result.Parent {
			if hasDiscoveryClass(result, "result") {
				for node := range result.Descendants() {
					if hasDiscoveryClass(node, "result__snippet") {
						snippet = discoveryNodeText(node)
						break
					}
				}
				break
			}
		}
		seen[discoveryURLKey(u)] = true
		candidates = append(candidates, discoveryCandidate{url: u, title: discoveryNodeText(n), snippet: snippet, score: 25 + discoveryPathScore(u)})
		if len(candidates) == 12 {
			break
		}
	}
	return candidates
}

// VerifiedSearch exposes discovery's guarded search and liveness checks for
// features that select their own results. A nil client uses the production guard.
func VerifiedSearch(client *http.Client, searchURL string) func(context.Context, string) []ingest.VerifiedPage {
	d := sourceDiscovery{client: client, searchURL: searchURL}
	d.setDefaults()
	return func(ctx context.Context, query string) []ingest.VerifiedPage {
		ctx, cancel := context.WithTimeout(ctx, 2*discoveryFetchTime)
		defer cancel()
		candidates := d.search(ctx, query)
		verified := d.verify(ctx, candidates[:min(8, len(candidates))])
		results := make([]ingest.VerifiedPage, 0, len(verified))
		for _, candidate := range verified {
			results = append(results, ingest.VerifiedPage{
				URL: candidate.url.String(), Title: candidate.title, Snippet: candidate.snippet,
			})
		}
		return results
	}
}
