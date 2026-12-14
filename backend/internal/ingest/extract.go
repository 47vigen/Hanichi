package ingest

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"github.com/go-shiori/go-readability"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// minTextRunes is the least readable text a page must have to count as a document.
const minTextRunes = 80

var mdConverter = htmltomarkdown.NewConverter(
	htmltomarkdown.WithPlugins(base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(), table.NewTablePlugin()),
)

// Page is the result of reading one HTML page.
type Page struct {
	Title    string
	Markdown string
	Links    []*url.URL // absolute http(s) links found anywhere on the page
	titleTag string     // retained for detecting branding shared across the crawl
}

// ParsePage extracts the main content of an HTML page as Markdown and collects its links.
// pageURL is the final URL of the page (after redirects); contentType may be empty.
func ParsePage(body []byte, pageURL *url.URL, contentType string) (Page, error) {
	r, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return Page{}, fmt.Errorf("decode html: %w", err)
	}
	doc, err := html.Parse(r)
	if err != nil {
		return Page{}, fmt.Errorf("parse html: %w", err)
	}

	base := pageURL
	if b := findBase(doc); b != "" {
		if u, err := pageURL.Parse(b); err == nil {
			base = u
		}
	}
	links := extractLinks(doc, base)
	langClasses := codeLanguageClasses(doc)
	heading := mainHeading(doc)
	titleTag := findPageTitle(doc)

	// Readability drops class attributes; keeping language-* lets code fences keep their language.
	p := readability.NewParser()
	p.ClassesToPreserve = append(p.ClassesToPreserve, langClasses...)
	article, err := p.ParseDocument(doc, pageURL)
	if err != nil {
		return Page{}, fmt.Errorf("%w: %v", ErrNoContent, err)
	}
	if utf8.RuneCountInString(strings.TrimSpace(article.TextContent)) < minTextRunes {
		return Page{}, ErrNoContent
	}

	md, err := mdConverter.ConvertString(article.Content, htmltomarkdown.WithDomain(pageURL.Scheme+"://"+pageURL.Host))
	if err != nil {
		return Page{}, fmt.Errorf("convert to markdown: %w", err)
	}
	md = strings.TrimSpace(Clean(md))
	if md == "" {
		return Page{}, ErrNoContent
	}

	title := cleanPageTitle(firstTitle(heading, article.Title, titleTag), article.SiteName, pageURL)
	return Page{Title: title, Markdown: md, Links: links, titleTag: titleTag}, nil
}

func firstTitle(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(Clean(value)) != "" {
			return value
		}
	}
	return ""
}

func findPageTitle(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "title" {
		return nodeTitle(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if title := findPageTitle(c); title != "" {
			return title
		}
	}
	return ""
}

func fallbackTitle(u *url.URL) string {
	last := path.Base(u.Path)
	if last == "." || last == "/" || last == "" {
		return u.Host
	}
	return u.Host + "/" + last
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max])
	}
	return s
}

func findBase(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "base" {
		return attr(n, "href")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if v := findBase(c); v != "" {
			return v
		}
	}
	return ""
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

// skipExt lists file extensions that are never worth fetching as pages.
var skipExt = map[string]bool{
	".pdf": true, ".zip": true, ".gz": true, ".tgz": true, ".tar": true, ".rar": true, ".7z": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true, ".ico": true, ".avif": true,
	".mp3": true, ".mp4": true, ".webm": true, ".mov": true, ".avi": true, ".wav": true,
	".css": true, ".js": true, ".mjs": true, ".json": true, ".xml": true, ".rss": true, ".atom": true,
	".woff": true, ".woff2": true, ".ttf": true, ".otf": true, ".eot": true,
	".exe": true, ".dmg": true, ".apk": true, ".iso": true, ".csv": true, ".xlsx": true, ".docx": true, ".pptx": true,
}

func extractLinks(doc *html.Node, base *url.URL) []*url.URL {
	var out []*url.URL
	seen := map[string]bool{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			if href := attr(n, "href"); href != "" && attr(n, "download") == "" {
				if u, err := base.Parse(href); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
					u.Fragment = ""
					u.User = nil
					if !skipExt[strings.ToLower(path.Ext(u.Path))] && !seen[u.String()] {
						seen[u.String()] = true
						out = append(out, u)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}

// codeLanguageClasses finds class names such as language-ts on <pre> and <code> elements.
func codeLanguageClasses(doc *html.Node) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "pre" || n.Data == "code") {
			for _, c := range strings.Fields(attr(n, "class")) {
				if (strings.HasPrefix(c, "language-") || strings.HasPrefix(c, "lang-")) && !seen[c] {
					seen[c] = true
					out = append(out, c)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}
