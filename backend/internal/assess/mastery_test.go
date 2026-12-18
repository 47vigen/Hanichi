package assess

import "testing"

func TestComputeConceptMasteryAntiGuessAndStability(t *testing.T) {
	tests := []struct {
		name           string
		rating         string
		ev             []Evidence
		wantMastery    string
		wantConfidence string
		wantNotSolid   bool
	}{
		{
			name:   "lucky single MCQ on some (sure) cannot reach solid",
			rating: RatingSome,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfSure},
			},
			wantMastery:    "partial",
			wantConfidence: MasteryConfMedium,
			wantNotSolid:   true,
		},
		{
			name:   "lucky single MCQ on some (guess) stays weak/low",
			rating: RatingSome,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfGuess},
			},
			wantMastery:    "partial", // p ≈ 0.42..0.46 -> check not solid!
			wantConfidence: MasteryConfLow,
			wantNotSolid:   true,
		},
		{
			name:   "lucky single MCQ on know (sure) clamped to partial",
			rating: RatingKnow,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfSure},
			},
			wantMastery:    "partial",
			wantConfidence: MasteryConfMedium,
			wantNotSolid:   true,
		},
		{
			name:   "two guessed MCQs on know cannot reach solid",
			rating: RatingKnow,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfGuess},
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfGuess},
			},
			wantMastery:    "partial",
			wantConfidence: MasteryConfLow,
			wantNotSolid:   true,
		},
		{
			name:   "verified know with MCQ + short_text reaches solid/high",
			rating: RatingKnow,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfSure},
				{Kind: KindShortText, Score: 0.9, Confidence: AnswerConfSure},
			},
			wantMastery:    "solid",
			wantConfidence: MasteryConfHigh,
		},
		{
			name:   "know with 1 right MCQ and 1 wrong short_text stays partial",
			rating: RatingKnow,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 1, Confidence: AnswerConfSure},
				{Kind: KindShortText, Score: 0.2, Confidence: AnswerConfSure},
			},
			wantMastery:    "partial",
			wantConfidence: MasteryConfHigh,
			wantNotSolid:   true,
		},
		{
			name:   "single careless slip on know floors at weak, never none",
			rating: RatingKnow,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Score: 0, Confidence: AnswerConfSure},
			},
			wantMastery:    "weak",
			wantConfidence: MasteryConfMedium,
		},
		{
			name:   "skipped question is completely neutral",
			rating: RatingKnow,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, Skipped: true},
			},
			wantMastery:    "partial",
			wantConfidence: MasteryConfLow,
		},
		{
			name:   "explicit dontKnow drops some to none",
			rating: RatingSome,
			ev: []Evidence{
				{Kind: KindSingleChoice, OptionCount: 4, DontKnow: true},
			},
			wantMastery:    "none",
			wantConfidence: MasteryConfMedium,
		},
		{
			name:           "untested know caps at partial/low",
			rating:         RatingKnow,
			ev:             nil,
			wantMastery:    "partial",
			wantConfidence: MasteryConfLow,
		},
		{
			name:           "untested none stays none/high",
			rating:         RatingNone,
			ev:             nil,
			wantMastery:    "none",
			wantConfidence: MasteryConfHigh,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeConceptMastery(tc.rating, tc.ev)
			if tc.wantNotSolid && got.Mastery == "solid" {
				t.Fatalf("expected NOT solid, got solid (p=%v, nEff=%v)", got.Score, got.EffectiveN)
			}
			// For the guess-on-some case, accept weak or partial as long as confidence is low and never solid.
			if tc.name == "lucky single MCQ on some (guess) stays weak/low" {
				if got.Mastery != "weak" && got.Mastery != "partial" {
					t.Fatalf("mastery=%q want weak or partial (p=%v)", got.Mastery, got.Score)
				}
			} else if got.Mastery != tc.wantMastery {
				t.Errorf("mastery = %q, want %q (p=%v, nEff=%v)", got.Mastery, tc.wantMastery, got.Score, got.EffectiveN)
			}
			if got.Confidence != tc.wantConfidence {
				t.Errorf("confidence = %q, want %q (nEff=%v)", got.Confidence, tc.wantConfidence, got.EffectiveN)
			}
		})
	}
}

func TestAllocateQuestionsPriorityAndCap(t *testing.T) {
	cs := []RatedConcept{
		{Title: "C1", Rating: RatingNone, IsCore: true},
		{Title: "C2", Rating: RatingSome, IsCore: true},
		{Title: "C3", Rating: RatingKnow, IsCore: true},
		{Title: "C4", Rating: RatingKnow, IsCore: true},
		{Title: "C5", Rating: RatingSome, IsCore: false},
	}
	prereqs := [][]int{nil, {0}, {0}, {2}, {3}}
	slots := AllocateQuestions(cs, prereqs, 16)
	if len(slots) != 6 {
		t.Fatalf("expected 6 slots (2+2 for know, 1+1 for some), got %d: %+v", len(slots), slots)
	}
	for _, s := range slots {
		if s.ConceptIndex == 0 {
			t.Fatalf("must never allocate a question for a 'none' concept")
		}
	}
	// Verify cap is enforced.
	capped := AllocateQuestions(cs, prereqs, 3)
	if len(capped) != 3 {
		t.Fatalf("expected 3 capped slots, got %d", len(capped))
	}
}
