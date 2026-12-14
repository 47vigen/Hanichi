package projects

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDeriveTitle(t *testing.T) {
	long := "می‌خوام TanStack Query را از صفر تا صد یاد بگیرم و بعد روی یک پروژه‌ی واقعی با React و TypeScript پیاده‌اش کنم"
	tests := []struct{ in, want string }{
		{"انگلیسی", "انگلیسی"},
		{"  می‌خوام   TanStack Query یاد بگیرم  ", "می‌خوام TanStack Query یاد بگیرم"},
		{"https://tanstack.com/query/latest", "tanstack.com/query"},
		{"https://www.Example.com/", "example.com"},
		{"http://example.com/docs/a/b?x=1#h", "example.com/docs"},
		{"https://example.com/a b", "https://example.com/a b"}, // not a single URL
		{"learn https://example.com", "learn https://example.com"},
	}
	for _, tt := range tests {
		if got := DeriveTitle(tt.in); got != tt.want {
			t.Errorf("DeriveTitle(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
	got := DeriveTitle(long)
	if n := utf8.RuneCountInString(got); n > 61 || !strings.HasSuffix(got, "…") {
		t.Errorf("long goal: %q (%d runes)", got, n)
	}
	if strings.Contains(strings.TrimSuffix(got, "…"), "  ") || strings.HasSuffix(strings.TrimSuffix(got, "…"), " ") {
		t.Errorf("cut should be at a word boundary without trailing space: %q", got)
	}
	// No spaces at all: hard cut.
	if got := DeriveTitle(strings.Repeat("a", 100)); utf8.RuneCountInString(got) != 61 {
		t.Errorf("hard cut = %q", got)
	}
}

func TestGoalURL(t *testing.T) {
	for in, ok := range map[string]bool{
		"https://tanstack.com/query/latest": true, " http://a.b/c ": true,
		"tanstack.com": false, "ftp://a.b": false, "https://a.b/c d": false, "": false, "javascript:alert(1)": false,
	} {
		if _, got := GoalURL(in); got != ok {
			t.Errorf("GoalURL(%q) = %v, want %v", in, got, ok)
		}
	}
}

func TestSourceTitles(t *testing.T) {
	u, _ := url.Parse("https://www.Example.com/docs/intro/?q=1")
	if got := URLSourceTitle(u); got != "example.com/docs/intro" {
		t.Errorf("URLSourceTitle = %q", got)
	}
	if got := TextSourceTitle("\n\n  ## درباره‌ی کتاب  \nمتن دوم"); got != "درباره‌ی کتاب" {
		t.Errorf("TextSourceTitle = %q", got)
	}
	if got := TextSourceTitle(" \n "); got != "متن چسبانده‌شده" {
		t.Errorf("empty text title = %q", got)
	}
	if got := utf8.RuneCountInString(TextSourceTitle(strings.Repeat("ب", 500))); got != 80 {
		t.Errorf("long first line = %d runes", got)
	}
	for in, want := range map[string]string{
		"My Book.PDF": "My Book", "C:\\docs\\کتاب من.pdf": "کتاب من", "../../etc/x.pdf": "x", ".pdf": "PDF", "": "PDF", "notes": "notes",
	} {
		if got := PDFSourceTitle(in); got != want {
			t.Errorf("PDFSourceTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsPDFUpload(t *testing.T) {
	const id = "0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11"
	tests := []struct {
		method, path string
		want         bool
	}{
		{http.MethodPost, "/api/projects/" + id + "/sources/pdf", true},
		{http.MethodPost, "/api/projects/" + id + "/sources/pdf/", true},
		{http.MethodGet, "/api/projects/" + id + "/sources/pdf", false},
		{http.MethodPost, "/api/projects/" + id + "/sources", false},
		{http.MethodPost, "/api/projects/" + id + "/sources/pdf/extra", false},
		{http.MethodPost, "/api/projects//sources/pdf", false},
		{http.MethodPost, "/api/projects/a/b/sources/pdf", false},
		{http.MethodPost, "/api/other/" + id + "/sources/pdf", false},
		{http.MethodPost, "/api/projects/" + id + "/sources/" + id + "/retry", false},
	}
	for _, tt := range tests {
		r, _ := http.NewRequest(tt.method, "http://x"+tt.path, nil)
		if got := IsPDFUpload(r); got != tt.want {
			t.Errorf("%s %s = %v, want %v", tt.method, tt.path, got, tt.want)
		}
	}
}
