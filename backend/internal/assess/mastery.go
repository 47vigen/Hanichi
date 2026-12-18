package assess

import (
	"math"
	"sort"
)

// Answer confidence levels submitted by the learner.
const (
	AnswerConfSure   = "sure"
	AnswerConfUnsure = "unsure"
	AnswerConfGuess  = "guess"

	MasteryConfLow    = "low"
	MasteryConfMedium = "medium"
	MasteryConfHigh   = "high"

	MasterySourceSystem = "system"
	MasterySourceUser   = "user"
)

// ValidAnswerConfidence reports whether c is empty (omitted/default) or one of the valid values.
func ValidAnswerConfidence(c string) bool {
	switch c {
	case "", AnswerConfSure, AnswerConfUnsure, AnswerConfGuess:
		return true
	}
	return false
}

// Evidence is one answered (or skipped) question contributing to a concept's mastery estimate.
type Evidence struct {
	Kind        string  // KindSingleChoice or KindShortText
	OptionCount int     // single_choice only; defaults to 4 when < 2
	Score       float64 // [0, 1]
	DontKnow    bool
	Skipped     bool
	Confidence  string // "", "sure", "unsure", "guess"
}

// ConceptMasteryResult is the deterministic posterior mastery assessment of one concept.
type ConceptMasteryResult struct {
	Mastery          string  // none | weak | partial | solid
	Confidence       string  // low | medium | high
	Score            float64 // posterior P(knows) in [0, 1]
	EffectiveN       float64
	HasHighConfWrong bool
	ClampedFromSolid bool
	MasterySource    string // "system" or "user"
	EstMinutes       int    // optional weight for overall level calculation
}

// ComputeConceptMastery runs deterministic Bayesian inference with a conservative two-gate
// `solid` rule so a single lucky guess can never skip a topic, and a single careless slip on a
// `know` concept does not drop straight to `none`.
func ComputeConceptMastery(selfRating string, qs []Evidence) ConceptMasteryResult {
	p := priorForRating(selfRating)
	const slip = 0.15

	var (
		nEff              float64
		answeredCount     int
		anyDontKnow       bool
		hasHighConfWrong  bool
		nonGuessPositive  int
		nonGuessShortText int
		maxShortTextScore float64
	)

	for _, ev := range qs {
		if ev.Skipped {
			continue
		}
		answeredCount++

		if ev.DontKnow {
			anyDontKnow = true
			p = bayesUpdate(p, 0.05, 0.95, 1.0)
			nEff += 1.0
			continue
		}

		w := confidenceWeight(ev.Confidence)
		isGuess := ev.Confidence == AnswerConfGuess
		score := min(max(ev.Score, 0), 1)

		var l1, l0, info float64
		if ev.Kind == KindShortText {
			const g = 0.05
			l1 = (1-slip)*score + slip*(1-score)
			l0 = g*score + (1-g)*(1-score)
			info = 1.25
			if !isGuess {
				if score >= 0.70 {
					nonGuessPositive++
				}
				nonGuessShortText++
				if score > maxShortTextScore {
					maxShortTextScore = score
				}
			}
		} else {
			k := ev.OptionCount
			if k < 2 {
				k = 4
			}
			g := 1.0 / float64(k)
			if score >= 0.5 {
				l1 = 1 - slip
				l0 = g
				if !isGuess {
					nonGuessPositive++
				}
			} else {
				l1 = slip
				l0 = 1 - g
			}
			info = (1 - g) / 0.75
		}

		if (ev.Confidence == "" || ev.Confidence == AnswerConfSure) && score < 0.35 {
			hasHighConfWrong = true
		}

		p = bayesUpdate(p, l1, l0, w)
		nEff += w * info
	}

	conf := MasteryConfLow
	switch {
	case (selfRating == RatingNone && nEff == 0) || nEff >= 1.75:
		conf = MasteryConfHigh
	case nEff >= 0.75:
		conf = MasteryConfMedium
	}

	strongShortTextPass := nonGuessShortText >= 1 && maxShortTextScore >= 0.85 && p >= 0.88 && selfRating == RatingKnow
	solidEligible := p >= 0.82 && !hasHighConfWrong && ((nEff >= 1.75 && nonGuessPositive >= 2) || strongShortTextPass)

	mastery := "none"
	clamped := false
	switch {
	case solidEligible:
		mastery = "solid"
	case p >= 0.45:
		mastery = "partial"
		if p >= 0.82 {
			clamped = true
		}
	case p >= 0.15:
		mastery = "weak"
	case selfRating == RatingKnow && answeredCount == 1 && !anyDontKnow:
		// Single careless slip on a claimed `know` concept floors at `weak`, not `none`.
		mastery = "weak"
	default:
		mastery = "none"
	}

	return ConceptMasteryResult{
		Mastery:          mastery,
		Confidence:       conf,
		Score:            round3(p),
		EffectiveN:       round3(nEff),
		HasHighConfWrong: hasHighConfWrong,
		ClampedFromSolid: clamped,
		MasterySource:    MasterySourceSystem,
	}
}

func priorForRating(rating string) float64 {
	switch rating {
	case RatingKnow:
		return 0.65
	case RatingSome:
		return 0.35
	case RatingNone:
		return 0.08
	default:
		return 0.05
	}
}

func confidenceWeight(conf string) float64 {
	switch conf {
	case AnswerConfGuess:
		return 0.25
	case AnswerConfUnsure:
		return 0.50
	default:
		return 1.0
	}
}

func bayesUpdate(p, l1, l0, w float64) float64 {
	num := p * math.Pow(l1, w)
	den := num + (1-p)*math.Pow(l0, w)
	if den == 0 {
		return p
	}
	return num / den
}

func round3(f float64) float64 { return math.Round(f*1000) / 1000 }

