package planning

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNormalize(t *testing.T) {
	c1, doc := uuid.New(), uuid.New()
	position, invalid := 1, 99
	out := Output{
		Overview: " برنامه ",
		Steps: []Step{
			{Title: "empty"},
			{Title: "first", ConceptKeys: []string{"c1", "c1", "unknown"}, Tasks: []Task{
				{Kind: "read", Title: "real doc", Minutes: 100, DocumentPosition: &position},
				{Kind: "read", Title: "missing doc", Minutes: -5, DocumentPosition: &invalid, Focus: "مقدمه"},
				{Kind: "read", Title: "no position", Minutes: 10},
				{Kind: "exercise", Title: "practice", Minutes: 3, DocumentPosition: &position},
				{Kind: "unknown", Title: "bad task"},
				{Kind: "recap", Title: "fifth"},
				{Kind: "recap", Title: "sixth"},
				{Kind: "recap", Title: "seventh"},
			}},
		},
	}
	for range 120 {
		out.Steps = append(out.Steps, Step{Title: "another", Tasks: []Task{{Kind: "recap", Title: "task"}}})
	}
	if err := Normalize(&out, map[string]uuid.UUID{"c1": c1}, map[int]uuid.UUID{position: doc}); err != nil {
		t.Fatal(err)
	}
	step := out.Steps[0]
	if out.Overview != "برنامه" || len(out.Steps) != MaxSteps || len(step.Tasks) != 6 || !reflect.DeepEqual(step.ConceptIDs, []uuid.UUID{c1}) {
		t.Fatalf("overview=%q steps=%d first=%+v", out.Overview, len(out.Steps), step)
	}
	if task := step.Tasks[0]; task.Kind != "read" || task.DocumentID != doc || task.Minutes != 90 {
		t.Errorf("valid read = %+v", task)
	}
	if task := step.Tasks[1]; task.Kind != "lesson" || task.DocumentID != uuid.Nil || task.Minutes != 3 || task.Focus != "مقدمه" {
		t.Errorf("fallback lesson = %+v", task)
	}
	if step.Tasks[2].Kind != "lesson" || step.Tasks[3].DocumentID != uuid.Nil || step.Tasks[5].Title != "sixth" {
		t.Errorf("normalized tasks = %+v", step.Tasks)
	}
}

func TestNormalizeRejectsUnusablePlan(t *testing.T) {
	for _, out := range []Output{{Overview: " \n"}, {Overview: "overview", Steps: []Step{{Title: "empty"}}}} {
		if err := Normalize(&out, nil, nil); err == nil {
			t.Errorf("accepted %+v", out)
		}
	}
}

func TestPlanPromptOutlineBudget(t *testing.T) {
	docs := make([]Document, 300)
	for i := range docs {
		docs[i] = Document{Position: i + 1, Title: strings.Repeat("منبع", 90), URL: strings.Repeat("x", 600)}
	}
	prompt := PlanPrompt("هدف", "2026-12-14", Profile{DailyMinutes: 30}, Assessment{}, nil, docs, PlanPreferences{})
	outline := strings.SplitN(prompt, `"documents":`, 2)[1]
	if n := len([]rune(outline)); n > SourceBudget+1 || !strings.Contains(outline, `"position":1,`) || !strings.Contains(outline, `"position":2,`) {
		t.Fatalf("outline length=%d", n)
	}
}
