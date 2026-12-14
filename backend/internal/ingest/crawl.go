package ingest

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/temoto/robotstxt"
)

const (
	userAgent    = "HanichishiBot/1.0 (personal learning app; +https://github.com/mahtifarahani/hanichishi)"
	robotsToken  = "HanichishiBot"
	maxRobotsLen = 512 << 10
)

// CrawlConfig bounds a crawl. Zero fields take the documented defaults.
type CrawlConfig struct {
	MaxPages       int           // pages read per source; default 40
	MaxDepth       int           // link hops from the start page; default 3
	Delay          time.Duration // pause between requests; default 300ms (tests set a negative value for none)
	RequestTimeout time.Duration // per request including the body; default 20s
	MaxBodyBytes   int64         // per page; default 5 MiB
}

func (c CrawlConfig) withDefaults() CrawlConfig {
	if c.MaxPages <= 0 {
		c.MaxPages = 40
	}
	if c.MaxDepth <= 0 {
		c.MaxDepth = 3
	}
	if c.Delay == 0 {
		c.Delay = 300 * time.Millisecond
	}
	if c.Delay < 0 {
		c.Delay = 0
	}
	if c.RequestTimeout <= 0 {
		c.RequestTimeout = 20 * time.Second
	}
	if c.MaxBodyBytes <= 0 {
		c.MaxBodyBytes = 5 << 20
	}
	return c
}

// Crawler reads web pages through an HTTP client the caller has already locked down
// (see internal/netguard); the crawler itself does not decide which addresses are allowed.
type Crawler struct {
	client *http.Client
	cfg    CrawlConfig
	log    *slog.Logger
}

func NewCrawler(client *http.Client, cfg CrawlConfig, log *slog.Logger) *Crawler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Crawler{client: client, cfg: cfg.withDefaults(), log: log}
}

type queued struct {
	u     *url.URL
	depth int
}

// scope decides which discovered links belong to the crawl.
type scope struct {
	host   string // lower-case host[:port]
	prefix string // path prefix, always ends with "/"
}

func (s scope) contains(u *url.URL) bool {
	if strings.ToLower(u.Host) != s.host {
		return false
	}
	p := u.Path
	if p == "" {
		p = "/"
	}
	return strings.HasPrefix(p, s.prefix) || p+"/" == s.prefix
}

// dirPrefix is the "directory" of a URL path: everything up to and including the last slash.
func dirPrefix(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i+1]
	}
	return "/"
}

// scopeFor derives the crawl scope from the URL the user gave and the URL it ended up at.
// Normally the scope is the start URL's directory. When the last segment is a version label
// (/query/latest, /docs/v5) or the URL redirects deeper (/guide -> /guide/intro), the start URL
// itself is the directory, so sibling editions (/query/v4/...) stay out. A redirect elsewhere
// scopes to the landing page's directory.
func scopeFor(start, final *url.URL) scope {
	host := strings.ToLower(final.Host)
	sp, fp := cleanPath(start.Path), cleanPath(final.Path)
	prefix := dirPrefix(sp)
	switch {
	case !strings.HasSuffix(sp, "/") && sp != "/" && (strings.HasPrefix(fp, sp+"/") || isVersionSegment(path.Base(sp))):
		prefix = sp + "/"
	case !strings.HasPrefix(fp, prefix) || !strings.EqualFold(start.Host, final.Host):
		prefix = dirPrefix(fp)
	}
	return scope{host: host, prefix: prefix}
}

var versionRe = regexp.MustCompile(`^(v?\d+(\.\d+)*(\.x)?|latest|stable|next|current|main|master|canary)$`)

// isVersionSegment recognises doc-site roots such as /query/latest or /docs/v5, whose
// siblings (/query/v4) are other editions of the same docs, not part of this one.
func isVersionSegment(seg string) bool { return versionRe.MatchString(strings.ToLower(seg)) }

func cleanPath(p string) string {
	if p == "" {
		return "/"
	}
	return p
}

// key identifies a page for de-duplication: no fragment, no trailing slash, lower-case host.
func key(u *url.URL) string {
	c := *u
	c.Fragment = ""
	c.Host = strings.ToLower(c.Host)
	if len(c.Path) > 1 {
		c.Path = strings.TrimRight(c.Path, "/")
	}
	return c.String()
}

// ParseStartURL accepts only plain http(s) URLs with a host.
func ParseStartURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return nil, ErrBadURL
	}
	u.Fragment = ""
	return u, nil
}

