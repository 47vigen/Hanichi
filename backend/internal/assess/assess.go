// Package assess holds the model-facing logic of the level test: the prompts, the JSON
// shapes the model must return, and the server-side validation and normalisation of what
// it returns. It does no I/O; internal/jobs runs the stages and internal/modules/assessment
// serves them.
package assess

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
)

// Limits the server enforces whatever the model answers.
const (
	MinConcepts        = 3
	MaxConcepts        = 15
	MaxConceptsRoadmap = 24
	MinQuestions       = 2
	MaxQuestions       = 16
	MaxAllNone         = 3 // legacy fallback; self-check all-none now completes without quiz
	MinOptions         = 4
	MaxOptions         = 5
	maxTitleRunes      = 80
	maxTextRunes       = 700
	maxPromptLen       = 4000
	maxListItems       = 6
)

// Ratings, kinds, masteries and levels as stored (they equal the API enum values).
const (
	RatingKnow = "know"
	RatingSome = "some"
	RatingNone = "none"

	KindSingleChoice = "single_choice"
	KindShortText    = "short_text"
)

var (
	masteries = map[string]bool{"none": true, "weak": true, "partial": true, "solid": true}
	levels    = map[string]bool{"beginner": true, "intermediate": true, "advanced": true}
)

// ---------------------------------------------------------------- schemas

func obj(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

func arr(items map[string]any) map[string]any { return map[string]any{"type": "array", "items": items} }

var (
	str    = map[string]any{"type": "string"}
	strArr = arr(str)
)

func enum(vals ...string) map[string]any {
	e := make([]any, len(vals))
	for i, v := range vals {
		e[i] = v
	}
	return map[string]any{"type": "string", "enum": e}
}

// MapSchema is the JSON shape of the concept-map stage.
var MapSchema = &ai.JSONSchema{Name: "concept_map", Schema: obj(map[string]any{
	"concepts": arr(obj(map[string]any{
		"key": str, "title": str, "summary": str, "analogy": str, "prerequisites": strArr,
		"phase_index": map[string]any{"type": "integer"},
		"est_minutes": map[string]any{"type": "integer"},
		"is_core":     map[string]any{"type": "boolean"},
	}, "key", "title", "summary", "analogy", "prerequisites", "phase_index", "est_minutes", "is_core")),
}, "concepts")}

// QuestionsSchema is the JSON shape of the question-writing stage.
var QuestionsSchema = &ai.JSONSchema{Name: "assessment_questions", Schema: obj(map[string]any{
	"questions": arr(obj(map[string]any{
		"concept": str, "kind": enum(KindSingleChoice, KindShortText), "prompt": str,
		"options": strArr, "correct_index": map[string]any{"type": "integer"}, "rubric": str,
	}, "concept", "kind", "prompt", "options", "correct_index", "rubric")),
}, "questions")}

// GradeSchema is the JSON shape of the grading stage.
var GradeSchema = &ai.JSONSchema{Name: "assessment_grading", Schema: obj(map[string]any{
	"questions": arr(obj(map[string]any{
		"n": map[string]any{"type": "integer"}, "score": map[string]any{"type": "number"}, "feedback": str,
	}, "n", "score", "feedback")),
	"concepts": arr(obj(map[string]any{
		"key": str, "mastery": enum("none", "weak", "partial", "solid"), "note": str,
	}, "key", "mastery", "note")),
	"result": obj(map[string]any{
		"level": enum("beginner", "intermediate", "advanced"), "summary": str,
		"strengths": strArr, "gaps": strArr, "start_concept": str,
	}, "level", "summary", "strengths", "gaps", "start_concept"),
}, "questions", "concepts", "result")}

// ---------------------------------------------------------------- concept map

// MapOutput is what the model returns for the concept map.
type MapOutput struct {
	Concepts []struct {
		Key           string   `json:"key"`
		Title         string   `json:"title"`
		Summary       string   `json:"summary"`
		Analogy       *string  `json:"analogy"`
		Prerequisites []string `json:"prerequisites"`
		PhaseIndex    *int     `json:"phase_index"`
		EstMinutes    *int     `json:"est_minutes"`
		IsCore        *bool    `json:"is_core"`
	} `json:"concepts"`
}

// Concept is a validated concept in learning order. Prereqs are indexes into the same slice.
type Concept struct {
	Title, Summary string
	Analogy        string // "" = none
	Prereqs        []int
	PhaseIndex     int    // 1-based when aligned to a roadmap phase, else 0
	PhaseTitle     string // empty when not aligned to a phase
	EstMinutes     int    // 10..600 (0 = unset)
	IsCore         bool
}

// Key is how later stages name concept i (0-based) to the model.
func Key(i int) string { return "c" + strconv.Itoa(i+1) }

// ParseKey is the inverse of Key; it also accepts a bare number.
func ParseKey(s string) (int, bool) {
	s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "c")
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, false
	}
	return n - 1, true
}

