// Package roadmap deterministically parses structured learner-supplied roadmaps/syllabi
// (in Persian or English Markdown) without making any AI calls.
package roadmap

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const MaxSynthesizedConcepts = 24

// Topic is one bulleted topic inside a phase.
type Topic struct {
	Title      string   `json:"title"`
	Subtopics  []string `json:"subtopics,omitempty"`
	EstMinutes int      `json:"estMinutes"`
}

// Phase is one ordered stage/module/week block of a roadmap.
type Phase struct {
	Index           int      `json:"index"` // 1-based
	Title           string   `json:"title"`
	TimeframeHint   string   `json:"timeframeHint,omitempty"`
	WeeksMin        int      `json:"weeksMin,omitempty"`
	WeeksMax        int      `json:"weeksMax,omitempty"`
	Description     string   `json:"description,omitempty"`
	Topics          []Topic  `json:"topics,omitempty"`
	ReviewQuestions []string `json:"reviewQuestions,omitempty"`
}

// Resource is a recommended external book, course, repo, or channel mentioned in a roadmap.
type Resource struct {
	Title string `json:"title"`
	Note  string `json:"note,omitempty"`
	URL   string `json:"url,omitempty"`
}

// DurationHint is an author-stated duration range extracted from the roadmap text.
type DurationHint struct {
	WeeksMin        int    `json:"weeksMin,omitempty"`
	WeeksMax        int    `json:"weeksMax,omitempty"`
	DailyMinutesMin int    `json:"dailyMinutesMin,omitempty"`
	DailyMinutesMax int    `json:"dailyMinutesMax,omitempty"`
	Raw             string `json:"raw,omitempty"`
}

// ParsedRoadmap is the structured representation extracted from raw roadmap text.
type ParsedRoadmap struct {
	HasStructure     bool          `json:"hasStructure"`
	Title            string        `json:"title,omitempty"`
	Intro            string        `json:"intro,omitempty"`
	Phases           []Phase       `json:"phases,omitempty"`
	PracticeProjects []string      `json:"practiceProjects,omitempty"`
	PracticeLoop     []string      `json:"practiceLoop,omitempty"`
	Resources        []Resource    `json:"resources,omitempty"`
	Duration         *DurationHint `json:"duration,omitempty"`
	TotalEstMinutes  int           `json:"totalEstMinutes"`
}

// SynthesizedConcept is a concept derived deterministically from a parsed roadmap (for skipped_beginner).
type SynthesizedConcept struct {
	Title      string
	Summary    string
	PhaseIndex int
	PhaseTitle string
	EstMinutes int
	IsCore     bool
	Prereqs    []int // 0-based indices into the returned slice
}

