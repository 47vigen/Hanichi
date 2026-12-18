package projects

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/ingest"
	"github.com/mahtifarahani/hanichi/backend/internal/netguard"
)

const (
	discoverySearchURL = "https://html.duckduckgo.com/html/"
	discoveryTimeout   = 25 * time.Second
	discoveryFetchTime = 5 * time.Second
	verificationLimit  = 18
)

type sourceDiscovery struct {
	ai        ai.Completer
	client    *http.Client
	searchURL string
}

// WithDiscovery configures the optional model and overrides the guarded HTTP client or search URL when provided.
func WithDiscovery(model ai.Completer, client *http.Client, searchURL string) func(*Service) {
	return func(s *Service) {
		s.discovery = sourceDiscovery{ai: model, client: client, searchURL: searchURL}
	}
}

func (d *sourceDiscovery) setDefaults() {
	if d.client == nil {
		d.client = netguard.NewClient(netguard.Policy{Timeout: discoveryFetchTime, HeaderTimeout: discoveryFetchTime})
	}
	if d.searchURL == "" {
		d.searchURL = discoverySearchURL
	}
}

type discoveryCandidate struct {
	url     *url.URL
	title   string
	snippet string
	score   int
}

func (s *Service) DiscoverSources(ctx context.Context, userID uuid.UUID, in api.DiscoverSourcesInput) (api.DiscoverSourcesResult, error) {
	result := api.DiscoverSourcesResult{Suggestions: []api.SuggestedSource{}}
	query := ""
	if in.Query != nil {
		query = strings.TrimSpace(*in.Query)
	}
	if query == "" && in.ProjectId == nil {
		return result, invalid("invalid_discovery_query", "موضوع یا نشانی وب را بنویسید یا یک پروژه انتخاب کنید.")
	}

	start := time.Now()
	ctx, cancel := context.WithDeadline(ctx, start.Add(discoveryTimeout))
	defer cancel()
	goals := []string{query}
	targets := discoveryURLs(query)
	added := make(map[string]bool)
	if in.ProjectId != nil {
		project, err := s.Get(ctx, userID, *in.ProjectId)
		if err != nil {
			return result, err
		}
		goals = append(goals, project.Goal)
		targets = append(targets, discoveryURLs(project.Goal)...)
		for _, source := range project.Sources {
			if source.Url == nil {
				continue
			}
			if u, err := ingest.ParseStartURL(*source.Url); err == nil {
				added[discoveryURLKey(u)] = true
				targets = append(targets, u)
			}
		}
	}
	goal := strings.TrimSpace(strings.Join(goals, "\n"))
	if r := []rune(goal); len(r) > 500 {
		goal = strings.TrimSpace(string(r[:500]))
	}

	// Reserve part of the overall deadline for verification and ranking even when gathering is slow.
	gatherCtx, stopGather := context.WithDeadline(ctx, start.Add(9*time.Second))
	d := &s.discovery
	candidates := d.siteCandidates(gatherCtx, targets)
	if len(orderedCandidates(candidates, added)) < 4 {
		candidates = append(candidates, d.topicCandidates(gatherCtx, userID, goal)...)
	}
	stopGather()

	pool := orderedCandidates(candidates, added)
	verifyCtx, stopVerify := context.WithDeadline(ctx, start.Add(13*time.Second))
	verified := d.verify(verifyCtx, pool[:min(verificationLimit, len(pool))])
	stopVerify()
	if len(verified) > 0 {
		result.Suggestions = d.rank(ctx, userID, goal, verified, added)
	}
	return result, nil
}

var embeddedDiscoveryURL = regexp.MustCompile(`(?i)https?://[^\s\p{Z}<>"\x60\[\]]+`)

func discoveryURLs(goal string) []*url.URL {
	if u, ok := GoalURL(goal); ok {
		return []*url.URL{u}
	}
	var urls []*url.URL
	for _, raw := range embeddedDiscoveryURL.FindAllString(goal, -1) {
		raw = strings.TrimRight(raw, ".,;:!?،؛؟'")
		for strings.HasSuffix(raw, ")") && strings.Count(raw, ")") > strings.Count(raw, "(") {
			raw = strings.TrimSuffix(raw, ")")
		}
		if u, err := ingest.ParseStartURL(raw); err == nil {
			urls = append(urls, u)
		}
	}
	return urls
}

func discoveryURLKey(u *url.URL) string {
	key := *u
	key.Host = strings.ToLower(u.Host)
	key.Fragment, key.RawFragment = "", ""
	if escaped := strings.TrimRight(u.EscapedPath(), "/"); escaped != u.EscapedPath() {
		key.Path, _ = url.PathUnescape(escaped)
		key.RawPath = escaped
	}
	return key.String()
}

func discoveryDomain(u *url.URL) string {
	return strings.TrimPrefix(strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), "www.")
}

func orderedCandidates(candidates []discoveryCandidate, added map[string]bool) []discoveryCandidate {
	unique := make([]discoveryCandidate, 0, len(candidates))
	positions := make(map[string]int)
	for _, candidate := range candidates {
		key := discoveryURLKey(candidate.url)
		if i, ok := positions[key]; ok {
			prior := unique[i]
			if candidate.score > prior.score {
				candidate, prior = prior, candidate
			}
			if !goodDiscoveryTitle(prior.title) && candidate.title != "" {
				prior.title = candidate.title
			}
			if prior.snippet == "" {
				prior.snippet = candidate.snippet
			}
			unique[i] = prior
			continue
		}
		positions[key] = len(unique)
		unique = append(unique, candidate)
	}
	slices.SortStableFunc(unique, func(a, b discoveryCandidate) int {
		if aAdded, bAdded := added[discoveryURLKey(a.url)], added[discoveryURLKey(b.url)]; aAdded != bAdded {
			if aAdded {
				return 1
			}
			return -1
		}
		return cmp.Compare(b.score, a.score)
	})
	return unique
}

func (d *sourceDiscovery) verify(ctx context.Context, candidates []discoveryCandidate) []discoveryCandidate {
	verified := make([]discoveryCandidate, len(candidates))
	var group sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i, candidate := range candidates {
		if ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			checkCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
			defer cancel()
			page, ok := d.get(checkCtx, candidate.url, 64<<10)
			if !ok || !usableDiscoveryURL(page.url) || !page.readable() {
				return
			}
			if !goodDiscoveryTitle(candidate.title) {
				if title := page.title(); title != "" {
					candidate.title = title
				}
			}
			verified[i] = candidate
		})
	}
	group.Wait()
	return slices.DeleteFunc(verified, func(candidate discoveryCandidate) bool { return candidate.url == nil })
}
