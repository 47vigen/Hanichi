package textnorm

import (
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"كتابخواني": "کتابخوانی",
		"می‌خوام":   "میخوام",
		"سلامَ":     "سلام",
		"ســلام":    "سلام",
		"React ۱۲٣": "react 123",
		"مدرسة":     "مدرسه",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGoalAndURLWords(t *testing.T) {
	if got := Goal("https://www.react.dev/learn"); got != "react dev learn" {
		t.Errorf("Goal url = %q", got)
	}
	if got := Goal("  می‌خوام   React رو یاد بگیرم! "); got != "میخوام react رو یاد بگیرم" {
		t.Errorf("Goal text = %q", got)
	}
	if got := URLWords("https://tanstack.com/query/latest"); !slices.Equal(got, []string{"tanstack", "query"}) {
		t.Errorf("URLWords = %v", got)
	}
	if URLWords("React") != nil {
		t.Error("plain text is not a URL")
	}
}