var (
	chatPrefixRe  = regexp.MustCompile(`^\s*\[[^\]]{4,32}\]\s*[^:\n]{1,40}:\s*`)
	mdHeadingRe   = regexp.MustCompile(`^\s*(#{1,6})\s+(.+?)\s*#*\s*$`)
	boldHeaderRe  = regexp.MustCompile(`^\s*\*\*(.{4,120})\*\*\s*$`)
	phasePrefixRe = regexp.MustCompile(`(?i)^(فاز|مرحله|فصل|بخش|ماژول|هفته|گام|بخش|phase|stage|module|week|chapter|section|part)\s*([0-9]+)\s*[:\-–—.]?\s*(.*)$`)
	weekRangeRe   = regexp.MustCompile(`(?i)(?:هفته(?:‌|\s)*های?|هفته|weeks?|wk)\s*([0-9]+)(?:\s*(?:تا|و|الی|-|–|—|to)\s*([0-9]+))?`)
	totalWeeksRe  = regexp.MustCompile(`(?i)([0-9]+)(?:\s*(?:تا|الی|-|–|—|to)\s*([0-9]+))?\s*(?:هفته|weeks?)`)
	dailyHoursRe  = regexp.MustCompile(`(?i)(?:روزی|روزانه|هر\s*روز)?\s*([0-9]+(?:\.[0-9]+)?)(?:\s*(?:تا|الی|-|–|—|to)\s*([0-9]+(?:\.[0-9]+)?))?\s*(?:ساعت|hours?|hrs?)(?:\s*(?:در\s*روز|مطالعه|تمرین|/\s*day|per\s*day|daily))?`)
	dailyMinsRe   = regexp.MustCompile(`(?i)(?:روزی|روزانه|هر\s*روز)?\s*([0-9]+)(?:\s*(?:تا|الی|-|–|—|to)\s*([0-9]+))?\s*(?:دقیقه|minutes?|mins?)(?:\s*(?:در\s*روز|مطالعه|تمرین|/\s*day|per\s*day|daily))?`)
	practiceHdrRe = regexp.MustCompile(`(?i)(تمرین|پروژه|پروژه‌های|کارگاه|practice|project|capstone|hands[\s-]*on)`)
	resourceHdrRe = regexp.MustCompile(`(?i)(منابع|منبع|کتاب|مراجع|resources?|references?|reading|books?)`)
	questionCueRe = regexp.MustCompile(`(?i)(سوال|سؤال|بپرسی|از\s*ai|question|ask\s*ai|review\s*question|چک[\x{200c}\s]*لیست)`)
	keyConceptHdr = regexp.MustCompile(`(?i)^\*?\*?(مفاهیم\s*کلیدی|سرفصل|مباحث|موضوعات|key\s*concepts?|topics?|concepts?)\*?\*?\s*:?\s*$`)
	bulletRe      = regexp.MustCompile(`^(\s*)(?:[-*•▪◦]|\d+[.)])\s+(.+)$`)
	inlineProjRe  = regexp.MustCompile(`(?:مثلاً|مثل|پروژه[^:(]*)\s*[:：]?\s*\(([^)]{10,300})\)`)
	numberedSegRe = regexp.MustCompile(`(?:^|[،,;]\s*)[0-9]+\.\s*`)
	urlRe         = regexp.MustCompile(`https?://[^\s)\]>]+`)
	hrRe          = regexp.MustCompile(`^\s*(?:[-*_]\s*){3,}$`)
	parenHintRe   = regexp.MustCompile(`\(([^()]{2,60})\)`)
)

// NormalizeDigits converts Persian (۰-۹) and Arabic-Indic (٠-٩) numerals to ASCII digits.
func NormalizeDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// LooksLikeRoadmap reports whether raw text parses as a multi-phase structured roadmap.
func LooksLikeRoadmap(raw string) bool {
	return Parse(raw).HasStructure
}