// CheckMap validates the model's concept map, in place, as far as the model can fix it
// (the error goes back to it for the repair attempt). Everything else is normalised by Build.
func CheckMap(o *MapOutput) error {
	return CheckMapForRoadmap(o, 0)
}

// CheckMapForRoadmap validates the concept map and, when roadmapPhases > 0, ensures every phase
// (1..roadmapPhases) is represented by at least one concept.
func CheckMapForRoadmap(o *MapOutput, roadmapPhases int) error {
	if len(o.Concepts) < MinConcepts {
		return fmt.Errorf("return at least %d concepts (5-15 expected), got %d", MinConcepts, len(o.Concepts))
	}
	persian := 0
	seenPhases := make(map[int]bool, roadmapPhases)
	for i, c := range o.Concepts {
		if strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Summary) == "" {
			return fmt.Errorf("concept %d needs a non-empty title and summary", i+1)
		}
		if hasPersian(c.Summary) {
			persian++
		}
		if c.PhaseIndex != nil && *c.PhaseIndex >= 1 && *c.PhaseIndex <= roadmapPhases {
			seenPhases[*c.PhaseIndex] = true
		}
	}
	if persian*2 < len(o.Concepts) {
		return fmt.Errorf("write the summaries in Persian")
	}
	if roadmapPhases >= 2 {
		var missing []string
		for p := 1; p <= roadmapPhases; p++ {
			if !seenPhases[p] {
				missing = append(missing, strconv.Itoa(p))
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("every roadmap phase (1..%d) must have at least one concept with matching phase_index; missing phases: %s",
				roadmapPhases, strings.Join(missing, ", "))
		}
	}
	return nil
}

// Build turns a checked model output into concepts in learning order: at most MaxConcepts,
// text clamped, unknown / self / duplicate prerequisites dropped, cycles broken (an edge that
// would close a cycle is removed). The analogy is dropped unless the learner listed known topics.
func (o *MapOutput) Build(hasKnownTopics bool) []Concept {
	return o.BuildWithRoadmap(hasKnownTopics, MaxConcepts, nil)
}

