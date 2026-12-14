package planning

import "testing"

func TestHumanizeKeys(t *testing.T) {
	out := Output{
		Overview: "## چرا از `c5` شروع می‌کنیم؟ بعد c12 و بعد c99.",
		Steps:    []Step{{Title: "مرور c5", Tasks: []Task{{Title: "t", Focus: "روی `c12` تمرکز کن", Prompt: "abc5 is not a key"}}}},
	}
	HumanizeKeys(&out, map[string]string{"c5": "status و fetchStatus", "c12": "useMutation"})
	if want := "## چرا از «status و fetchStatus» شروع می‌کنیم؟ بعد «useMutation» و بعد c99."; out.Overview != want {
		t.Fatalf("overview = %q", out.Overview)
	}
	if out.Steps[0].Title != "مرور «status و fetchStatus»" || out.Steps[0].Tasks[0].Focus != "روی «useMutation» تمرکز کن" {
		t.Fatalf("step = %+v", out.Steps[0])
	}
	if out.Steps[0].Tasks[0].Prompt != "abc5 is not a key" {
		t.Fatalf("prompt changed: %q", out.Steps[0].Tasks[0].Prompt)
	}
}