// Parse deterministically extracts phases, topics, review questions, practice projects,
// recommended resources, and duration hints from Markdown or structured plain text.
func Parse(raw string) ParsedRoadmap {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	lines := strings.Split(raw, "\n")

	type sectionKind int
	const (
		secIntro sectionKind = iota
		secPhase
		secPractice
		secResources
	)
	type rawSection struct {
		kind  sectionKind
		title string
		lines []string
	}

	var sections []rawSection
	cur := rawSection{kind: secIntro}
	inFence := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			cur.lines = append(cur.lines, line)
			continue
		}
		if inFence {
			cur.lines = append(cur.lines, line)
			continue
		}
		// Strip accidental chat export prefixes like "[2026/12/9 11:51] Name: ### فاز ۵: ..."
		cleanedLine := chatPrefixRe.ReplaceAllString(line, "")
		if hrRe.MatchString(cleanedLine) {
			continue
		}

		hdrTitle, isHdr := detectSectionHeader(cleanedLine)
		if isHdr {
			if len(cur.lines) > 0 || cur.title != "" {
				sections = append(sections, cur)
			}
			kind := sectionKind(classifyHeader(hdrTitle))
			cur = rawSection{kind: kind, title: hdrTitle}
			continue
		}
		cur.lines = append(cur.lines, cleanedLine)
	}
	if len(cur.lines) > 0 || cur.title != "" {
		sections = append(sections, cur)
	}

	var out ParsedRoadmap
	out.Duration = extractDurationHint(raw)

	var introParts []string
	phaseIdx := 0

	for _, sec := range sections {
		switch sec.kind {
		case secIntro:
			text := strings.TrimSpace(strings.Join(sec.lines, "\n"))
			if text != "" {
				introParts = append(introParts, text)
			}
		case secPractice:
			projs, loop := parsePracticeSection(sec.lines)
			out.PracticeProjects = append(out.PracticeProjects, projs...)
			out.PracticeLoop = append(out.PracticeLoop, loop...)
		case secResources:
			out.Resources = append(out.Resources, parseResourceSection(sec.lines)...)
		case secPhase:
			phaseIdx++
			p := parsePhaseSection(phaseIdx, sec.title, sec.lines)
			out.Phases = append(out.Phases, p)
		}
	}

	if len(introParts) > 0 {
		out.Intro = clipRunes(strings.Join(introParts, "\n\n"), 1500)
	}
	if len(out.Phases) > 0 {
		out.Title = deriveRoadmapTitle(out.Intro, out.Phases)
	}

	// Calculate total estimated minutes from topics + practice projects.
	total := 0
	totalTopics := 0
	for i := range out.Phases {
		for _, t := range out.Phases[i].Topics {
			total += t.EstMinutes
			totalTopics++
		}
		if len(out.Phases[i].Topics) == 0 {
			total += 90
		}
		if len(out.Phases[i].ReviewQuestions) > 0 {
			total += 20
		}
	}
	total += len(out.PracticeProjects) * 180
	out.TotalEstMinutes = total
	out.HasStructure = len(out.Phases) >= 2 && (totalTopics >= 3 || len(out.Phases) >= 3)

	// Fill duration weeks from phase week ranges if global hint didn't specify weeks.
	maxWeek := 0
	for _, p := range out.Phases {
		if p.WeeksMax > maxWeek {
			maxWeek = p.WeeksMax
		}
	}
	if maxWeek > 0 {
		if out.Duration == nil {
			out.Duration = &DurationHint{WeeksMin: maxWeek, WeeksMax: maxWeek, Raw: fmt.Sprintf("%d هفته", maxWeek)}
		} else if out.Duration.WeeksMax == 0 {
			out.Duration.WeeksMin = maxWeek
			out.Duration.WeeksMax = maxWeek
		}
	}

	return out
}

func detectSectionHeader(line string) (string, bool) {
	if m := mdHeadingRe.FindStringSubmatch(line); m != nil {
		title := stripMarkdownEmphasis(strings.TrimSpace(m[2]))
		if title != "" {
			return title, true
		}
	}
	trimmed := strings.TrimSpace(line)
	if m := boldHeaderRe.FindStringSubmatch(trimmed); m != nil {
		inner := stripMarkdownEmphasis(strings.TrimSpace(m[1]))
		if isLikelySectionTitle(inner) {
			return inner, true
		}
	}
	// Bare phase heading like "فاز ۱: چرخه درخواست" or "Phase 2: Databases" without '#'
	norm := NormalizeDigits(trimmed)
	if phasePrefixRe.MatchString(norm) && utf8.RuneCountInString(trimmed) <= 120 && !strings.HasPrefix(trimmed, "-") && !strings.HasPrefix(trimmed, "*") {
		return stripMarkdownEmphasis(trimmed), true
	}
	return "", false
}

func isLikelySectionTitle(s string) bool {
	norm := NormalizeDigits(s)
	return phasePrefixRe.MatchString(norm) || practiceHdrRe.MatchString(norm) || resourceHdrRe.MatchString(norm)
}

func classifyHeader(title string) int {
	norm := NormalizeDigits(title)
	// Order matters: explicit "فاز ۱" / "Phase 1" is always a phase, even if it contains "پروژه".
	if phasePrefixRe.MatchString(norm) {
		return 1 // secPhase
	}
	if resourceHdrRe.MatchString(norm) {
		return 3 // secResources
	}
	if practiceHdrRe.MatchString(norm) {
		return 2 // secPractice
	}
	return 1 // secPhase
}

