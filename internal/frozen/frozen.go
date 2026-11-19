// Package frozen checks that the normative block of docs/protocol.md still
// matches Appendix A of docs/prd.md byte for byte after normalisation: line
// endings converted to LF, trailing whitespace stripped from each line, and
// leading and trailing blank lines removed. Nothing else may differ.
package frozen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Protocol01SHA256 is the SHA-256 of protocol 0.1: Appendix A of
// docs/prd.md as frozen on 7 November 2026, after Normalise. Comparing the
// two copies with each other cannot see a change made to both, so the text
// is pinned here. A change to the protocol is a versioned protocol change
// that needs the maintainer's approval; only then does this value change.
const Protocol01SHA256 = "b5758225e191fc438b2311d000f0f8752e0f0ad77b56d60b7a8f42f1ffe5bf42"

// Protocol01Heading is the heading line of Appendix A, pinned with the text.
const Protocol01Heading = "## Appendix A: protocol"

var (
	atxRe    = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	setextRe = regexp.MustCompile(`^ {0,3}(?:=+|-+)[ \t]*$`)
	fenceRe  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	// containerRe is the block-quote and list-item markers at a line's start.
	containerRe = regexp.MustCompile(`^(?:(?: {0,3}>[ ]?)|(?: {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ ]{1,4}))+`)
)

// countHeadings counts the Markdown headings whose text starts with name:
// ATX headings of any level, indented up to three spaces, and setext
// headings (a line underlined with = or -). Lines inside fenced code blocks
// and HTML comments are not headings.
func countHeadings(text, name string) int {
	lines := strings.Split(text, "\n")
	// The container markers are read past first (PX43-16, CG43-4): a
	// heading, a fence and a setext underline in a block quote or a list
	// item are rendered as such too, so a fence inside a quote is code
	// (PX43-20).
	contents := make([]string, len(lines))
	// readable marks the lines outside fences and comments, in one pass in
	// Markdown's order: a fence line inside a comment is not a fence, and
	// `<!--` inside a fence is not a comment.
	readable := make([]bool, len(lines))
	fence, fenceInContainer, inComment := "", false, false
	for i, line := range lines {
		content := containerRe.ReplaceAllString(line, "")
		contents[i] = content
		switch {
		case fence != "":
			// A fence opened at the top level is closed by a top-level
			// line only: a quoted fence line inside it is its text
			// (PX43-21). One opened in a container is closed in it.
			closer := line
			if fenceInContainer {
				closer = content
			}
			if m := fenceRe.FindStringSubmatch(closer); m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(closer[strings.Index(closer, m[1])+len(m[1]):]) == "" {
				fence = ""
			}
		case inComment:
			inComment = commentOpenAfter(content, true)
		default:
			if m := fenceRe.FindStringSubmatch(content); m != nil {
				fence, fenceInContainer = m[1], content != line
				continue
			}
			// A line that starts a comment is HTML, not a heading; a
			// comment opened later in a line hides the lines after it until
			// it closes (CG43-6).
			readable[i] = !strings.HasPrefix(strings.TrimLeft(content, " "), "<!--")
			inComment = commentOpenAfter(content, false)
		}
	}
	n := 0
	for i, content := range contents {
		if !readable[i] {
			continue
		}
		if m := atxRe.FindStringSubmatch(content); m != nil {
			if strings.HasPrefix(plainText(m[1]), name) {
				n++
			}
			continue
		}
		t := strings.TrimSpace(content)
		if t != "" && len(content)-len(strings.TrimLeft(content, " ")) <= 3 && i+1 < len(lines) && readable[i+1] && setextRe.MatchString(contents[i+1]) && strings.HasPrefix(plainText(t), name) {
			n++
		}
	}
	return n
}

// commentOpenAfter reports whether an HTML comment is open at the end of s,
// given whether one was open at its start. Outside a comment, `<!--` in a
// code span opens nothing.
func commentOpenAfter(s string, in bool) bool {
	for {
		if in {
			k := strings.Index(s, "-->")
			if k < 0 {
				return true
			}
			s, in = s[k+3:], false
			continue
		}
		t := withoutCodeSpans(s)
		k := strings.Index(t, "<!--")
		if k < 0 {
			return false
		}
		s, in = t[k+4:], true
	}
}

// withoutCodeSpans blanks each code span in s (a backtick run closed by a
// run of the same length), keeping the other text where it was.
func withoutCodeSpans(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		n := runAt(b, i)
		end := -1
		for j := i + n; j < len(b); {
			if b[j] == '`' {
				m := runAt(b, j)
				if m == n {
					end = j + m
					break
				}
				j += m
				continue
			}
			j++
		}
		if end < 0 {
			i += n
			continue
		}
		for k := i; k < end; k++ {
			b[k] = ' '
		}
		i = end
	}
	return string(b)
}

// runAt returns the length of the backtick run starting at b[i].
func runAt(b []byte, i int) int {
	n := 0
	for i+n < len(b) && b[i+n] == '`' {
		n++
	}
	return n
}

var (
	strongStarRe = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	emStarRe     = regexp.MustCompile(`\*([^*]+)\*`)
	// Underscore emphasis opens and closes at a word's edge only, so a
	// lone or inner underscore is a character (CG43-5).
	strongUnderRe = regexp.MustCompile(`(^|[^\p{L}\p{N}_])__([^_]+)__([^\p{L}\p{N}_]|$)`)
	emUnderRe     = regexp.MustCompile(`(^|[^\p{L}\p{N}_])_([^_]+)_([^\p{L}\p{N}_]|$)`)
)