// BuildWithRoadmap normalizes concepts with an explicit concept limit and optional 1-based roadmap phase titles.
func (o *MapOutput) BuildWithRoadmap(hasKnownTopics bool, maxConcepts int, phaseTitles []string) []Concept {
	if maxConcepts <= 0 {
		maxConcepts = MaxConcepts
	}
	n := min(len(o.Concepts), maxConcepts)
	index := make(map[string]int, n)
	for i := 0; i < n; i++ {
		k := normKey(o.Concepts[i].Key)
		if _, dup := index[k]; k != "" && !dup {
			index[k] = i
		}
	}
	out := make([]Concept, n)
	for i := 0; i < n; i++ {
		c := o.Concepts[i]
		isCore := true
		if c.IsCore != nil {
			isCore = *c.IsCore
		}
		est := 60
		if c.EstMinutes != nil && *c.EstMinutes > 0 {
			est = min(max(*c.EstMinutes, 10), 600)
		}
		var phaseIdx int
		var phaseTitle string
		if len(phaseTitles) > 0 && c.PhaseIndex != nil && *c.PhaseIndex >= 1 && *c.PhaseIndex <= len(phaseTitles) {
			phaseIdx = *c.PhaseIndex
			phaseTitle = phaseTitles[phaseIdx-1]
		}
		out[i] = Concept{
			Title:      clip(oneLine(c.Title), maxTitleRunes),
			Summary:    clip(strings.TrimSpace(c.Summary), maxTextRunes),
			PhaseIndex: phaseIdx,
			PhaseTitle: phaseTitle,
			EstMinutes: est,
			IsCore:     isCore,
		}
		if hasKnownTopics && c.Analogy != nil {
			out[i].Analogy = cleanAnalogy(*c.Analogy)
		}
	}
	// Edges concept -> prerequisite, added one at a time; reaches() refuses a back edge.
	edges := make([][]int, n)
	for i := 0; i < n; i++ {
		for _, k := range o.Concepts[i].Prerequisites {
			p, ok := index[normKey(k)]
			if !ok || p == i || contains(edges[i], p) || reaches(edges, p, i) {
				continue
			}
			edges[i] = append(edges[i], p)
		}
	}
	for i := range out {
		out[i].Prereqs = edges[i]
	}
	return out
}

// reaches reports whether `to` can be reached from `from` by following prerequisite edges.
func reaches(edges [][]int, from, to int) bool {
	seen := make([]bool, len(edges))
	stack := []int{from}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if x == to {
			return true
		}
		if seen[x] {
			continue
		}
		seen[x] = true
		stack = append(stack, edges[x]...)
	}
	return false
}

func contains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func normKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func cleanAnalogy(s string) string {
	s = strings.TrimSpace(s)
	switch strings.ToLower(strings.Trim(s, ".-–— ")) {
	case "", "null", "none", "n/a", "na", "nil", "ندارد", "هیچ":
		return ""
	}
	return clip(s, maxTextRunes)
}

// ---------------------------------------------------------------- questions

// QuestionsOutput is what the model returns for the questions.
type QuestionsOutput struct {
	Questions []struct {
		Concept      string   `json:"concept"`
		Kind         string   `json:"kind"`
		Prompt       string   `json:"prompt"`
		Options      []string `json:"options"`
		CorrectIndex *int     `json:"correct_index"`
		Rubric       *string  `json:"rubric"`
	} `json:"questions"`
}

// Question is a validated question for concept Concept (0-based index into the map).
type Question struct {
	Concept      int
	Kind         string
	Prompt       string
	Options      []string // empty for short_text
	CorrectIndex int      // -1 for short_text
	Rubric       string
}

// RatedConcept is a concept as the question stage sees it.
type RatedConcept struct {
	Title, Summary, Rating string
	IsCore                 bool
}

// AllNone reports whether the learner rated every concept "none".
func AllNone(cs []RatedConcept) bool {
	for _, c := range cs {
		if c.Rating != RatingNone {
			return false
		}
	}
	return len(cs) > 0
}

var giveaway = regexp.MustCompile(`(?i)(all|none|both) of the above|all (the )?(answers|options|choices) (are|above)|همه\x{200c}?ی? (موارد|گزینه)|هیچ[\x{200c} ]?کدام از (موارد|گزینه)|هر دو (گزینه|مورد)`)

