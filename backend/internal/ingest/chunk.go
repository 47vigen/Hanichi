package ingest

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Chunk sizes, in words. Chunks end at a block boundary once they reach TargetWords and never
// exceed MaxWords or MaxChars; a heading starts a new chunk once the current one has MinWords.
const (
	TargetWords = 600
	MaxWords    = 900
	MinWords    = 150
	MaxChars    = 10000
	headingSep  = " › "
)

// Chunk is a searchable slice of a document.
type Chunk struct {
	Ord         int
	HeadingPath string
	Content     string
}

type blockKind int

const (
	blockText blockKind = iota
	blockCode
	blockHeading
)

type block struct {
	kind  blockKind
	text  string
	level int    // headings
	title string // headings, plain text
	fence string // code: opening fence line, reused when the block must be split
}

var (
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	mdLinkRe   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdMarkupRe = regexp.MustCompile("[*_`]+")
)

func words(s string) int { return len(strings.Fields(s)) }

func parseBlocks(md string) []block {
	var (
		blocks []block
		para   []string
		fence  []string
		inCode bool
		marker string
	)
	flushPara := func() {
		if len(para) > 0 {
			blocks = append(blocks, block{kind: blockText, text: strings.Join(para, "\n")})
			para = nil
		}
	}
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimSpace(line)
		if inCode {
			fence = append(fence, line)
			if strings.HasPrefix(t, marker) && len(strings.Trim(t, marker[:1])) == 0 {
				blocks = append(blocks, block{kind: blockCode, text: strings.Join(fence, "\n"), fence: fence[0]})
				fence, inCode = nil, false
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			flushPara()
			marker = t[:3]
			fence, inCode = []string{line}, true
			continue
		}
		if m := headingRe.FindStringSubmatch(t); m != nil {
			flushPara()
			title := plainHeading(m[2])
			if title != "" {
				blocks = append(blocks, block{kind: blockHeading, text: strings.Repeat("#", len(m[1])) + " " + title, level: len(m[1]), title: title})
			}
			continue
		}
		if t == "" {
			flushPara()
			continue
		}
		para = append(para, line)
	}
	flushPara()
	if inCode { // unterminated fence: keep what was read
		blocks = append(blocks, block{kind: blockCode, text: strings.Join(fence, "\n"), fence: fence[0]})
	}
	return blocks
}

