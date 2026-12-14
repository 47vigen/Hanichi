package ingest

import (
	"fmt"
	"net/url"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const maxTitleRunes = 200

func mainHeading(root *html.Node) string {
	var best string
	bestRank := 0
	var walk func(*html.Node, int)
	walk = func(n *html.Node, rank int) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "nav", "aside", "footer":
				return
			case "main", "article":
				rank = 3
			case "header":
				if rank < 3 {
					rank = 1
				}
			case "h1":
				if title := nodeTitle(n); title != "" && rank > bestRank {
					best, bestRank = title, rank
				}
				return
			}
			if attr(n, "role") == "main" {
				rank = 3
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, rank)
		}
	}
	walk(root, 2)
	return best
}

func nodeTitle(root *html.Node) string {
	var text strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style" || attr(n, "aria-hidden") == "true") {
			return
		}
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return strings.Join(strings.Fields(Clean(text.String())), " ")
}

type titleEdge struct {
	name   string
	prefix bool
}

type titlePart struct {
	edge titleEdge
	rest string
}

func splitTitle(title string) []titlePart {
	var parts []titlePart
	for _, separator := range []string{" | ", " - ", " – ", " — ", " · ", " :: "} {
		if i := strings.Index(title, separator); i > 0 {
			parts = append(parts, titlePart{titleEdge{strings.ToLower(title[:i]), true}, title[i+len(separator):]})
			j := strings.LastIndex(title, separator)
			parts = append(parts, titlePart{titleEdge{strings.ToLower(title[j+len(separator):]), false}, title[:j]})
		}
	}
	return parts
}

func cleanPageTitle(title, siteName string, pageURL *url.URL) string {
	title = strings.Join(strings.Fields(Clean(title)), " ")
	if title == "" {
		return fallbackTitle(pageURL)
	}
	siteName = strings.ToLower(strings.Join(strings.Fields(siteName), " "))
	host := strings.TrimPrefix(strings.ToLower(pageURL.Hostname()), "www.")
	hostBrand, _, _ := strings.Cut(host, ".")
	brand := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return r
			}
			return -1
		}, s)
	}
	for _, part := range splitTitle(title) {
		name := part.edge.name
		if name == siteName || name == host || brand(name) == brand(hostBrand) ||
			name == "docs" || strings.HasSuffix(name, " docs") || name == "documentation" || strings.HasSuffix(name, " documentation") {
			return part.rest
		}
	}
	return title
}

// Each affix contributes at most one vote per page, even when it appears in both titles.
func countTitleEdges(counts map[titleEdge]int, titles ...string) {
	seen := map[titleEdge]bool{}
	for _, title := range titles {
		title = strings.Join(strings.Fields(Clean(title)), " ")
		for _, part := range splitTitle(title) {
			if !seen[part.edge] {
				counts[part.edge]++
				seen[part.edge] = true
			}
		}
	}
}

func cleanCrawlTitles(docs []Document, counts map[titleEdge]int) {
	titles := map[string]int{}
	for i := range docs {
		for _, part := range splitTitle(docs[i].Title) {
			if counts[part.edge] > len(docs)/2 && counts[part.edge] >= 2 {
				docs[i].Title = part.rest
				break
			}
		}
		docs[i].Title = oneLine(docs[i].Title, maxTitleRunes)
		titles[strings.ToLower(docs[i].Title)]++
	}

	used := map[string]bool{}
	for _, doc := range docs {
		used[strings.ToLower(doc.Title)] = true
	}
	for i := range docs {
		title := docs[i].Title
		if titles[strings.ToLower(title)] == 1 {
			continue
		}
		label := "page"
		if u, err := url.Parse(docs[i].URL); err == nil && u.Hostname() != "" {
			label = path.Base(u.Path)
			if label == "/" || label == "." {
				label = u.Hostname()
			}
		}
		label = oneLine(label, 100)
		suffix := " (" + label + ")"
		candidate := appendTitleSuffix(title, suffix)
		for serial := 2; used[strings.ToLower(candidate)]; serial++ {
			candidate = appendTitleSuffix(title, fmt.Sprintf(" (%s, %d)", label, serial))
		}
		docs[i].Title = candidate
		used[strings.ToLower(candidate)] = true
	}
}

func appendTitleSuffix(title, suffix string) string {
	return oneLine(title, maxTitleRunes-utf8.RuneCountInString(suffix)) + suffix
}