func parsePhaseSection(index int, rawTitle string, lines []string) Phase {
	p := Phase{Index: index, Title: cleanTitle(rawTitle)}
	normTitle := NormalizeDigits(rawTitle)
	if m := weekRangeRe.FindStringSubmatch(normTitle); m != nil {
		w1, _ := strconv.Atoi(m[1])
		w2 := w1
		if m[2] != "" {
			w2, _ = strconv.Atoi(m[2])
		}
		if w1 > 0 && w2 >= w1 && w2 <= 104 {
			p.WeeksMin, p.WeeksMax = w1, w2
			if hm := parenHintRe.FindStringSubmatch(rawTitle); hm != nil && weekRangeRe.MatchString(NormalizeDigits(hm[1])) {
				p.TimeframeHint = strings.TrimSpace(hm[1])
			} else {
				p.TimeframeHint = strings.TrimSpace(m[0])
			}
		}
	}

	var descLines []string
	var baseIndent = -1
	inReviewBlock := false

	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if m := bulletRe.FindStringSubmatch(NormalizeDigitsLeadingBullet(rawLine)); m != nil {
			indent := visualIndent(m[1])
			text := stripMarkdownEmphasis(strings.TrimSpace(m[2]))
			if text == "" {
				continue
			}
			// Skip wrapper label like "* مفاهیم کلیدی:"
			if keyConceptHdr.MatchString(text) {
				inReviewBlock = false
				baseIndent = -1
				continue
			}
			// Check for AI review questions line (e.g. "* سوالی که باید بتونی از AI بپرسی: «...»")
			if questionCueRe.MatchString(text) && (strings.Contains(text, "؟") || strings.Contains(text, "?") || strings.Contains(text, "«")) {
				inReviewBlock = true
				qs := extractQuestionsFromLine(text)
				p.ReviewQuestions = append(p.ReviewQuestions, qs...)
				continue
			}
			if questionCueRe.MatchString(text) && strings.HasSuffix(text, ":") {
				inReviewBlock = true
				continue
			}
			if inReviewBlock && (strings.Contains(text, "؟") || strings.Contains(text, "?")) {
				p.ReviewQuestions = append(p.ReviewQuestions, text)
				continue
			}
			inReviewBlock = false

			if baseIndent == -1 || indent <= baseIndent {
				baseIndent = indent
				topic := makeTopic(text)
				p.Topics = append(p.Topics, topic)
			} else if len(p.Topics) > 0 {
				last := &p.Topics[len(p.Topics)-1]
				last.Subtopics = append(last.Subtopics, text)
				last.EstMinutes = estimateTopicMinutes(last.Title, last.Subtopics)
			} else {
				p.Topics = append(p.Topics, makeTopic(text))
			}
			continue
		}

		// Non-bullet line inside phase
		clean := stripMarkdownEmphasis(trimmed)
		if questionCueRe.MatchString(clean) && (strings.Contains(clean, "؟") || strings.Contains(clean, "?")) {
			p.ReviewQuestions = append(p.ReviewQuestions, extractQuestionsFromLine(clean)...)
			continue
		}
		if len(p.Topics) == 0 && len(descLines) < 2 {
			descLines = append(descLines, clean)
		}
	}

	if len(descLines) > 0 {
		p.Description = clipRunes(strings.Join(descLines, " "), 300)
	}
	return p
}

func makeTopic(text string) Topic {
	// Split "Title: details" if the part before colon is concise, keeping details as subtopic context.
	title := text
	var subs []string
	if idx := strings.IndexAny(text, ":："); idx > 0 && idx < 90 {
		head := strings.TrimSpace(text[:idx])
		tail := strings.TrimSpace(text[idx+1:])
		if head != "" && tail != "" && utf8.RuneCountInString(head) <= 75 {
			title = head
			subs = append(subs, tail)
		}
	}
	return Topic{
		Title:      clipRunes(title, 120),
		Subtopics:  subs,
		EstMinutes: estimateTopicMinutes(title, subs),
	}
}