// CheckQuestions validates the structure the model must get right; the caller shuffles and
// clamps afterwards with Build.
func CheckQuestions(o *QuestionsOutput, cs []RatedConcept) error {
	if len(o.Questions) == 0 {
		return fmt.Errorf("return at least %d questions", MinQuestions)
	}
	for i, q := range o.Questions {
		n := i + 1
		if idx, ok := ParseKey(q.Concept); !ok || idx >= len(cs) {
			return fmt.Errorf("question %d: concept %q is not one of the given concept keys", n, q.Concept)
		}
		if strings.TrimSpace(q.Prompt) == "" {
			return fmt.Errorf("question %d: empty prompt", n)
		}
		switch q.Kind {
		case KindSingleChoice:
			opts := cleanOptions(q.Options)
			if len(opts) < MinOptions || len(opts) > MaxOptions {
				return fmt.Errorf("question %d: a single_choice question needs %d-%d non-empty options, got %d", n, MinOptions, MaxOptions, len(opts))
			}
			if len(opts) != len(q.Options) {
				return fmt.Errorf("question %d: options must not be empty strings", n)
			}
			if q.CorrectIndex == nil || *q.CorrectIndex < 0 || *q.CorrectIndex >= len(opts) {
				return fmt.Errorf("question %d: correct_index must be between 0 and %d", n, len(opts)-1)
			}
			for _, a := range opts {
				if giveaway.MatchString(a) {
					return fmt.Errorf("question %d: options must not be \"all/none/both of the above\" style choices", n)
				}
			}
			if hasDuplicate(opts) {
				return fmt.Errorf("question %d: options must be distinct", n)
			}
		case KindShortText:
			if q.Rubric == nil || strings.TrimSpace(*q.Rubric) == "" {
				return fmt.Errorf("question %d: a short_text question needs a rubric", n)
			}
		default:
			return fmt.Errorf("question %d: kind must be single_choice or short_text", n)
		}
	}
	return nil
}

// Build normalises a checked output: questions for concepts rated "none" are dropped
// (unless every concept is "none"), the count is clamped to MaxQuestions (MaxAllNone when
// everything is "none"), and single-choice options are shuffled with rng so the right answer
// is not biased towards the first positions. It fails when fewer than MinQuestions remain.
func (o *QuestionsOutput) Build(cs []RatedConcept, rng *rand.Rand) ([]Question, error) {
	allNone := AllNone(cs)
	limit := MaxQuestions
	if allNone {
		limit = MaxAllNone
	}
	var out []Question
	for _, q := range o.Questions {
		idx, _ := ParseKey(q.Concept)
		if !allNone && cs[idx].Rating == RatingNone {
			continue
		}
		if len(out) == limit {
			break
		}
		nq := Question{Concept: idx, Kind: q.Kind, Prompt: clip(strings.TrimSpace(q.Prompt), maxPromptLen), CorrectIndex: -1}
		if q.Kind == KindSingleChoice {
			nq.Options = cleanOptions(q.Options)
			nq.CorrectIndex = *q.CorrectIndex
			correct := nq.Options[nq.CorrectIndex]
			rng.Shuffle(len(nq.Options), func(i, j int) { nq.Options[i], nq.Options[j] = nq.Options[j], nq.Options[i] })
			for i, a := range nq.Options {
				if a == correct {
					nq.CorrectIndex = i
				}
			}
		}
		if q.Rubric != nil {
			nq.Rubric = clip(strings.TrimSpace(*q.Rubric), maxPromptLen)
		}
		out = append(out, nq)
	}
	if len(out) < MinQuestions {
		return nil, fmt.Errorf("return at least %d questions about the concepts the learner claims to know", MinQuestions)
	}
	return out, nil
}

func cleanOptions(in []string) []string {
	out := make([]string, 0, len(in))
	for _, o := range in {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, clip(o, 500))
		}
	}
	return out
}

func hasDuplicate(s []string) bool {
	seen := make(map[string]bool, len(s))
	for _, v := range s {
		k := strings.ToLower(v)
		if seen[k] {
			return true
		}
		seen[k] = true
	}
	return false
}

// ---------------------------------------------------------------- grading

