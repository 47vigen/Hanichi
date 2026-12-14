package ingest

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPageRanges(t *testing.T) {
	tests := []struct {
		total, per int
		want       []PageRange
	}{
		{0, 10, nil},
		{1, 10, []PageRange{{1, 1}}},
		{10, 10, []PageRange{{1, 10}}},
		{11, 10, []PageRange{{1, 10}, {11, 11}}},
		{25, 10, []PageRange{{1, 10}, {11, 20}, {21, 25}}},
	}
	for _, tt := range tests {
		got := PageRanges(tt.total, tt.per)
		if fmt.Sprint(got) != fmt.Sprint(tt.want) {
			t.Errorf("PageRanges(%d,%d) = %v, want %v", tt.total, tt.per, got, tt.want)
		}
	}
}

func TestRangeTitle(t *testing.T) {
	if got, want := RangeTitle(PageRange{1, 10}), "صفحه\xe2\x80\x8cهای ۱ تا ۱۰"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := RangeTitle(PageRange{21, 21}), "صفحه ۲۱"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got := RangeTitle(PageRange{101, 110}); !strings.Contains(got, "۱۰۱ تا ۱۱۰") {
		t.Errorf("title = %q", got)
	}
}

func TestParsePageCount(t *testing.T) {
	out := "Title:          x\nProducer:       y\nPages:          42\nEncrypted:      no\n"
	if n, err := parsePageCount(out); err != nil || n != 42 {
		t.Errorf("n=%d err=%v", n, err)
	}
	for _, bad := range []string{"", "Pages: 0", "no pages here"} {
		if _, err := parsePageCount(bad); err == nil {
			t.Errorf("parsePageCount(%q) should fail", bad)
		}
	}
}

func TestReflowLayoutText(t *testing.T) {
	raw := "" +
		"   Chapter One                                                                    \n" +
		"\n" +
		"   This is a paragraph that is wrapped by the layout engine so it fills the line   \n" +
		"   and continues here, still filling the whole line, up to an exam-                 \n" +
		"   ple of a hyphenated word that ends the first paragraph.                         \n" +
		"\n" +
		"   • first item that is long enough to look like it was wrapped by the engine right\n" +
		"     at the edge of the page   with    odd    spacing.                              \n" +
		"   • second item                                                                   \n" +
		"   1. numbered item                                                                \n" +
		"\n" +
		"   # not a heading but a hash at the start of a line in the original PDF           \n" +
		"\n" +
		"   12\n"
	got := ReflowLayoutText(raw)
	want := strings.Join([]string{
		"Chapter One",
		"This is a paragraph that is wrapped by the layout engine so it fills the line and continues here, still filling the whole line, up to an example of a hyphenated word that ends the first paragraph.",
		"- first item that is long enough to look like it was wrapped by the engine right at the edge of the page with odd spacing.",
		"- second item",
		"1. numbered item",
		`\# not a heading but a hash at the start of a line in the original PDF`,
	}, "\n\n")
	if got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
	}

	// Pages are separated by form feeds and become separate paragraphs.
	two := ReflowLayoutText("First page text line.\n\f\nSecond page text line.\n")
	if two != "First page text line.\n\nSecond page text line." {
		t.Errorf("two pages = %q", two)
	}
	if got := ReflowLayoutText("\n\n  \f \n"); got != "" {
		t.Errorf("blank input = %q", got)
	}
}

func TestReflowPersian(t *testing.T) {
	raw := "این یک بند فارسی است که در چند خط شکسته شده و باید به هم وصل شود تا خوانا باشد\nو این ادامه‌ی همان بند است که کوتاه‌تر تمام می‌شود.\n"
	got := ReflowLayoutText(raw)
	if strings.Contains(got, "\n") || !strings.Contains(got, "باشد و این ادامه") {
		t.Errorf("got %q", got)
	}
}

// minimalPDF builds a valid PDF with one line of Helvetica text per page.
func minimalPDF(pages []string) []byte {
	var buf bytes.Buffer
	var offsets []int
	obj := func(s string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), s)
	}
	buf.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, len(pages))
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for i, text := range pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", 5+2*i))
		stream := fmt.Sprintf("BT /F1 12 Tf 72 700 Td (%s) Tj ET", text)
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return buf.Bytes()
}

func havePoppler(t *testing.T) {
	t.Helper()
	for _, b := range []string{"pdfinfo", "pdftotext"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("%s not installed", b)
		}
	}
}

func TestPDFReaderWithPoppler(t *testing.T) {
	havePoppler(t)
	pages := make([]string, 23)
	for i := range pages {
		pages[i] = fmt.Sprintf("Hello from page %d of the test document with enough letters to count as text", i+1)
	}
	file := filepath.Join(t.TempDir(), "t.pdf")
	if err := os.WriteFile(file, minimalPDF(pages), 0o600); err != nil {
		t.Fatal(err)
	}
	var progress []int
	docs, err := PDFReader{}.Read(context.Background(), file, func(done, total int) {
		progress = append(progress, done)
		if total != 23 {
			t.Errorf("total = %d", total)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 3 {
		t.Fatalf("docs = %d, want 3", len(docs))
	}
	if docs[0].Title != RangeTitle(PageRange{1, 10}) || docs[2].Title != RangeTitle(PageRange{21, 23}) {
		t.Errorf("titles = %q, %q", docs[0].Title, docs[2].Title)
	}
	if !strings.Contains(docs[1].Markdown, "page 15") {
		t.Errorf("doc 2 = %q", docs[1].Markdown)
	}
	if fmt.Sprint(progress) != "[10 20 23]" {
		t.Errorf("progress = %v", progress)
	}
}

func TestPDFReaderScannedAndBroken(t *testing.T) {
	havePoppler(t)
	dir := t.TempDir()
	blank := filepath.Join(dir, "blank.pdf")
	if err := os.WriteFile(blank, minimalPDF([]string{"", ""}), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (PDFReader{}).Read(context.Background(), blank, nil); !isErr(err, ErrScannedPDF) {
		t.Errorf("blank pdf: %v", err)
	}
	broken := filepath.Join(dir, "broken.pdf")
	if err := os.WriteFile(broken, []byte("%PDF-1.4 definitely not a pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := (PDFReader{}).Read(context.Background(), broken, nil)
	if !isErr(err, ErrPDFBroken) {
		t.Errorf("broken pdf: %v", err)
	}
	if UserMessage(err) != "فایل PDF خراب است یا خوانده نمی‌شود." {
		t.Errorf("message = %q", UserMessage(err))
	}
}

func TestPDFReaderMissingTools(t *testing.T) {
	_, err := PDFReader{PdfinfoBin: "/nonexistent/pdfinfo"}.Read(context.Background(), "x.pdf", nil)
	if !isErr(err, ErrPDFToolMiss) {
		t.Errorf("err = %v", err)
	}
}