func estimateTopicMinutes(title string, subs []string) int {
	// Count sub-items by commas/arrows/parenthetical trade-offs to reflect real depth.
	complexity := 0
	for _, s := range subs {
		complexity += 1 + strings.Count(s, "،") + strings.Count(s, ",") + strings.Count(s, "→")
	}
	complexity += strings.Count(title, "در برابر") + strings.Count(strings.ToLower(title), " vs ")
	est := 45 + complexity*15
	return max(35, min(150, est))
}

func extractQuestionsFromLine(line string) []string {
	// Strip leading cue up to first colon if present.
	body := line
	if idx := strings.IndexAny(line, ":："); idx >= 0 {
		after := strings.TrimSpace(line[idx+1:])
		if after != "" {
			body = after
		}
	}
	body = strings.Trim(body, "«»\"' ")
	if body == "" {
		return nil
	}
	return []string{clipRunes(body, 400)}
}

func parsePracticeSection(lines []string) (projects []string, loop []string) {
	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		clean := stripMarkdownEmphasis(trimmed)
		// Look for inline numbered projects in parentheses like "(مثلاً: ۱. کوتاه‌کننده لینک، ۲. سیستم رزرو بلیط...)"
		if m := inlineProjRe.FindStringSubmatch(clean); m != nil {
			inner := NormalizeDigits(m[1])
			parts := numberedSegRe.Split(inner, -1)
			for _, part := range parts {
				part = strings.Trim(strings.TrimSpace(part), "،,;.")
				if utf8.RuneCountInString(part) >= 4 {
					projects = append(projects, clipRunes(part, 160))
				}
			}
			continue
		}
		if m := bulletRe.FindStringSubmatch(NormalizeDigitsLeadingBullet(rawLine)); m != nil {
			item := stripMarkdownEmphasis(strings.TrimSpace(m[2]))
			if item != "" {
				loop = append(loop, clipRunes(item, 300))
			}
		}
	}
	return projects, loop
}

func parseResourceSection(lines []string) []Resource {
	var out []Resource
	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		text := trimmed
		if m := bulletRe.FindStringSubmatch(NormalizeDigitsLeadingBullet(rawLine)); m != nil {
			text = strings.TrimSpace(m[2])
		}
		text = stripMarkdownEmphasis(text)
		if text == "" {
			continue
		}
		r := Resource{}
		if u := urlRe.FindString(text); u != "" {
			r.URL = u
			text = strings.TrimSpace(strings.ReplaceAll(text, u, ""))
		}
		textTrim := strings.TrimRight(text, ".،؛ ")
		// Split parenthetical note like "ByteByteGo (ویدیوهای یوتیوب...)."
		if open := strings.IndexRune(textTrim, '('); open > 2 && strings.HasSuffix(textTrim, ")") {
			r.Title = strings.TrimSpace(textTrim[:open])
			r.Note = strings.TrimSpace(textTrim[open+1 : len(textTrim)-1])
		} else if idx := strings.Index(textTrim, " — "); idx > 2 {
			r.Title = strings.TrimSpace(textTrim[:idx])
			r.Note = strings.TrimSpace(textTrim[idx+len(" — "):])
		} else if idx := strings.Index(textTrim, " - "); idx > 2 {
			r.Title = strings.TrimSpace(textTrim[:idx])
			r.Note = strings.TrimSpace(textTrim[idx+len(" - "):])
		} else if idx := strings.Index(textTrim, ": "); idx > 2 && idx < 90 {
			r.Title = strings.TrimSpace(textTrim[:idx])
			r.Note = strings.TrimSpace(textTrim[idx+2:])
		} else {
			r.Title = textTrim
		}
		r.Title = clipRunes(strings.Trim(r.Title, ".:؛، "), 160)
		r.Note = clipRunes(r.Note, 300)
		if r.Title != "" {
			out = append(out, r)
		}
	}
	return out
}