// Answer is a learner's answer as stored (and as the API receives it).
type Answer struct {
	ChoiceIndex *int    `json:"choiceIndex"`
	Text        *string `json:"text"`
	DontKnow    bool    `json:"dontKnow"`
	Skipped     bool    `json:"skipped,omitempty"`
	Confidence  string  `json:"confidence,omitempty"`
}

// GradeOutput is what the model returns for grading.
type GradeOutput struct {
	Questions []struct {
		N        int     `json:"n"`
		Score    float64 `json:"score"`
		Feedback string  `json:"feedback"`
	} `json:"questions"`
	Concepts []struct {
		Key     string `json:"key"`
		Mastery string `json:"mastery"`
		Note    string `json:"note"`
	} `json:"concepts"`
	Result struct {
		Level        string   `json:"level"`
		Summary      string   `json:"summary"`
		Strengths    []string `json:"strengths"`
		Gaps         []string `json:"gaps"`
		StartConcept string   `json:"start_concept"`
	} `json:"result"`
}

// GradedQuestion is a question as the grading stage knows it.
type GradedQuestion struct {
	Concept      int
	Kind         string
	OptionCount  int  // single_choice option count (default 4)
	CorrectIndex int  // single_choice
	ChoiceIndex  *int // the learner's choice
	DontKnow     bool
	Skipped      bool
	Confidence   string  // "", "sure", "unsure", "guess"
	Score        float64 // server score of single_choice questions
}

// ServerScore grades a single_choice answer deterministically: 1 for the right choice, else 0.
func ServerScore(correct int, choice *int, dontKnow bool) float64 {
	if dontKnow || choice == nil || *choice != correct {
		return 0
	}
	return 1
}

// CheckGrade validates the grading answer against the questions and concepts.
func CheckGrade(o *GradeOutput, qs []GradedQuestion, nConcepts int) error {
	seen := make(map[int]bool, len(qs))
	for _, q := range o.Questions {
		if q.N < 1 || q.N > len(qs) {
			return fmt.Errorf("questions: n=%d is not a question number (1-%d)", q.N, len(qs))
		}
		if seen[q.N] {
			return fmt.Errorf("questions: n=%d appears twice", q.N)
		}
		seen[q.N] = true
		if strings.TrimSpace(q.Feedback) == "" {
			return fmt.Errorf("questions: n=%d has no feedback", q.N)
		}
	}
	for n := 1; n <= len(qs); n++ {
		if !seen[n] {
			return fmt.Errorf("questions: question %d is missing — give feedback for every question", n)
		}
	}
	for _, c := range o.Concepts {
		if idx, ok := ParseKey(c.Key); !ok || idx >= nConcepts {
			return fmt.Errorf("concepts: key %q is not one of the given concept keys", c.Key)
		}
		if !masteries[c.Mastery] {
			return fmt.Errorf("concepts: mastery must be none, weak, partial or solid")
		}
	}
	if !levels[o.Result.Level] {
		return fmt.Errorf("result.level must be beginner, intermediate or advanced")
	}
	if strings.TrimSpace(o.Result.Summary) == "" {
		return fmt.Errorf("result.summary is empty")
	}
	return nil
}

// Grade is the normalised outcome of the grading stage.
type Grade struct {
	Scores     []float64 // per question (same order as the input)
	Feedback   []string
	Mastery    []string  // per concept (deterministically computed)
	Confidence []string  // per concept: low | medium | high
	Posterior  []float64 // per concept: P(knows) in [0, 1]
	Notes      []string
	Level      string
	Summary    string
	Strength   []string
	Gaps       []string
	Start      int // concept index, -1 = none
}

// Build merges the model's rubric scores and Persian prose with deterministic Bayesian mastery,
// confidence, overall level, and starting concept.
func (o *GradeOutput) Build(qs []GradedQuestion, ratings []string) Grade {
	return o.BuildWithPrereqs(qs, ratings, nil, nil)
}

