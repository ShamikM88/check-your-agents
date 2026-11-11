// Package frozen checks that the normative block of docs/protocol.md still
// matches Appendix A of docs/prd.md byte for byte after normalisation: line
// endings converted to LF, trailing whitespace stripped from each line, and
// leading and trailing blank lines removed. Nothing else may differ.
package frozen

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	beginRe = regexp.MustCompile(`(?s)<!-- normative:begin -->\n(.*?)\n?<!-- normative:end -->`)
	// headingLine matches a heading line by its prefix, e.g. "## Appendix A".
	headingLine = func(prefix string) *regexp.Regexp {
		return regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(prefix) + `.*$`)
	}
)

// ExtractMarkers returns the text between "<!-- normative:begin -->" and
// "<!-- normative:end -->" (marker lines excluded), and whether both markers
// were found.
func ExtractMarkers(text string) (string, bool) {
	m := beginRe.FindStringSubmatchIndex(text)
	if m == nil {
		return "", false
	}
	return strings.Trim(text[m[2]:m[3]], "\n"), true
}

// ExtractSection returns the text between the line starting with startHeading
// and the next line starting with endHeading (heading lines excluded), and
// whether both were found.
func ExtractSection(text, startHeading, endHeading string) (string, bool) {
	start := headingLine(startHeading).FindStringIndex(text)
	if start == nil {
		return "", false
	}
	afterStart := text[start[1]:]
	end := headingLine(endHeading).FindStringIndex(afterStart)
	if end == nil {
		return "", false
	}
	return strings.Trim(afterStart[:end[0]], "\n"), true
}

// Normalise converts line endings to LF, strips trailing whitespace from each
// line, and removes leading and trailing blank lines.
func Normalise(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// CheckFiles compares the two normalised blocks and returns a problem per
// difference found. An empty slice means the copy is still exact.
func CheckFiles(protocolPath, prdPath string) ([]string, error) {
	protoBytes, err := os.ReadFile(protocolPath)
	if err != nil {
		return nil, err
	}
	prdBytes, err := os.ReadFile(prdPath)
	if err != nil {
		return nil, err
	}
	// Line endings are normalised on the whole file before extraction, so a
	// CRLF working copy still finds its markers.
	protoBlock, ok := ExtractMarkers(strings.ReplaceAll(string(protoBytes), "\r\n", "\n"))
	if !ok {
		return []string{fmt.Sprintf("%s: the normative markers were not found", protocolPath)}, nil
	}
	prdBlock, ok := ExtractSection(strings.ReplaceAll(string(prdBytes), "\r\n", "\n"), "## Appendix A", "## Appendix B")
	if !ok {
		return []string{fmt.Sprintf("%s: the Appendix A/B headings were not found", prdPath)}, nil
	}
	a, b := Normalise(protoBlock), Normalise(prdBlock)
	if a == b {
		return nil, nil
	}
	aLines, bLines := strings.Split(a, "\n"), strings.Split(b, "\n")
	var problems []string
	problems = append(problems, fmt.Sprintf("the normative block of %s differs from Appendix A of %s after normalisation", protocolPath, prdPath))
	for i := 0; i < len(aLines) || i < len(bLines); i++ {
		var x, y string
		if i < len(aLines) {
			x = aLines[i]
		}
		if i < len(bLines) {
			y = bLines[i]
		}
		if x != y {
			problems = append(problems, fmt.Sprintf("line %d: protocol has %q, PRD has %q", i+1, x, y))
			if len(problems) >= 6 {
				problems = append(problems, "(further differences suppressed)")
				break
			}
		}
	}
	return problems, nil
}