func extractDurationHint(raw string) *DurationHint {
	norm := NormalizeDigits(raw)
	hint := &DurationHint{}
	if m := totalWeeksRe.FindStringSubmatch(norm); m != nil {
		w1, _ := strconv.Atoi(m[1])
		w2 := w1
		if m[2] != "" {
			w2, _ = strconv.Atoi(m[2])
		}
		if w1 >= 1 && w2 >= w1 && w2 <= 104 {
			hint.WeeksMin, hint.WeeksMax = w1, w2
		}
	}
	if m := dailyHoursRe.FindStringSubmatch(norm); m != nil {
		h1, _ := strconv.ParseFloat(m[1], 64)
		h2 := h1
		if m[2] != "" {
			h2, _ = strconv.ParseFloat(m[2], 64)
		}
		if h1 >= 0.25 && h2 >= h1 && h2 <= 12 {
			hint.DailyMinutesMin = int(h1 * 60)
			hint.DailyMinutesMax = int(h2 * 60)
		}
	} else if m := dailyMinsRe.FindStringSubmatch(norm); m != nil {
		m1, _ := strconv.Atoi(m[1])
		m2 := m1
		if m[2] != "" {
			m2, _ = strconv.Atoi(m[2])
		}
		if m1 >= 10 && m2 >= m1 && m2 <= 480 {
			hint.DailyMinutesMin = m1
			hint.DailyMinutesMax = m2
		}
	}
	if hint.WeeksMin == 0 && hint.DailyMinutesMin == 0 {
		return nil
	}
	var parts []string
	if hint.WeeksMin > 0 {
		if hint.WeeksMax > hint.WeeksMin {
			parts = append(parts, fmt.Sprintf("%d تا %d هفته", hint.WeeksMin, hint.WeeksMax))
		} else {
			parts = append(parts, fmt.Sprintf("%d هفته", hint.WeeksMin))
		}
	}
	if hint.DailyMinutesMin > 0 {
		if hint.DailyMinutesMax > hint.DailyMinutesMin {
			parts = append(parts, fmt.Sprintf("روزی %s تا %s", formatMinShort(hint.DailyMinutesMin), formatMinShort(hint.DailyMinutesMax)))
		} else {
			parts = append(parts, fmt.Sprintf("روزی %s", formatMinShort(hint.DailyMinutesMin)))
		}
	}
	hint.Raw = strings.Join(parts, " · ")
	return hint
}

func formatMinShort(m int) string {
	if m%60 == 0 {
		return fmt.Sprintf("%d ساعت", m/60)
	}
	return fmt.Sprintf("%d دقیقه", m)
}

// FormatForPrompt formats a parsed roadmap compactly and losslessly (within maxRunes) for LLM prompts.
func FormatForPrompt(p ParsedRoadmap, maxRunes int) string {
	var b strings.Builder
	if p.Intro != "" {
		b.WriteString("Learner framing & approach:\n")
		b.WriteString(p.Intro)
		b.WriteString("\n\n")
	}
	if p.Duration != nil && p.Duration.Raw != "" {
		fmt.Fprintf(&b, "Author-stated duration: %s\n\n", p.Duration.Raw)
	}
	for _, ph := range p.Phases {
		fmt.Fprintf(&b, "Phase %d: %s", ph.Index, ph.Title)
		if ph.TimeframeHint != "" && !strings.Contains(ph.Title, ph.TimeframeHint) {
			fmt.Fprintf(&b, " (%s)", ph.TimeframeHint)
		}
		b.WriteString("\n")
		if ph.Description != "" {
			fmt.Fprintf(&b, "  Context: %s\n", ph.Description)
		}
		for _, t := range ph.Topics {
			if len(t.Subtopics) > 0 {
				fmt.Fprintf(&b, "  - %s: %s (~%dm)\n", t.Title, strings.Join(t.Subtopics, "; "), t.EstMinutes)
			} else {
				fmt.Fprintf(&b, "  - %s (~%dm)\n", t.Title, t.EstMinutes)
			}
		}
		for _, q := range ph.ReviewQuestions {
			fmt.Fprintf(&b, "  * Review question: %s\n", q)
		}
		b.WriteString("\n")
	}
	if len(p.PracticeProjects) > 0 {
		b.WriteString("Practice projects:\n")
		for i, proj := range p.PracticeProjects {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, proj)
		}
	}
	if len(p.PracticeLoop) > 0 {
		b.WriteString("Practice workflow:\n")
		for i, step := range p.PracticeLoop {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, step)
		}
		b.WriteString("\n")
	}
	if len(p.Resources) > 0 {
		b.WriteString("Recommended resources (external — NOT uploaded documents):\n")
		for _, r := range p.Resources {
			if r.Note != "" {
				fmt.Fprintf(&b, "  - %s (%s)\n", r.Title, r.Note)
			} else {
				fmt.Fprintf(&b, "  - %s\n", r.Title)
			}
		}
	}
	return clipRunes(strings.TrimSpace(b.String()), maxRunes)
}

