package ingest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// PagesPerDocument is how many PDF pages go into one readable document.
	PagesPerDocument = 10
	maxPDFPages      = 3000
	maxRangeOutput   = 16 << 20
	rangeTimeout     = 90 * time.Second
	infoTimeout      = 30 * time.Second
)

// zwnj is the zero-width non-joiner Persian uses inside words.
const zwnj = "\xe2\x80\x8c"

// PageRange is an inclusive, 1-based page span.
type PageRange struct{ First, Last int }

// PageRanges splits total pages into consecutive ranges of per pages.
func PageRanges(total, per int) []PageRange {
	if total <= 0 || per <= 0 {
		return nil
	}
	var out []PageRange
	for first := 1; first <= total; first += per {
		out = append(out, PageRange{First: first, Last: min(first+per-1, total)})
	}
	return out
}

// RangeTitle names a range for readers: «صفحه‌های ۱ تا ۱۰» or «صفحه ۱۲» for a single page.
func RangeTitle(r PageRange) string {
	if r.First == r.Last {
		return "صفحه " + Digits(r.First)
	}
	return "صفحه" + zwnj + "های " + Digits(r.First) + " تا " + Digits(r.Last)
}

// PDFReader extracts text with poppler's pdfinfo and pdftotext.
type PDFReader struct {
	PdfinfoBin   string // default "pdfinfo"
	PdftotextBin string // default "pdftotext"
}

func (p PDFReader) info() string {
	if p.PdfinfoBin != "" {
		return p.PdfinfoBin
	}
	return "pdfinfo"
}

func (p PDFReader) totext() string {
	if p.PdftotextBin != "" {
		return p.PdftotextBin
	}
	return "pdftotext"
}

var pagesRe = regexp.MustCompile(`(?m)^Pages:\s+(\d+)`)

// parsePageCount reads the page count from pdfinfo output.
func parsePageCount(out string) (int, error) {
	m := pagesRe.FindStringSubmatch(out)
	if m == nil {
		return 0, ErrPDFBroken
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return 0, ErrPDFBroken
	}
	return n, nil
}

// Read extracts the PDF at path into documents of PagesPerDocument pages.
// onProgress is called after every range with the pages done and the total.
func (p PDFReader) Read(ctx context.Context, path string, onProgress func(done, total int)) ([]Document, error) {
	total, err := p.pageCount(ctx, path)
	if err != nil {
		return nil, err
	}
	if total > maxPDFPages {
		return nil, ErrPDFTooLong
	}

	var docs []Document
	letters := 0
	for _, r := range PageRanges(total, PagesPerDocument) {
		raw, err := p.text(ctx, path, r)
		if err != nil {
			return nil, err
		}
		md := ReflowLayoutText(raw)
		letters += countLetters(md)
		if md != "" {
			docs = append(docs, Document{Title: RangeTitle(r), Markdown: md})
		}
		if onProgress != nil {
			onProgress(r.Last, total)
		}
	}
	if letters < max(50, total*10) {
		return nil, ErrScannedPDF
	}
	return docs, nil
}

func (p PDFReader) pageCount(ctx context.Context, path string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, infoTimeout)
	defer cancel()
	var out, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, p.info(), path)
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return 0, classifyPDFTool(ctx, err, stderr.String())
	}
	return parsePageCount(out.String())
}

func (p PDFReader) text(ctx context.Context, path string, r PageRange) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, rangeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.totext(), "-layout", "-enc", "UTF-8",
		"-f", strconv.Itoa(r.First), "-l", strconv.Itoa(r.Last), path, "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", classifyPDFTool(ctx, err, "")
	}
	b, readErr := io.ReadAll(io.LimitReader(stdout, maxRangeOutput+1))
	if len(b) > maxRangeOutput {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return "", ErrPDFBroken
	}
	if err := cmd.Wait(); err != nil {
		return "", classifyPDFTool(ctx, err, stderr.String())
	}
	if readErr != nil {
		return "", readErr
	}
	return string(b), nil
}