func plainHeading(s string) string {
	s = mdLinkRe.ReplaceAllString(s, "$1")
	s = mdMarkupRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, `\`, "")
	return oneLine(s, 120)
}

type headingEntry struct {
	level int
	title string
}

// ChunkOptions tunes chunking behavior for specific source roles.
type ChunkOptions struct {
	// SplitOnAllHeadings flushes at every Markdown heading regardless of MinWords
	// so short structured roadmap phases keep their own heading_path and chunk.
	SplitOnAllHeadings bool
}

// ChunkMarkdown splits a document into chunks on heading and paragraph boundaries.
// root, when set, is the first element of every heading path (a web page's title);
// without headings and root the path falls back to docTitle.
func ChunkMarkdown(md, docTitle, root string) []Chunk {
	return ChunkMarkdownWithOptions(md, docTitle, root, ChunkOptions{})
}

// ChunkMarkdownWithOptions splits a document into chunks using the supplied options.
func ChunkMarkdownWithOptions(md, docTitle, root string, opts ChunkOptions) []Chunk {
	var (
		chunks []Chunk
		stack  []headingEntry
		cur    []string
		curW   int
		curLen int
		body   bool // cur holds more than headings
		start  string
	)
	path := func() string {
		var parts []string
		if root != "" && !(len(stack) > 0 && strings.EqualFold(stack[0].title, root)) {
			parts = append(parts, oneLine(root, 120))
		}
		for _, h := range stack {
			parts = append(parts, h.title)
		}
		if len(parts) == 0 {
			return oneLine(docTitle, 120)
		}
		return strings.Join(parts, headingSep)
	}
	flush := func() {
		if len(cur) > 0 && body {
			chunks = append(chunks, Chunk{Ord: len(chunks), HeadingPath: start, Content: strings.Join(cur, "\n\n")})
		}
		cur, curW, curLen, body = nil, 0, 0, false
	}
	add := func(text string, isBody bool) {
		if len(cur) == 0 {
			start = path()
		}
		cur = append(cur, text)
		curW += words(text)
		curLen += utf8.RuneCountInString(text)
		body = body || isBody
	}

	for _, b := range parseBlocks(md) {
		if b.kind == blockHeading {
			if body && (opts.SplitOnAllHeadings || curW >= MinWords) {
				flush()
			}
			for len(stack) > 0 && stack[len(stack)-1].level >= b.level {
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, headingEntry{b.level, b.title})
			add(b.text, false)
			if !body {
				// Headings only so far: the chunk is named by the deepest one.
				start = path()
			}
			continue
		}
		bw, bl := words(b.text), utf8.RuneCountInString(b.text)
		if bw > MaxWords || bl > MaxChars {
			pieces := splitBlock(b)
			for i, p := range pieces {
				pw, pl := words(p), utf8.RuneCountInString(p)
				if curW+pw > MaxWords || curLen+pl > MaxChars {
					flush()
				}
				add(p, true)
				if i < len(pieces)-1 {
					flush()
				}
			}
		} else {
			if curW+bw > MaxWords || curLen+bl > MaxChars {
				flush()
			}
			add(b.text, true)
		}
		if curW >= TargetWords {
			flush()
		}
	}
	flush()
	return chunks
}

// splitBlock cuts an oversized block into pieces within the limits: by line for code and
// lists, by sentence for prose, by word as the last resort. Code pieces keep their fences.
func splitBlock(b block) []string {
	units := strings.Split(b.text, "\n")
	if b.kind == blockCode {
		units = units[1:] // drop opening fence; it is re-added to every piece
		if n := len(units); n > 0 && strings.HasPrefix(strings.TrimSpace(units[n-1]), b.fence[:3]) {
			units = units[:n-1]
		}
	} else if len(units) == 1 {
		units = sentences(b.text)
	}
	var expanded []string
	for _, u := range units {
		if words(u) > MaxWords || utf8.RuneCountInString(u) > MaxChars {
			expanded = append(expanded, splitWords(u)...)
		} else {
			expanded = append(expanded, u)
		}
	}

	var pieces []string
	var cur []string
	w, l := 0, 0
	sep := " "
	if b.kind == blockCode || len(strings.Split(b.text, "\n")) > 1 {
		sep = "\n"
	}
	emit := func() {
		if len(cur) == 0 {
			return
		}
		p := strings.Join(cur, sep)
		if b.kind == blockCode {
			p = b.fence + "\n" + p + "\n" + b.fence[:3]
		}
		pieces = append(pieces, p)
		cur, w, l = nil, 0, 0
	}
	for _, u := range expanded {
		uw, ul := words(u), utf8.RuneCountInString(u)
		// Leave room for the fence lines of code pieces.
		if w+uw > MaxWords-2 || l+ul > MaxChars-100 {
			emit()
		}
		cur = append(cur, u)
		w += uw
		l += ul
	}
	emit()
	return pieces
}

// sentences splits after . ! ? ؟ ۔ when whitespace follows.
func sentences(s string) []string {
	var out []string
	rs := []rune(s)
	startIdx := 0
	for i, r := range rs {
		if (r == '.' || r == '!' || r == '?' || r == '؟' || r == '۔') && (i+1 == len(rs) || rs[i+1] == ' ' || rs[i+1] == '\t') {
			if seg := strings.TrimSpace(string(rs[startIdx : i+1])); seg != "" {
				out = append(out, seg)
			}
			startIdx = i + 1
		}
	}
	if seg := strings.TrimSpace(string(rs[startIdx:])); seg != "" {
		out = append(out, seg)
	}
	return out
}

// splitWords cuts text with no better boundary into pieces of at most MaxWords words and MaxChars runes.
func splitWords(s string) []string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		// A single huge unbroken string: cut by characters.
		rs := []rune(s)
		var out []string
		for len(rs) > 0 {
			n := min(len(rs), MaxChars-100)
			out = append(out, string(rs[:n]))
			rs = rs[n:]
		}
		return out
	}
	var out []string
	var cur []string
	l := 0
	for _, f := range fields {
		for utf8.RuneCountInString(f) > MaxChars-100 { // a single token longer than a chunk
			r := []rune(f)
			if len(cur) > 0 {
				out = append(out, strings.Join(cur, " "))
				cur, l = nil, 0
			}
			out = append(out, string(r[:MaxChars-100]))
			f = string(r[MaxChars-100:])
		}
		fl := utf8.RuneCountInString(f) + 1
		if len(cur) >= MaxWords-2 || l+fl > MaxChars-100 {
			out = append(out, strings.Join(cur, " "))
			cur, l = nil, 0
		}
		cur = append(cur, f)
		l += fl
	}
	if len(cur) > 0 {
		out = append(out, strings.Join(cur, " "))
	}
	return out
}