// IsMasteredForSkip reports whether a concept is solid enough for the planner to skip or condense.
func IsMasteredForSkip(mastery, confidence, source string) bool {
	if mastery != "solid" {
		return false
	}
	return confidence == MasteryConfHigh || source == MasterySourceUser
}

// ComputeOverallLevel deterministically computes beginner / intermediate / advanced from concept masteries.
func ComputeOverallLevel(ms []ConceptMasteryResult) string {
	if len(ms) == 0 {
		return "beginner"
	}
	var weightedSum, totalWeight float64
	for _, m := range ms {
		w := float64(m.EstMinutes)
		if w <= 0 {
			w = 60
		}
		var v float64
		switch m.Mastery {
		case "solid":
			v = 1.0
		case "partial":
			v = 0.6
		case "weak":
			v = 0.25
		default:
			v = 0.0
		}
		weightedSum += w * v
		totalWeight += w
	}
	ratio := weightedSum / totalWeight
	switch {
	case ratio >= 0.70:
		return "advanced"
	case ratio >= 0.35:
		return "intermediate"
	default:
		return "beginner"
	}
}

// PickStartConcept picks the first concept (in learning order) that is not verified solid,
// respecting prerequisites so a dependent never starts before an unmastered prerequisite.
func PickStartConcept(ms []ConceptMasteryResult, prereqs [][]int) int {
	if len(ms) == 0 {
		return -1
	}
	for i, m := range ms {
		if !IsMasteredForSkip(m.Mastery, m.Confidence, m.MasterySource) {
			return i
		}
		// If any prerequisite is unmastered, start there instead.
		if i < len(prereqs) {
			for _, p := range prereqs[i] {
				if p >= 0 && p < len(ms) && !IsMasteredForSkip(ms[p].Mastery, ms[p].Confidence, ms[p].MasterySource) {
					return p
				}
			}
		}
	}
	return 0
}

// QuestionSlot specifies one diagnostic question to be authored by the LLM.
type QuestionSlot struct {
	ConceptIndex int
	ConceptKey   string
	Kind         string // KindSingleChoice or KindShortText
	Difficulty   string // "standard" or "probing"
}

// AllocateQuestions deterministically assigns diagnostic question slots up to maxTotal:
// - Never tests `none` concepts.
// - Prioritizes `know` concepts (2 slots: 1 single_choice + 1 short_text, foundational prereqs first)
//   so claimed mastery can actually reach `solid` (requires >= 2 pieces of evidence).
// - Then assigns 1 slot to `some` concepts (preferring short_text for core/foundational concepts).
func AllocateQuestions(cs []RatedConcept, prereqs [][]int, maxTotal int) []QuestionSlot {
	if maxTotal <= 0 || len(cs) == 0 {
		return nil
	}
	// Count how many downstream concepts depend on each concept.
	dependents := make([]int, len(cs))
	for _, ps := range prereqs {
		for _, p := range ps {
			if p >= 0 && p < len(cs) {
				dependents[p]++
			}
		}
	}

	var knowIdxs, someIdxs []int
	for i, c := range cs {
		switch c.Rating {
		case RatingKnow:
			knowIdxs = append(knowIdxs, i)
		case RatingSome:
			someIdxs = append(someIdxs, i)
		}
	}
	sortByImportance := func(idxs []int) {
		sort.SliceStable(idxs, func(i, j int) bool {
			a, b := idxs[i], idxs[j]
			if cs[a].IsCore != cs[b].IsCore {
				return cs[a].IsCore
			}
			if dependents[a] != dependents[b] {
				return dependents[a] > dependents[b]
			}
			return a < b
		})
	}
	sortByImportance(knowIdxs)
	sortByImportance(someIdxs)

	var slots []QuestionSlot
	add := func(idx int, kind, diff string) bool {
		if len(slots) >= maxTotal {
			return false
		}
		slots = append(slots, QuestionSlot{
			ConceptIndex: idx,
			ConceptKey:   Key(idx),
			Kind:         kind,
			Difficulty:   diff,
		})
		return true
	}

	// Pass 1: give every `know` concept 2 slots (single_choice + short_text) while room allows;
	// if only 1 slot remains for a `know` concept, prefer short_text (higher diagnostic value).
	for _, idx := range knowIdxs {
		rem := maxTotal - len(slots)
		if rem >= 2 {
			add(idx, KindSingleChoice, "probing")
			add(idx, KindShortText, "probing")
		} else if rem == 1 {
			add(idx, KindShortText, "probing")
		}
	}

	// Pass 2: give `some` concepts 1 slot each (alternating single_choice and short_text,
	// favoring short_text on core concepts).
	for i, idx := range someIdxs {
		if len(slots) >= maxTotal {
			break
		}
		kind := KindSingleChoice
		if cs[idx].IsCore && i%2 == 1 {
			kind = KindShortText
		}
		add(idx, kind, "standard")
	}

	// Pass 3: if only 1 slot exists (e.g. a single `some` concept), add a second slot so the test
	// satisfies MinQuestions (=2) with both recall and application evidence.
	if len(slots) == 1 && len(someIdxs) == 1 && maxTotal >= 2 {
		kind := KindShortText
		if slots[0].Kind == KindShortText {
			kind = KindSingleChoice
		}
		add(someIdxs[0], kind, "standard")
	}

	// Sort final slots by concept position (learning order) for a natural test flow.
	sort.SliceStable(slots, func(i, j int) bool {
		if slots[i].ConceptIndex != slots[j].ConceptIndex {
			return slots[i].ConceptIndex < slots[j].ConceptIndex
		}
		// single_choice before short_text within the same concept
		return slots[i].Kind == KindSingleChoice && slots[j].Kind == KindShortText
	})
	return slots
}
