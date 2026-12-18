package planning

import (
	"testing"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/roadmap"
)

func sampleSixPhaseRoadmap() *roadmap.ParsedRoadmap {
	p := roadmap.Parse(`این مسیر آموزشی در ۶ فاز طراحی شده (معمولاً ۸ تا ۱۲ هفته با روزی ۱ تا ۲ ساعت مطالعه)
### فاز ۱: API (هفته ۱ و ۲)
* مفاهیم کلیدی:
  * DNS و CDN
  * REST و GraphQL
  * Idempotency
### فاز ۲: دیتابیس (هفته ۳ و ۴)
* مفاهیم کلیدی:
  * SQL vs NoSQL
  * Indexing
  * Transactions
### فاز ۳: کشینگ (هفته ۵ و ۶)
* مفاهیم کلیدی:
  * Redis
  * Queues
### فاز ۴: امنیت (هفته ۷ و ۸)
* مفاهیم کلیدی:
  * JWT و OAuth2
  * OWASP
### فاز ۵: معماری (هفته ۹ و ۱۰)
* مفاهیم کلیدی:
  * Modular Monolith
  * Resilience
### فاز ۶: استقرار (هفته ۱۱ و ۱۲)
* مفاهیم کلیدی:
  * Docker
  * CI/CD
  * Observability
`)
	return &p
}

func TestEstimateFeasibilityStatuses(t *testing.T) {
	today := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	rm := sampleSixPhaseRoadmap()

	t.Run("open ended", func(t *testing.T) {
		f := EstimateFeasibility(FeasibilityInput{
			Today: today, DailyMinutes: 90, StudyDaysPerWeek: 5, Roadmap: rm,
		})
		if f.Status != FeasibilityOpenEnded || !f.RoadmapDetected || f.RoadmapPhasesCount != 6 {
			t.Fatalf("unexpected open-ended feasibility: %+v", f)
		}
		if f.RequiredMinutesMin < 2000 || f.RequiredMinutesMax < 4000 {
			t.Fatalf("expected 40h-120h range, got %d..%d mins", f.RequiredMinutesMin, f.RequiredMinutesMax)
		}
	})

	t.Run("unrealistic tight budget (2w x 30m x 5d)", func(t *testing.T) {
		target := today.AddDate(0, 0, 14)
		f := EstimateFeasibility(FeasibilityInput{
			Today: today, DailyMinutes: 30, StudyDaysPerWeek: 5, TargetDate: &target, Roadmap: rm,
		})
		if f.Status != FeasibilityUnrealistic {
			t.Fatalf("expected unrealistic, got %q (%+v)", f.Status, f)
		}
		if f.SuggestedScopeMode != ScopeCoreFirst {
			t.Errorf("suggestedScopeMode = %q want %q", f.SuggestedScopeMode, ScopeCoreFirst)
		}
		if f.CoveragePercent >= 25 {
			t.Errorf("expected low coveragePercent, got %d", f.CoveragePercent)
		}
		if f.RecommendedTargetDate == nil || !f.RecommendedTargetDate.After(target) {
			t.Errorf("expected later recommended target date, got %v", f.RecommendedTargetDate)
		}
	})

	t.Run("realistic 12w x 90m x 5d", func(t *testing.T) {
		target := today.AddDate(0, 0, 84)
		f := EstimateFeasibility(FeasibilityInput{
			Today: today, DailyMinutes: 90, StudyDaysPerWeek: 5, TargetDate: &target, Roadmap: rm,
		})
		if f.Status != FeasibilityRealistic && f.Status != FeasibilityComfortable {
			t.Fatalf("expected realistic or comfortable, got %q (%+v)", f.Status, f)
		}
	})

	t.Run("solid high-confidence concepts discount effort", func(t *testing.T) {
		full := EstimateFeasibility(FeasibilityInput{
			Today: today, DailyMinutes: 60, StudyDaysPerWeek: 5, Roadmap: rm,
			Concepts: []Concept{
				{Key: "c1", EstMinutes: 120, Mastery: "none", MasteryConfidence: "high"},
				{Key: "c2", EstMinutes: 120, Mastery: "none", MasteryConfidence: "high"},
				{Key: "c3", EstMinutes: 120, Mastery: "none", MasteryConfidence: "high"},
			},
		})
		partial := EstimateFeasibility(FeasibilityInput{
			Today: today, DailyMinutes: 60, StudyDaysPerWeek: 5, Roadmap: rm,
			Concepts: []Concept{
				{Key: "c1", EstMinutes: 120, Mastery: "solid", MasteryConfidence: "high"},
				{Key: "c2", EstMinutes: 120, Mastery: "solid", MasteryConfidence: "high"},
				{Key: "c3", EstMinutes: 120, Mastery: "none", MasteryConfidence: "high"},
			},
		})
		if partial.RequiredMinutesMax >= full.RequiredMinutesMax {
			t.Fatalf("expected solid concepts to discount required minutes: partial=%d full=%d", partial.RequiredMinutesMax, full.RequiredMinutesMax)
		}
		if partial.SolidConceptsCount != 2 {
			t.Errorf("solidConceptsCount = %d want 2", partial.SolidConceptsCount)
		}
	})
}

func TestBuildBatches(t *testing.T) {
	rm := sampleSixPhaseRoadmap()
	single := BuildBatches(30, rm.Phases)
	if len(single) != 1 || len(single[0].PhaseIndices) != 6 {
		t.Fatalf("expected 1 batch for 30 steps, got %+v", single)
	}
	multi := BuildBatches(72, rm.Phases)
	if len(multi) < 2 || len(multi) > MaxPlanBatches {
		t.Fatalf("expected 2..4 batches for 72 steps, got %d: %+v", len(multi), multi)
	}
	seen := map[int]bool{}
	totalSteps := 0
	for _, b := range multi {
		totalSteps += b.TargetSteps
		for _, idx := range b.PhaseIndices {
			if seen[idx] {
				t.Fatalf("duplicate phase index %d across batches", idx)
			}
			seen[idx] = true
		}
	}
	if len(seen) != 6 {
		t.Fatalf("expected all 6 phases covered across batches, got %v", seen)
	}
	if totalSteps < 70 || totalSteps > MaxSteps {
		t.Fatalf("unexpected total target steps %d", totalSteps)
	}
}