// classifyPDFTool maps a poppler failure to a sentinel; the tool's stderr is never surfaced.
func classifyPDFTool(ctx context.Context, err error, stderr string) error {
	var ee *exec.ExitError
	switch {
	case errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist):
		return ErrPDFToolMiss
	case ctx.Err() != nil:
		return ctx.Err()
	case strings.Contains(stderr, "Incorrect password") || (errors.As(err, &ee) && ee.ExitCode() == 3):
		return ErrPDFLocked
	}
	return fmt.Errorf("%w: %v", ErrPDFBroken, err)
}

func countLetters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

var (
	spaceRun   = regexp.MustCompile(`[ \t]{2,}`)
	listMarker = regexp.MustCompile(`^([•◦▪●■□‣·]|[-*–—])\s+`)
	numbered   = regexp.MustCompile(`^(\d+|[۰-۹]+|[a-zA-Z])[.)]\s+`)
	pageNumber = regexp.MustCompile(`^[0-9۰-۹]{1,4}$`)
)

// ReflowLayoutText turns `pdftotext -layout` output (columns of padding, hard-wrapped lines,
// form feeds between pages) into readable paragraphs separated by blank lines.
// A line that stops well short of the page's longest line ends its paragraph; list items
// and numbered items always start a new one.
func ReflowLayoutText(raw string) string {
	var pages []string
	for _, pg := range strings.Split(Clean(strings.ReplaceAll(raw, "\f", "\n\f\n")), "\f") {
		if t := reflowPage(pg); t != "" {
			pages = append(pages, t)
		}
	}
	return strings.Join(pages, "\n\n")
}

func reflowPage(page string) string {
	var lines []string
	for _, l := range strings.Split(page, "\n") {
		lines = append(lines, spaceRun.ReplaceAllString(strings.TrimSpace(l), " "))
	}
	lines = dropPageNumbers(lines)

	maxLen := 0
	for _, l := range lines {
		maxLen = max(maxLen, utf8.RuneCountInString(l))
	}

	var paras []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, joinWrapped(cur))
			cur = nil
		}
	}
	for _, l := range lines {
		if l == "" {
			flush()
			continue
		}
		if len(cur) > 0 {
			prev := cur[len(cur)-1]
			short := float64(utf8.RuneCountInString(prev)) < 0.65*float64(maxLen)
			if short || listMarker.MatchString(l) || numbered.MatchString(l) {
				flush()
			}
		}
		cur = append(cur, l)
	}
	flush()
	for i, p := range paras {
		paras[i] = markdownSafe(p)
	}
	return strings.Join(paras, "\n\n")
}

// dropPageNumbers removes a bare number on the first or last non-blank line of a page.
func dropPageNumbers(lines []string) []string {
	first, last := -1, -1
	for i, l := range lines {
		if l != "" {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return nil
	}
	for _, i := range []int{last, first} {
		if i >= 0 && pageNumber.MatchString(lines[i]) && last != first {
			lines[i] = ""
		}
	}
	return lines
}

// joinWrapped joins hard-wrapped lines with spaces and repairs a trailing hyphen
// ("exam-" + "ple" becomes "example") when the next line starts in lower case.
func joinWrapped(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		if i == 0 {
			b.WriteString(l)
			continue
		}
		s := b.String()
		if strings.HasSuffix(s, "-") && len(s) >= 2 {
			prev, _ := utf8.DecodeLastRuneInString(s[:len(s)-1])
			next, _ := utf8.DecodeRuneInString(l)
			if unicode.IsLetter(prev) && unicode.IsLower(next) {
				b.Reset()
				b.WriteString(s[:len(s)-1])
				b.WriteString(l)
				continue
			}
		}
		b.WriteByte(' ')
		b.WriteString(l)
	}
	return b.String()
}

// markdownSafe turns bullets into Markdown list items and escapes a leading character
// that would otherwise turn a paragraph into a heading, quote or code block.
func markdownSafe(p string) string {
	if m := listMarker.FindString(p); m != "" {
		return "- " + strings.TrimSpace(p[len(m):])
	}
	if strings.HasPrefix(p, "#") || strings.HasPrefix(p, ">") || strings.HasPrefix(p, "```") || strings.HasPrefix(p, "~~~") {
		return `\` + p
	}
	return p
}
