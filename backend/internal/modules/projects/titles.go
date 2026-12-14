package projects

import (
	"net/url"
	"strings"

	"github.com/mahtifarahani/hanichishi/backend/internal/ingest"
)

const (
	derivedTitleRunes = 60
	sourceTitleRunes  = 200
	textTitleRunes    = 80
)

// GoalURL returns the URL when the whole goal is a single http(s) URL.
func GoalURL(goal string) (*url.URL, bool) {
	goal = strings.TrimSpace(goal)
	if goal == "" || strings.ContainsAny(goal, " \t\r\n") {
		return nil, false
	}
	u, err := ingest.ParseStartURL(goal)
	return u, err == nil
}

// DeriveTitle makes the provisional project title from the goal: the goal itself shortened to
// about 60 characters at a word boundary, or "host/first-segment" when the goal is a URL.
func DeriveTitle(goal string) string {
	goal = strings.Join(strings.Fields(goal), " ")
	if u, ok := GoalURL(goal); ok {
		t := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
		if seg := firstSegment(u.Path); seg != "" {
			t += "/" + seg
		}
		return truncate(t, derivedTitleRunes)
	}
	r := []rune(goal)
	if len(r) <= derivedTitleRunes {
		return goal
	}
	cut := string(r[:derivedTitleRunes])
	if i := strings.LastIndex(cut, " "); i >= derivedTitleRunes/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:،؛-–") + "…"
}

func firstSegment(p string) string {
	for _, s := range strings.Split(p, "/") {
		if s != "" {
			return s
		}
	}
	return ""
}

// URLSourceTitle is the default title of a URL source: host and path.
func URLSourceTitle(u *url.URL) string {
	t := strings.TrimPrefix(strings.ToLower(u.Host), "www.") + strings.TrimRight(u.EscapedPath(), "/")
	return truncate(t, sourceTitleRunes)
}

// TextSourceTitle is the default title of a pasted text: its first non-empty line.
func TextSourceTitle(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.Join(strings.Fields(strings.TrimLeft(line, "#> \t")), " "); line != "" {
			return truncate(line, textTitleRunes)
		}
	}
	return "متن چسبانده‌شده"
}

// PDFSourceTitle is the default title of an upload: its file name without the extension.
func PDFSourceTitle(filename string) string {
	name := filename
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	if strings.EqualFold(".pdf", strings.ToLower(lastN(name, 4))) {
		name = name[:len(name)-4]
	}
	name = ingest.Clean(name)
	if name = strings.Join(strings.Fields(name), " "); name != "" {
		return truncate(name, sourceTitleRunes)
	}
	return "PDF"
}

func lastN(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[len(s)-n:]
}

func truncate(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max])
	}
	return s
}
