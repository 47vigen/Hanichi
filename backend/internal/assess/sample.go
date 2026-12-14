package assess

import (
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// SourceBudget is how many characters of source material go into the concept-map prompt.
const SourceBudget = 40_000

const (
	minShare       = 150 // below this many characters a document is not worth including
	maxOutlineRows = 40  // headings listed per document
)

// OutlineRow is one chunk of a document: its heading path and, for the first chunks only, an excerpt.
// Ord is nil for a document without chunks.
type OutlineRow struct {
	DocumentID uuid.UUID
	Title      string
	Ord        *int32
	Heading    string
	Excerpt    string
}

// SampleSources renders the documents (rows in reading order) as one text of at most budget
// runes. Every document gets a fair share: short documents keep all they have and hand the
// rest to longer ones. Inside a share the title and heading outline come first, then the
// opening excerpts, so truncation cuts excerpts first. With more documents than fit, an even
// spread of them is kept, in order.
func SampleSources(rows []OutlineRow, budget int) string {
	type doc struct {
		title    string
		headings []string
		seen     map[string]bool
		excerpts []string
	}
	var docs []*doc
	byID := map[uuid.UUID]*doc{}
	for _, r := range rows {
		d := byID[r.DocumentID]
		if d == nil {
			d = &doc{title: oneLine(r.Title), seen: map[string]bool{}}
			byID[r.DocumentID] = d
			docs = append(docs, d)
		}
		if h := oneLine(r.Heading); h != "" && !d.seen[h] && len(d.headings) < maxOutlineRows {
			d.seen[h] = true
			d.headings = append(d.headings, h)
		}
		if e := strings.TrimSpace(r.Excerpt); e != "" {
			d.excerpts = append(d.excerpts, e)
		}
	}
	if len(docs) == 0 {
		return ""
	}
	if limit := budget / minShare; len(docs) > limit {
		keep := make([]*doc, 0, limit)
		for i := 0; i < limit; i++ {
			keep = append(keep, docs[i*len(docs)/limit])
		}
		docs = keep
	}

	blocks := make([][]rune, len(docs))
	for i, d := range docs {
		var b strings.Builder
		fmt.Fprintf(&b, "### %s\n", clip(d.title, 120))
		if len(d.headings) > 0 {
			b.WriteString("Outline: " + strings.Join(d.headings, " | ") + "\n")
		}
		if len(d.excerpts) > 0 {
			b.WriteString("Opening text:\n" + strings.Join(d.excerpts, "\n\n") + "\n")
		}
		blocks[i] = []rune(b.String())
	}

	// Water-filling: the smallest blocks are kept whole, the rest split what remains evenly.
	order := make([]int, len(blocks))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return len(blocks[order[a]]) < len(blocks[order[b]]) })
	alloc := make([]int, len(blocks))
	remaining := budget - 2*len(blocks) // the blank line between blocks counts too
	for k, i := range order {
		share := remaining / (len(order) - k)
		alloc[i] = min(len(blocks[i]), share)
		remaining -= alloc[i]
	}

	var out strings.Builder
	for i, b := range blocks {
		if len(b) > alloc[i] {
			b = append(b[:max(alloc[i]-1, 0):max(alloc[i]-1, 0)], '…')
		}
		out.WriteString(strings.TrimRight(string(b), "\n"))
		out.WriteString("\n\n")
	}
	return strings.TrimSpace(out.String())
}