// SynthesizeConcepts deterministically builds up to MaxSynthesizedConcepts concepts from a parsed roadmap
// so skipped_beginner learners still get a phase-aligned concept map with 0 AI calls.
func SynthesizeConcepts(p ParsedRoadmap) []SynthesizedConcept {
	if !p.HasStructure {
		return nil
	}
	var out []SynthesizedConcept
	perPhaseMax := max(1, MaxSynthesizedConcepts/max(1, len(p.Phases)))
	prevPhaseLast := -1
	for _, ph := range p.Phases {
		if len(out) >= MaxSynthesizedConcepts {
			break
		}
		phaseStart := len(out)
		if len(ph.Topics) == 0 {
			c := SynthesizedConcept{
				Title:      clipRunes(ph.Title, 80),
				Summary:    firstNonEmpty(ph.Description, "مباحث کلیدی "+ph.Title),
				PhaseIndex: ph.Index,
				PhaseTitle: ph.Title,
				EstMinutes: 120,
				IsCore:     true,
			}
			if prevPhaseLast >= 0 {
				c.Prereqs = []int{prevPhaseLast}
			}
			out = append(out, c)
		} else {
			limit := min(len(ph.Topics), min(perPhaseMax, MaxSynthesizedConcepts-len(out)))
			for j := 0; j < limit; j++ {
				t := ph.Topics[j]
				summary := t.Title
				if len(t.Subtopics) > 0 {
					summary = t.Title + ": " + strings.Join(t.Subtopics, "؛ ")
				}
				c := SynthesizedConcept{
					Title:      clipRunes(t.Title, 80),
					Summary:    clipRunes(summary, 350),
					PhaseIndex: ph.Index,
					PhaseTitle: ph.Title,
					EstMinutes: t.EstMinutes,
					IsCore:     true,
				}
				if j == 0 && prevPhaseLast >= 0 {
					c.Prereqs = []int{prevPhaseLast}
				} else if j > 0 {
					c.Prereqs = []int{len(out) - 1}
				}
				out = append(out, c)
			}
		}
		if len(out) > phaseStart {
			prevPhaseLast = len(out) - 1
		}
	}
	return out
}

func NormalizeDigitsLeadingBullet(line string) string {
	// Only normalize leading numbered list prefix so display text keeps original Persian numerals.
	trimmed := strings.TrimLeft(line, " \t")
	indent := line[:len(line)-len(trimmed)]
	i := 0
	for _, r := range trimmed {
		if (r >= '۰' && r <= '۹') || (r >= '٠' && r <= '٩') || (r >= '0' && r <= '9') {
			i += utf8.RuneLen(r)
			continue
		}
		break
	}
	if i > 0 {
		return indent + NormalizeDigits(trimmed[:i]) + trimmed[i:]
	}
	return line
}

func visualIndent(s string) int {
	n := 0
	for _, r := range s {
		if r == '\t' {
			n += 4
		} else {
			n++
		}
	}
	return n
}

func stripMarkdownEmphasis(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	return strings.TrimSpace(s)
}

func cleanTitle(s string) string {
	s = stripMarkdownEmphasis(s)
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	return clipRunes(s, 120)
}

func deriveRoadmapTitle(intro string, phases []Phase) string {
	if len(phases) > 0 {
		return fmt.Sprintf("مسیر %d فازی (%s … %s)", len(phases), clipRunes(phases[0].Title, 32), clipRunes(phases[len(phases)-1].Title, 32))
	}
	return clipRunes(intro, 80)
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func clipRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:n]))
}
