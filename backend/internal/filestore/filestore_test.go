package filestore

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/uuid"
)

func TestSavePDF(t *testing.T) {
	s := Store{Dir: t.TempDir(), MaxBytes: 1000}
	user := uuid.New()
	body := "%PDF-1.4\n" + strings.Repeat("x", 500)

	rel, err := s.SavePDF(user, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rel, user.String()+"/") || !strings.HasSuffix(rel, ".pdf") {
		t.Errorf("rel = %q", rel)
	}
	full, err := s.Path(rel)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(full)
	if err != nil || string(got) != body {
		t.Fatalf("stored file differs: %v", err)
	}
	if st, _ := os.Stat(full); st.Mode().Perm() != 0o600 {
		t.Errorf("file mode = %v", st.Mode().Perm())
	}
	if st, _ := os.Stat(filepath.Dir(full)); st.Mode().Perm() != 0o700 {
		t.Errorf("dir mode = %v", st.Mode().Perm())
	}

	// Two uploads never share a name.
	rel2, _ := s.SavePDF(user, strings.NewReader(body))
	if rel2 == rel {
		t.Error("file names must be random")
	}

	if err := s.Remove(rel, rel2, rel); err != nil {
		t.Errorf("Remove: %v", err)
	}
	if _, err := os.Stat(full); !errors.Is(err, os.ErrNotExist) {
		t.Error("file should be gone")
	}
}

func TestSavePDFRejects(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: dir, MaxBytes: 100}
	user := uuid.New()

	tests := []struct {
		name string
		in   string
		want error
	}{
		{"not a pdf", "<html>hi</html>", ErrNotPDF},
		{"empty", "", ErrNotPDF},
		{"short", "%PDF", ErrNotPDF},
		{"too large", "%PDF-" + strings.Repeat("a", 200), ErrTooLarge},
	}
	for _, tt := range tests {
		if _, err := s.SavePDF(user, strings.NewReader(tt.in)); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
	// Exactly at the limit is fine.
	if _, err := s.SavePDF(user, strings.NewReader("%PDF-"+strings.Repeat("a", 95))); err != nil {
		t.Errorf("at limit: %v", err)
	}

	// A failing reader leaves no partial file.
	r := io.MultiReader(bytes.NewReader([]byte("%PDF-1.4 start")), iotest.ErrReader(errors.New("boom")))
	before := countFiles(t, dir)
	if _, err := s.SavePDF(user, r); err == nil {
		t.Error("expected read error")
	}
	if after := countFiles(t, dir); after != before {
		t.Errorf("leftover files: %d -> %d", before, after)
	}
	// Rejected uploads never create files.
	if _, err := s.SavePDF(user, strings.NewReader("nope")); err == nil {
		t.Fatal("expected error")
	}
	if after := countFiles(t, dir); after != before {
		t.Errorf("leftover files after rejects: %d -> %d", before, after)
	}
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	_ = filepath.Walk(dir, func(_ string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			n++
		}
		return nil
	})
	return n
}

func TestPathRefusesEscapes(t *testing.T) {
	s := Store{Dir: "/data/uploads"}
	for _, bad := range []string{"", "../etc/passwd", "a/../../etc", "/etc/passwd", ".."} {
		if _, err := s.Path(bad); !errors.Is(err, ErrBadPath) {
			t.Errorf("Path(%q) err = %v", bad, err)
		}
	}
	if p, err := s.Path("u/f.pdf"); err != nil || p != "/data/uploads/u/f.pdf" {
		t.Errorf("Path = %q, %v", p, err)
	}
	if err := s.Remove("../x"); !errors.Is(err, ErrBadPath) {
		t.Errorf("Remove escape: %v", err)
	}
}