// BuildWithPrereqs runs deterministic Bayesian mastery inference using optional concept prerequisites
// and estimated minutes.
func (o *GradeOutput) BuildWithPrereqs(qs []GradedQuestion, ratings []string, prereqs [][]int, estMinutes []int) Grade {
	g := Grade{
		Scores:     make([]float64, len(qs)),
		Feedback:   make([]string, len(qs)),
		Mastery:    make([]string, len(ratings)),
		Confidence: make([]string, len(ratings)),
		Posterior:  make([]float64, len(ratings)),
		Notes:      make([]string, len(ratings)),
		Summary:    strings.TrimSpace(o.Result.Summary),
		Strength:   cleanList(o.Result.Strengths),
		Gaps:       cleanList(o.Result.Gaps),
		Start:      -1,
	}
	for _, q := range o.Questions {
		i := q.N - 1
		g.Feedback[i] = strings.TrimSpace(q.Feedback)
		if qs[i].Kind == KindShortText && !qs[i].DontKnow && !qs[i].Skipped {
			g.Scores[i] = round2(min(max(q.Score, 0), 1))
		}
	}
	perConcept := make([][]Evidence, len(ratings))
	for i, q := range qs {
		if q.Kind == KindSingleChoice {
			if q.Skipped {
				g.Scores[i] = 0
			} else {
				g.Scores[i] = q.Score
			}
		}
		if q.Concept >= 0 && q.Concept < len(ratings) {
			perConcept[q.Concept] = append(perConcept[q.Concept], Evidence{
				Kind:        q.Kind,
				OptionCount: q.OptionCount,
				Score:       g.Scores[i],
				DontKnow:    q.DontKnow,
				Skipped:     q.Skipped,
				Confidence:  q.Confidence,
			})
		}
	}
	for _, c := range o.Concepts {
		if idx, ok := ParseKey(c.Key); ok && idx < len(ratings) {
			g.Notes[idx] = clip(strings.TrimSpace(c.Note), maxTextRunes)
		}
	}

	results := make([]ConceptMasteryResult, len(ratings))
	for i, rating := range ratings {
		res := ComputeConceptMastery(rating, perConcept[i])
		if i < len(estMinutes) && estMinutes[i] > 0 {
			res.EstMinutes = estMinutes[i]
		}
		results[i] = res
		g.Mastery[i] = res.Mastery
		g.Confidence[i] = res.Confidence
		g.Posterior[i] = res.Score

		if g.Notes[i] == "" {
			switch {
			case len(perConcept[i]) == 0 && rating == RatingNone:
				g.Notes[i] = "این مفهوم را بلد نبودید و از پایه در برنامه قرار می‌گیرد."
			case len(perConcept[i]) == 0 && rating == RatingKnow:
				g.Notes[i] = "بر اساس خودارزیابی شما (بدون سؤال در آزمون)؛ برای اطمینان یک مرور کوتاه در برنامه می‌آید."
			case len(perConcept[i]) == 0:
				g.Notes[i] = "سؤالی از این مفهوم پرسیده نشد و بر اساس خودارزیابی در برنامه لحاظ می‌شود."
			}
		} else if res.ClampedFromSolid {
			g.Notes[i] = clip(g.Notes[i]+" (شواهد کافی برای رد کردن کامل وجود نداشت؛ مرور کوتاه در برنامه می‌ماند.)", maxTextRunes)
		}
	}
	g.Level = ComputeOverallLevel(results)
	g.Start = PickStartConcept(results, prereqs)
	return g
}

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" && len(out) < maxListItems {
			out = append(out, clip(s, 300))
		}
	}
	return out
}

func round2(f float64) float64 { return float64(int(f*100+0.5)) / 100 }

// ---------------------------------------------------------------- text helpers

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// clip cuts s to at most n runes.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:n]))
}

// hasPersian reports whether s contains a letter of the Arabic script block Persian uses.
func hasPersian(s string) bool {
	for _, r := range s {
		if r >= 0x0600 && r <= 0x06FF {
			return true
		}
	}
	return false
}
