package app

import (
	"bytes"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/adrg/frontmatter"
	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/adr"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

const (
	adrPrefix       = "ADR-"
	defaultFileMode = 0o600
	refOpenOffset   = 2
)

type textReplacement struct {
	start int
	end   int
	value string
}

func linkADRReferences(conf *config.Config, number adr.Number) error {
	list, err := adr.List(conf)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInternal, err)
	}

	target, ok := list[number]
	if !ok {
		return fmt.Errorf("%w: %w", ErrInternal, os.ErrNotExist)
	}

	path := filepath.Join(conf.Project, conf.Root, target.Filename)

	raw, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInternal, err)
	}

	var record adr.Adr

	body, err := frontmatter.Parse(bytes.NewReader(raw), &record)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInternal, err)
	}

	linked := linkADRMentions(string(body), list, number)
	if linked == string(body) {
		return nil
	}

	if bytes.HasSuffix(raw, body) {
		return rewriteADRBody(path, raw[:len(raw)-len(body)], linked)
	}

	record.Filename = target.Filename
	record.Body = []byte(linked)

	if err := adr.Update(conf, &record); err != nil {
		return fmt.Errorf("%w: %w", ErrInternal, err)
	}

	return nil
}

func rewriteADRBody(path string, prefix []byte, linkedBody string) error {
	updated := make([]byte, 0, len(prefix)+len(linkedBody))
	updated = append(updated, prefix...)
	updated = append(updated, linkedBody...)

	mode := os.FileMode(defaultFileMode)
	if info, statErr := os.Stat(path); statErr == nil { // #nosec G304
		mode = info.Mode().Perm()
	}

	if err := os.WriteFile(path, updated, mode); err != nil { // #nosec G304,G703
		return fmt.Errorf("%w: %w", ErrInternal, err)
	}

	return nil
}

func linkADRMentions(body string, adrs adr.Adrs, self adr.Number) string {
	source := []byte(body)
	markdownParser := goldmark.New(goldmark.WithExtensions(extension.GFM))
	doc := markdownParser.Parser().Parse(text.NewReader(source))

	replacements := collectADRReplacements(doc, source, adrs, self)
	if len(replacements) == 0 {
		return body
	}

	return applyReplacements(source, replacements)
}

func collectADRReplacements(doc ast.Node, source []byte, adrs adr.Adrs, self adr.Number) []textReplacement {
	var replacements []textReplacement

	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch typed := node.(type) {
		case *ast.CodeBlock, *ast.FencedCodeBlock, *ast.CodeSpan,
			*ast.Link, *ast.Image, *ast.AutoLink,
			*ast.HTMLBlock, *ast.RawHTML, *ast.LinkReferenceDefinition:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			replacements = appendSegmentReplacements(replacements, source, typed.Segment, adrs, self)
		}

		return ast.WalkContinue, nil
	})
	if err != nil {
		return nil
	}

	return replacements
}

func applyReplacements(source []byte, replacements []textReplacement) string {
	slices.SortFunc(replacements, func(left, right textReplacement) int {
		return cmp.Compare(left.start, right.start)
	})

	out := slices.Clone(source)
	prevStart := len(source)

	for _, rep := range slices.Backward(replacements) {
		if rep.end > prevStart {
			continue
		}

		out = slices.Replace(out, rep.start, rep.end, []byte(rep.value)...)
		prevStart = rep.start
	}

	return string(out)
}

func appendSegmentReplacements(
	dst []textReplacement,
	source []byte,
	seg text.Segment,
	adrs adr.Adrs,
	self adr.Number,
) []textReplacement {
	if seg.IsEmpty() || seg.Start < 0 || seg.Stop > len(source) || seg.Start >= seg.Stop {
		return dst
	}

	for idx := seg.Start; idx < seg.Stop; {
		if rep, ok := matchADRReplacement(source, idx, seg.Stop, adrs, self); ok {
			dst = append(dst, rep)
			idx = rep.end

			continue
		}

		idx++
	}

	return dst
}

func matchADRReplacement(
	source []byte,
	start int,
	segStop int,
	adrs adr.Adrs,
	self adr.Number,
) (textReplacement, bool) {
	if !bytes.HasPrefix(source[start:segStop], []byte(adrPrefix)) {
		return textReplacement{start: 0, end: 0, value: ""}, false
	}

	digitsStart := start + len(adrPrefix)
	pos := digitsStart

	for pos < segStop && isASCIIDigit(source[pos]) {
		pos++
	}

	if pos == digitsStart || !validADRBoundaries(source, start, pos) {
		return textReplacement{start: 0, end: 0, value: ""}, false
	}

	num, err := strconv.Atoi(string(source[digitsStart:pos]))
	if err != nil {
		return textReplacement{start: 0, end: 0, value: ""}, false
	}

	target, exists := adrs[adr.Number(num)]
	if !exists || target.Number == self {
		return textReplacement{start: 0, end: 0, value: ""}, false
	}

	return textReplacement{
		start: start,
		end:   pos,
		value: "[" + string(source[start:pos]) + "](" + target.Filename + ")",
	}, true
}

func validADRBoundaries(source []byte, start, end int) bool {
	return !isBlockedBeforeADR(source, start) && !isBlockedAfterADR(source, end)
}

func isBlockedBeforeADR(source []byte, start int) bool {
	if start <= 0 {
		return false
	}

	prev := source[start-1]
	if isASCIIAlphaNum(prev) || isBlockedPrefixChar(prev) {
		return true
	}

	return prev == '[' && start >= refOpenOffset && source[start-refOpenOffset] == ']'
}

func isBlockedPrefixChar(char byte) bool {
	switch char {
	case '_', '-', '/', '\\', ':', '@':
		return true
	default:
		return false
	}
}

func isBlockedAfterADR(source []byte, end int) bool {
	if end >= len(source) {
		return false
	}

	next := source[end]
	if isASCIIAlphaNum(next) || next == '_' || next == '-' || next == '/' {
		return true
	}

	return next == '.' && end+1 < len(source) && isASCIIAlphaNum(source[end+1])
}

func isASCIIDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isASCIIAlphaNum(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || isASCIIDigit(char)
}
