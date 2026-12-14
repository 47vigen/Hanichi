package starters

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/textnorm"
)

const (
	maxLabel  = 24
	maxGoal   = 300
	maxReason = 140
	maxIdeas  = 6
)

// idea is one AI-written suggestion exactly as the model returns it.
type idea struct {
	Label    string `json:"label"`
	Emoji    string `json:"emoji"`
	Goal     string `json:"goal"`
	Category string `json:"category"`
	Reason   string `json:"reason"`
}

type draft struct {
	Items []idea `json:"items"`
}

// validateIdeas cleans a model answer in place: bad or duplicate items are dropped, at most six stay,
// and the answer is rejected (so the model gets one repair attempt) only when nothing usable is left.
// existing holds titles of the learner's projects; ideas that repeat them are dropped.
func validateIdeas(d *draft, existing []string) error {
	known := make([]string, 0, len(existing))
	for _, title := range existing {
		if n := compact(title); n != "" {
			known = append(known, n)
		}
	}
	seen := map[string]bool{}
	kept := d.Items[:0]
	for _, it := range d.Items {
		it.Label = strings.TrimSpace(it.Label)
		it.Emoji = strings.TrimSpace(it.Emoji)
		it.Goal = strings.TrimSpace(it.Goal)
		it.Category = strings.TrimSpace(it.Category)
		it.Reason = strings.TrimSpace(it.Reason)
		if !validIdea(it) {
			continue
		}
		label, goal := compact(it.Label), compact(it.Goal)
		if seen[label] || seen[goal] || repeatsExisting(label, known) {
			continue
		}
		seen[label], seen[goal] = true, true
		kept = append(kept, it)
		if len(kept) == maxIdeas {
			break
		}
	}
	d.Items = kept
	if len(kept) == 0 {
		return errors.New("no item is valid: each needs a label of at most 24 characters, one emoji, a goal of at most 300 characters (a sentence or an http(s) URL), a category from the list and a short reason; items must differ from each other and from the learner's existing projects")
	}
	return nil
}

func validIdea(it idea) bool {
	n := utf8.RuneCountInString
	switch {
	case it.Label == "" || n(it.Label) > maxLabel,
		it.Goal == "" || n(it.Goal) > maxGoal,
		it.Reason == "" || n(it.Reason) > maxReason,
		!api.GroupCategory(it.Category).Valid(),
		!singleEmoji(it.Emoji),
		hasControl(it.Label) || hasControl(it.Goal) || hasControl(it.Reason):
		return false
	}
	if strings.HasPrefix(strings.ToLower(it.Goal), "http") && !strings.ContainsAny(it.Goal, " \t\n") {
		u, err := url.Parse(it.Goal)
		return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
	}
	return true
}

// singleEmoji accepts one symbol, possibly built from several code points (ZWJ sequences, flags,
// variation selectors): at most eight runes and none of them a letter, digit or space.
func singleEmoji(s string) bool {
	if s == "" || utf8.RuneCountInString(s) > 8 {
		return false
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func hasControl(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) >= 0
}

// compact is a comparison key: normalised, without spaces and punctuation.
func compact(s string) string {
	return strings.Join(strings.FieldsFunc(textnorm.Normalize(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), "")
}

func repeatsExisting(label string, known []string) bool {
	for _, k := range known {
		if k == label || (utf8.RuneCountInString(k) >= 5 && utf8.RuneCountInString(label) >= 5 &&
			(strings.Contains(k, label) || strings.Contains(label, k))) {
			return true
		}
	}
	return false
}