// Crawl reads the start page and, when crawl is true, breadth-first the pages it links to
// inside the scope. onPage is called after each page read with the running count.
// The start page failing is an error; later pages that fail are skipped.
func (c *Crawler) Crawl(ctx context.Context, start *url.URL, crawl bool, onPage func(read int)) ([]Document, error) {
	var (
		docs     []Document
		queue    = []queued{{start, 0}}
		seen     = map[string]bool{key(start): true}
		sc       scope
		rules    *robotsRules
		attempts int
	)
	maxAttempts := c.cfg.MaxPages * 3
	titleEdges := map[titleEdge]int{}

	for len(queue) > 0 && len(docs) < c.cfg.MaxPages && attempts < maxAttempts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		it := queue[0]
		queue = queue[1:]
		first := attempts == 0

		if !first {
			if rules != nil && !rules.allowed(it.u) {
				continue
			}
			if err := sleep(ctx, c.delay(rules)); err != nil {
				return nil, err
			}
		}
		attempts++

		fetched, err := c.fetch(ctx, it.u)
		if err == nil {
			var page Page
			if page, err = ParsePage(fetched.body, fetched.final, fetched.contentType); err == nil {
				if first {
					sc = scopeFor(start, fetched.final)
					if crawl {
						rules = c.loadRobots(ctx, fetched.final)
					}
				}
				countTitleEdges(titleEdges, page.Title, page.titleTag)
				docs = append(docs, Document{Title: page.Title, URL: fetched.final.String(), Markdown: page.Markdown})
				if onPage != nil {
					onPage(len(docs))
				}
				if crawl && it.depth < c.cfg.MaxDepth {
					for _, l := range page.Links {
						if k := key(l); !seen[k] && sc.contains(l) {
							seen[k] = true
							queue = append(queue, queued{l, it.depth + 1})
						}
					}
				}
				continue
			}
		}
		if first {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		c.log.Debug("crawl: page skipped", "host", it.u.Host, "reason", fmt.Sprintf("%T", err))
	}
	if len(docs) == 0 {
		return nil, ErrNoContent
	}
	cleanCrawlTitles(docs, titleEdges)
	return docs, nil
}

func (c *Crawler) delay(r *robotsRules) time.Duration {
	d := c.cfg.Delay
	if d > 0 && r != nil && r.crawlDelay > d {
		d = r.crawlDelay
	}
	return d
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

type fetchResult struct {
	final       *url.URL
	body        []byte
	contentType string
}

// fetch downloads one HTML page, enforcing the timeout, the size limit and the content type.
func (c *Crawler) fetch(ctx context.Context, u *url.URL) (fetchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.RequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fetchResult{}, ErrBadURL
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.1")

	resp, err := c.client.Do(req)
	if err != nil {
		return fetchResult{}, err
	}
	defer resp.Body.Close()

	res := fetchResult{final: resp.Request.URL}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return res, &HTTPStatusError{Code: resp.StatusCode}
	}
	if resp.ContentLength > c.cfg.MaxBodyBytes {
		return res, ErrTooLarge
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.cfg.MaxBodyBytes+1))
	if err != nil {
		return res, err
	}
	if int64(len(body)) > c.cfg.MaxBodyBytes {
		return res, ErrTooLarge
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = http.DetectContentType(body)
	}
	if mt, _, err := mime.ParseMediaType(ct); err != nil || (mt != "text/html" && mt != "application/xhtml+xml" && mt != "text/markdown" && mt != "text/plain") {
		return res, ErrNotHTML
	}
	res.body, res.contentType = body, ct
	return res, nil
}

// robotsRules is the parsed robots.txt of the crawled host.
type robotsRules struct {
	group      *robotstxt.Group // nil means everything is allowed
	denyAll    bool
	crawlDelay time.Duration
}

func (r *robotsRules) allowed(u *url.URL) bool {
	if r.denyAll {
		return false
	}
	if r.group == nil {
		return true
	}
	p := u.EscapedPath()
	if p == "" {
		p = "/"
	}
	if u.RawQuery != "" {
		p += "?" + u.RawQuery
	}
	return r.group.Test(p)
}

// loadRobots fetches robots.txt once. A missing file (4xx) allows everything; an
// unreachable or failing one (5xx, network) conservatively allows only the start page.
func (c *Crawler) loadRobots(ctx context.Context, page *url.URL) *robotsRules {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.RequestTimeout)
	defer cancel()

	ru := &url.URL{Scheme: page.Scheme, Host: page.Host, Path: "/robots.txt"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ru.String(), nil)
	if err != nil {
		return &robotsRules{denyAll: true}
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.client.Do(req)
	if err != nil {
		return &robotsRules{denyAll: true}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRobotsLen))
	if err != nil {
		return &robotsRules{denyAll: true}
	}
	data, err := robotstxt.FromStatusAndBytes(resp.StatusCode, body)
	if err != nil {
		return &robotsRules{denyAll: true}
	}
	g := data.FindGroup(robotsToken)
	return &robotsRules{group: g, crawlDelay: min(g.CrawlDelay, 5*time.Second)}
}
