package jobs

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const translationChunkSize = 5000

var markdownHeading = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t\r\n]|$)`)

type codeRange struct{ start, end int }

// translationChunks groups whole Markdown blocks. A single oversized block stays intact,
// and every byte, including the whitespace at each boundary, belongs to a chunk.
func translationChunks(markdown string) []string {
	source := []byte(markdown)
	root := goldmark.DefaultParser().Parse(text.NewReader(source))
	var code []codeRange
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && (node.Kind() == ast.KindFencedCodeBlock || node.Kind() == ast.KindCodeBlock) {
			lines := node.Lines()
			if lines.Len() != 0 {
				first, last := lines.At(0), lines.At(lines.Len()-1)
				lineStart := strings.LastIndexByte(markdown[:first.Start], '\n') + 1
				code = append(code, codeRange{lineStart, last.Stop})
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	inCode := func(offset int) bool {
		for len(code) > 0 && offset > code[0].end {
			code = code[1:]
		}
		return len(code) > 0 && offset >= code[0].start
	}

	var chunks []string
	var chunkStart, chunkSize, blockStart, blockSize int
	addBlock := func(end int) {
		if chunkSize > 0 && chunkSize+blockSize > translationChunkSize {
			chunks = append(chunks, markdown[chunkStart:blockStart])
			chunkStart, chunkSize = blockStart, 0
		}
		chunkSize += blockSize
		blockStart, blockSize = end, 0
	}

	offset := 0
	for line := range strings.SplitAfterSeq(markdown, "\n") {
		if markdownHeading.MatchString(line) && !inCode(offset) {
			addBlock(offset)
		}
		offset += len(line)
		blockSize += utf8.RuneCountInString(line)
		if strings.Trim(line, " \t\r\n") == "" && !inCode(offset) {
			addBlock(offset)
		}
	}
	addBlock(len(markdown))
	if chunkStart < len(markdown) {
		chunks = append(chunks, markdown[chunkStart:])
	}
	return chunks
}

func translationCodeOnly(markdown string) bool {
	source := []byte(markdown)
	root := goldmark.DefaultParser().Parse(text.NewReader(source))
	codeOnly := true
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node.Kind() {
		case ast.KindCodeBlock, ast.KindFencedCodeBlock, ast.KindCodeSpan:
			return ast.WalkSkipChildren, nil
		case ast.KindDocument, ast.KindParagraph, ast.KindTextBlock, ast.KindBlockquote, ast.KindList, ast.KindListItem:
			return ast.WalkContinue, nil
		case ast.KindText:
			segment := node.(*ast.Text).Segment
			if strings.TrimSpace(string(segment.Value(source))) == "" {
				return ast.WalkContinue, nil
			}
		}
		codeOnly = false
		return ast.WalkStop, nil
	})
	return codeOnly
}
