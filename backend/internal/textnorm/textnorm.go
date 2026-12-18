// Package textnorm normalises Persian and Latin text for fuzzy matching. Normalize must stay in
// step with the hn_normalize SQL function (migration 00024), which indexes the same text.
package textnorm

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var replacer = strings.NewReplacer(
	"\u064A", "\u06CC", "\u0649", "\u06CC", // Arabic yeh, alef maqsura -> Persian yeh
	"\u0643", "\u06A9", // Arabic kaf -> Persian kaf
	"\u06C0", "\u0647", "\u0629", "\u0647", // heh with yeh above, teh marbuta -> heh
	"\u06F0", "0", "\u06F1", "1", "\u06F2", "2", "\u06F3", "3", "\u06F4", "4",
	"\u06F5", "5", "\u06F6", "6", "\u06F7", "7", "\u06F8", "8", "\u06F9", "9",
	"\u0660", "0", "\u0661", "1", "\u0662", "2", "\u0663", "3", "\u0664", "4",
	"\u0665", "5", "\u0666", "6", "\u0667", "7", "\u0668", "8", "\u0669", "9",
)

func removed(r rune) bool {
	return r == '\u200C' || r == '\u200D' || r == '\u0640' || (r >= '\u064B' && r <= '\u065F') || r == '\u0670'
}

// Normalize unifies Persian/Arabic letter variants and digits, drops ZWNJ, tatweel and diacritics,
// and lowercases. It does not trim or collapse spaces.
func Normalize(s string) string {
	s = replacer.Replace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if !removed(r) {
			b.WriteRune(r)
		}
	}
	return strings.ToLower(b.String())
}

// Goal turns a free-text goal into a search phrase. For a URL it keeps the host (without
// "www.") and path words, so "https://react.dev/learn" becomes "react dev learn".
func Goal(goal string) string {
	goal = strings.TrimSpace(goal)
	if u, err := url.Parse(goal); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		goal = strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") + " " + u.Path
	}
	words := strings.FieldsFunc(Normalize(goal), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.Join(words, " ")
}

var urlNoise = map[string]bool{"www": true, "com": true, "org": true, "net": true, "io": true, "dev": true, "app": true,
	"docs": true, "doc": true, "learn": true, "en": true, "latest": true, "html": true, "index": true, "wiki": true,
	"github": true, "blog": true, "guide": true, "stable": true, "reference": true}

// URLWords returns the distinctive words of an http(s) URL goal (host labels and path words without
// noise such as "com" or "docs"), or nil when goal is not a URL. "https://tanstack.com/query/latest"
// gives ["tanstack", "query"].
func URLWords(goal string) []string {
	u, err := url.Parse(strings.TrimSpace(goal))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil
	}
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(u.Hostname()+" "+u.Path), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(w) >= 3 && !urlNoise[w] && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// goalStopwords are normalised filler words of learning goals ("I want to learn …") that say nothing
// about the topic, so they must not make unrelated groups look similar.
var goalStopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`میخوام میخواهم میخوام خواهم خوام میخواستم دوست دارم دارم بگیرم یاد یادگیری یادبگیرم
		آموزش اموزش اموختن آموختن بیاموزم بخونم بخوانم خوندن خواندن کنم بکنم شروع تمرین برای با به از در و که را رو
		یک یه این اون آن هم تا بر سر کار کردن بشم شوم بشوم چطور چگونه چی چه خوب بهتر بیشتر کامل کاملا اصول مقدماتی
		پیشرفته مبانی دوره کتاب درباره مورد روی خیلی باید بتونم بتوانم حرفه حرفهای ای ها های هایی
		i want to learn learning study the a an and of for with how in on my be get better basics intro introduction course`) {
		goalStopwords[Normalize(w)] = true
	}
}

// GoalTerms returns the distinctive topic words of a free-text goal (normalised, without filler such as
// "می‌خوام … یاد بگیرم"), or nil for URL goals (use URLWords). Latin words need 2+ letters, others 3+.
func GoalTerms(goal string) []string {
	if URLWords(goal) != nil {
		return nil
	}
	var out []string
	for _, w := range strings.Fields(Goal(goal)) {
		min := 3
		if w[0] < 0x80 {
			min = 2
		}
		if utf8.RuneCountInString(w) >= min && !goalStopwords[w] && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

var escapedMarkdownReplacer = strings.NewReplacer(
	`\r\n`, "\n",
	`\n`, "\n",
	`\t`, "\t",
	`\"`, `"`,
)

// UnwrapEscapedMarkdown repairs Markdown text that an LLM or MCP agent accidentally
// double-JSON-encoded (e.g. `"# Title\n\nBody \"quoted\""`) or emitted with literal `\n`
// escapes instead of real newlines. Normal Markdown is returned unchanged.
func UnwrapEscapedMarkdown(s string) string {
	text := s
	for range 2 {
		trimmed := strings.TrimSpace(text)
		if len(trimmed) < 2 || trimmed[0] != '"' || trimmed[len(trimmed)-1] != '"' {
			break
		}
		if !strings.Contains(trimmed, `\n`) && !strings.Contains(trimmed, `\"`) {
			break
		}
		var inner string
		if err := json.Unmarshal([]byte(trimmed), &inner); err != nil || strings.TrimSpace(inner) == "" {
			break
		}
		text = inner
	}
	if !strings.Contains(text, "\n") && strings.Count(text, `\n`) >= 2 {
		trimmed := strings.TrimSpace(text)
		if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
			trimmed = trimmed[1 : len(trimmed)-1]
		}
		text = escapedMarkdownReplacer.Replace(trimmed)
	}
	return text
}
