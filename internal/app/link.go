package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/adrg/frontmatter"
	"github.com/corani/adr/config"
	"github.com/corani/adr/internal/adr"
)

const (
	adrPrefix       = "ADR-"
	minFenceLen     = 3
	maxFenceIndent  = 3
	escapeSeqLen    = 2
	defaultFileMode = 0o600
)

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
	lines := strings.Split(body, "\n")

	var (
		inFence   bool
		fenceChar byte
		fenceLen  int
	)

	for idx, line := range lines {
		if inFence {
			if isClosingFence(line, fenceChar, fenceLen) {
				inFence = false
			}

			continue
		}

		if char, length, ok := parseFence(line); ok {
			inFence = true
			fenceChar = char
			fenceLen = length

			continue
		}

		lines[idx] = linkADRMentionsInLine(line, adrs, self)
	}

	return strings.Join(lines, "\n")
}

func linkADRMentionsInLine(line string, adrs adr.Adrs, self adr.Number) string {
	var out strings.Builder

	for idx := 0; idx < len(line); {
		if nextIdx, skipped := skipSpecialToken(line, idx); skipped {
			out.WriteString(line[idx:nextIdx])

			idx = nextIdx

			continue
		}

		if nextIdx, replaced, ok := formatADRMatch(line, idx, adrs, self); ok {
			out.WriteString(replaced)

			idx = nextIdx

			continue
		}

		out.WriteByte(line[idx])
		idx++
	}

	return out.String()
}

func skipSpecialToken(line string, idx int) (int, bool) {
	if line[idx] == '\\' && idx+1 < len(line) {
		return idx + escapeSeqLen, true
	}

	if line[idx] == '`' {
		return skipCodeSpan(line, idx), true
	}

	if line[idx] == '[' {
		if nextIdx, ok := skipMarkdownLink(line, idx); ok {
			return nextIdx, true
		}
	}

	return skipURL(line, idx)
}

func formatADRMatch(line string, idx int, adrs adr.Adrs, self adr.Number) (int, string, bool) {
	endIdx, num, ok := matchADRReference(line, idx)
	if !ok {
		return 0, "", false
	}

	target, exists := adrs[num]
	if !exists || target.Number == self {
		return 0, "", false
	}

	return endIdx, "[" + line[idx:endIdx] + "](" + target.Filename + ")", true
}

func parseFence(line string) (byte, int, bool) {
	pos := skipLeadingSpaces(line, maxFenceIndent)
	if pos >= len(line) {
		return 0, 0, false
	}

	char := line[pos]
	if char != '`' && char != '~' {
		return 0, 0, false
	}

	count := countRepeated(line, pos, char)
	if count < minFenceLen {
		return 0, 0, false
	}

	if char == '`' && strings.IndexByte(line[pos+count:], '`') >= 0 {
		return 0, 0, false
	}

	return char, count, true
}

func isClosingFence(line string, fenceChar byte, minLen int) bool {
	pos := skipLeadingSpaces(line, maxFenceIndent)
	if pos >= len(line) || line[pos] != fenceChar {
		return false
	}

	count := countRepeated(line, pos, fenceChar)
	if count < minLen {
		return false
	}

	rest := strings.TrimRight(line[pos+count:], " \t\r")

	return rest == ""
}

func skipLeadingSpaces(line string, maxSpaces int) int {
	pos := 0
	for pos < len(line) && pos < maxSpaces && line[pos] == ' ' {
		pos++
	}

	return pos
}

func countRepeated(line string, start int, target byte) int {
	count := 0
	for start+count < len(line) && line[start+count] == target {
		count++
	}

	return count
}

func skipCodeSpan(line string, start int) int {
	tickCount := countRepeated(line, start, '`')
	pos := start + tickCount

	for pos < len(line) {
		if line[pos] != '`' {
			pos++

			continue
		}

		closing := countRepeated(line, pos, '`')
		if closing == tickCount {
			return pos + closing
		}

		pos += closing
	}

	return start + tickCount
}

func skipMarkdownLink(line string, start int) (int, bool) {
	pos, ok := findClosingBracket(line, start)
	if !ok || pos >= len(line) {
		return 0, false
	}

	switch line[pos] {
	case '(':
		return skipLinkDestination(line, pos)
	case '[':
		return skipBracketRef(line, pos)
	default:
		return 0, false
	}
}

func findClosingBracket(line string, start int) (int, bool) {
	pos := start + 1
	depth := 1

	for pos < len(line) && depth > 0 {
		switch line[pos] {
		case '\\':
			if pos+1 < len(line) {
				pos += escapeSeqLen

				continue
			}
		case '`':
			pos = skipCodeSpan(line, pos)

			continue
		case '[':
			depth++
		case ']':
			depth--
		}

		pos++
	}

	return pos, depth == 0
}

func skipLinkDestination(line string, start int) (int, bool) {
	pos := start + 1
	depth := 1

	for pos < len(line) && depth > 0 {
		switch line[pos] {
		case '\\':
			if pos+1 < len(line) {
				pos += escapeSeqLen

				continue
			}
		case '(':
			depth++
		case ')':
			depth--
		}

		pos++
	}

	if depth != 0 {
		return 0, false
	}

	return pos, true
}

func skipBracketRef(line string, start int) (int, bool) {
	pos := start + 1

	for pos < len(line) {
		if line[pos] == '\\' && pos+1 < len(line) {
			pos += escapeSeqLen

			continue
		}

		if line[pos] == ']' {
			return pos + 1, true
		}

		pos++
	}

	return 0, false
}

func skipURL(line string, start int) (int, bool) {
	if !strings.HasPrefix(line[start:], "https://") && !strings.HasPrefix(line[start:], "http://") {
		return 0, false
	}

	pos := start
	for pos < len(line) {
		switch line[pos] {
		case ' ', '\t', '\r', '>', ')', ']':
			return pos, true
		}

		pos++
	}

	return pos, true
}

func matchADRReference(line string, start int) (int, adr.Number, bool) {
	if !strings.HasPrefix(line[start:], adrPrefix) {
		return 0, 0, false
	}

	digitsStart := start + len(adrPrefix)
	pos := digitsStart

	for pos < len(line) && isASCIIDigit(line[pos]) {
		pos++
	}

	if pos == digitsStart || !validADRBoundaries(line, start, pos) {
		return 0, 0, false
	}

	num, err := strconv.Atoi(line[digitsStart:pos])
	if err != nil {
		return 0, 0, false
	}

	return pos, adr.Number(num), true
}

func validADRBoundaries(line string, start, end int) bool {
	if start > 0 && isBlockedBeforeADR(line[start-1]) {
		return false
	}

	if end >= len(line) {
		return true
	}

	if isBlockedAfterADR(line[end]) {
		return false
	}

	if line[end] == '.' && end+1 < len(line) && isASCIIAlphaNum(line[end+1]) {
		return false
	}

	return true
}

func isASCIIDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isASCIIAlphaNum(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || isASCIIDigit(char)
}

func isBlockedBeforeADR(char byte) bool {
	return isASCIIAlphaNum(char) || char == '_' || char == '-' || char == '/'
}

func isBlockedAfterADR(char byte) bool {
	return isASCIIAlphaNum(char) || char == '_' || char == '-'
}