// plainText reads a heading's text as a reader sees it: paired emphasis
// markers are removed, so that `**Appendix A**` reads as Appendix A
// (PX43-19), and a code span's text is kept as it is, underscores included
// (PX43-22).
func plainText(s string) string {
	var out strings.Builder
	b := []byte(s)
	text := func(t string) {
		for k := 0; k < 3; k++ {
			t = strongStarRe.ReplaceAllString(t, "$1")
			t = emStarRe.ReplaceAllString(t, "$1")
			t = strongUnderRe.ReplaceAllString(t, "$1$2$3")
			t = emUnderRe.ReplaceAllString(t, "$1$2$3")
		}
		out.WriteString(t)
	}
	start := 0
	for i := 0; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		n := runAt(b, i)
		end := -1
		for j := i + n; j < len(b); {
			if b[j] == '`' {
				m := runAt(b, j)
				if m == n {
					end = j
					break
				}
				j += m
				continue
			}
			j++
		}
		if end < 0 {
			i += n
			continue
		}
		text(s[start:i])
		out.WriteString(s[i+n : end])
		i = end + n
		start = i
	}
	text(s[start:])
	return strings.TrimSpace(out.String())
}

// Hash returns the SHA-256, in hexadecimal, of a block after Normalise.
func Hash(block string) string {
	sum := sha256.Sum256([]byte(Normalise(block)))
	return hex.EncodeToString(sum[:])
}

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

const (
	beginMarker = "<!-- normative:begin -->"
	endMarker   = "<!-- normative:end -->"
)

// countLines counts the lines of text that start with prefix, the way
// ExtractSection finds a heading.
func countLines(text, prefix string) int {
	return len(headingLine(prefix).FindAllStringIndex(text, -1))
}

// single reports each delimiter that count does not find exactly once in
// text, or nil if each is found once. A marker is counted anywhere, because
// ExtractMarkers finds it anywhere; a heading is counted at a line start.
func single(path, text string, count func(text, d string) int, delims ...string) []string {
	var problems []string
	for _, d := range delims {
		if n := count(text, d); n != 1 {
			problems = append(problems, fmt.Sprintf("%s: %q appears %d times; it must appear exactly once, so that the frozen check reads the only copy", path, d, n))
		}
	}
	return problems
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
	protoText := strings.ReplaceAll(string(protoBytes), "\r\n", "\n")
	prdText := strings.ReplaceAll(string(prdBytes), "\r\n", "\n")
	// Each file must hold exactly one block. With two, the comparison and
	// the pin would read the first, and an unchanged decoy placed first
	// would hide an edit to the second.
	if p := single(protocolPath, protoText, strings.Count, beginMarker, endMarker); p != nil {
		return p, nil
	}
	if p := single(prdPath, prdText, countLines, "## Appendix A", "## Appendix B"); p != nil {
		return p, nil
	}
	// GitHub renders other spellings as headings too: indented up to three
	// spaces, more spaces after the hashes, another level, or a setext
	// underline. A second Appendix A in any of them would show a reader two
	// protocols, only one of them pinned.
	for _, name := range []string{"Appendix A", "Appendix B"} {
		if n := countHeadings(prdText, name); n != 1 {
			return []string{fmt.Sprintf("%s: %d Markdown headings start with %q; exactly one must, so that the frozen check reads the only copy", prdPath, n, name)}, nil
		}
	}
	protoBlock, ok := ExtractMarkers(protoText)
	if !ok {
		return []string{fmt.Sprintf("%s: the normative markers were not found", protocolPath)}, nil
	}
	prdBlock, ok := ExtractSection(prdText, "## Appendix A", "## Appendix B")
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

// CheckPinned runs CheckFiles and also compares Appendix A with a pinned
// hash, so that the same edit made to both copies still fails. An empty
// slice means the two copies match each other and are the pinned text.
func CheckPinned(protocolPath, prdPath, want string) ([]string, error) {
	problems, err := CheckFiles(protocolPath, prdPath)
	if err != nil {
		return nil, err
	}
	prdBytes, err := os.ReadFile(prdPath)
	if err != nil {
		return nil, err
	}
	block, ok := ExtractSection(strings.ReplaceAll(string(prdBytes), "\r\n", "\n"), "## Appendix A", "## Appendix B")
	if !ok {
		// CheckFiles has already reported the missing headings.
		return problems, nil
	}
	// The heading line is outside the hashed block, so it is pinned on its
	// own: renaming the appendix is a change to the frozen text too.
	if h := headingLine("## Appendix A").FindString(strings.ReplaceAll(string(prdBytes), "\r\n", "\n")); strings.TrimRight(h, " \t") != Protocol01Heading {
		problems = append(problems, fmt.Sprintf("the Appendix A heading of %s is %q; the pinned heading is %q", prdPath, strings.TrimRight(h, " \t"), Protocol01Heading))
	}
	if got := Hash(block); got != want {
		problems = append(problems, fmt.Sprintf("Appendix A of %s is not the frozen protocol text: its SHA-256 is %s, and the pinned value is %s. A change to the protocol is a versioned protocol change that needs the maintainer's approval", prdPath, got, want))
	}
	return problems, nil
}
