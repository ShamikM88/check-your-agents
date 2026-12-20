// Package frozen checks that the normative block of docs/protocol.md still
// matches Appendix A of docs/prd-0.2.md byte for byte after normalisation: line
// endings converted to LF, trailing whitespace stripped from each line, and
// leading and trailing blank lines removed. Nothing else may differ. Both
// carry the current protocol, 0.2, pinned by its hash; the 0.1 text, kept in
// docs/protocol-0.1.md for 0.1 ledgers, stays pinned by its own (#65).
package frozen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// PRDPath is the frozen PRD that holds the protocol's Appendix A: the PRD
// for 0.1 and 0.2, frozen at 0.3 planning (2026-12-05). docs/prd.md is the
// current PRD, which points to docs/protocol.md and holds no copy.
const PRDPath = "docs/prd-0.2.md"

// Protocol01SHA256 is the SHA-256 of protocol 0.1: Appendix A of
// docs/prd.md (now docs/prd-0.2.md) as frozen on 7 November 2026, after Normalise. Comparing the
// two copies with each other cannot see a change made to both, so the text
// is pinned here. A change to the protocol is a versioned protocol change
// that needs the maintainer's approval; only then does this value change.
const Protocol01SHA256 = "b5758225e191fc438b2311d000f0f8752e0f0ad77b56d60b7a8f42f1ffe5bf42"

// Protocol02SHA256 is the SHA-256 of protocol 0.2: Appendix A of
// docs/prd-0.2.md after Normalise, as proposed on #65. It changes only with a
// versioned protocol change that the maintainer approves.
const Protocol02SHA256 = "93c61d57d872ebf99a0fc484bcda6dfd9c8e071c0d671651d633a424b68abb40"

// Protocol03SHA256 is the SHA-256 of protocol 0.3: the normative block of
// docs/protocol.md after Normalise, with the rule for a malformed Entry ID
// that the maintainer approved word for word on 2026-12-20 (#124). It
// changes only with a versioned protocol change that the maintainer approves.
const Protocol03SHA256 = "0ca97e9ac0fd6120c962130f13722dab2d14bebe309db8dc02a2cb927a109bc3"

// CurrentSHA256 is the pin of the protocol that docs/protocol.md holds.
// Protocol 0.2 stays in Appendix A of docs/prd-0.2.md and in
// docs/protocol-0.2.md, pinned by Protocol02SHA256.
const CurrentSHA256 = Protocol03SHA256

// Protocol01Heading is the heading line of Appendix A, pinned with the text.
const Protocol01Heading = "## Appendix A: protocol"

var (
	atxRe    = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	setextRe = regexp.MustCompile(`^ {0,3}(?:=+|-+)[ \t]*$`)
	fenceRe  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	// containerRe is the block-quote and list-item markers at a line's start.
	containerRe = regexp.MustCompile(`^(?:(?: {0,3}>[ ]?)|(?: {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ ]{1,4}))+`)
	// quoteMarkRe is one block-quote marker at a line's start.
	quoteMarkRe = regexp.MustCompile(`^ {0,3}> ?`)
	// listItemRe is a list-item marker and the spaces after it, which together
	// set the item's content column.
	listItemRe = regexp.MustCompile(`^( {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ ]{1,4})\S`)
	// headingStartRe is an ATX heading line; breakRe a thematic break.
	headingStartRe = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t]|$)`)
	breakRe        = regexp.MustCompile(`^ {0,3}(?:(?:\*[ \t]*){3,}|(?:-[ \t]*){3,}|(?:_[ \t]*){3,})$`)
)

// indentWidth is the number of leading spaces of s, whose tabs expandTabs has
// already expanded.
func indentWidth(s string) int {
	return len(s) - len(strings.TrimLeft(s, " "))
}

// expandTabs replaces each tab with the spaces that reach the next multiple
// of four columns, counted from the start of the line, as CommonMark counts
// them after a container marker (CG74-7).
func expandTabs(s string) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			n := 4 - col%4
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}

// container is an open block quote or list item; a list item's width is its
// content column, counted from where its container's content starts.
type container struct {
	quote bool
	width int
}

// countHeadings counts the Markdown headings whose text starts with name;
// see headingLines.
func countHeadings(text, name string) int { return len(headingLines(text, name)) }

// headingLines returns the lines, counted from 0, of the Markdown headings
// whose visible text starts with name: ATX headings of any level, indented
// up to three spaces, and setext headings (a line underlined with = or -).
// Lines inside fenced code blocks, indented code and HTML comments are not
// headings, and a comment inside a heading line is not its text (CG43-7).
func headingLines(text, name string) []int {
	lines := strings.Split(text, "\n")
	// The container markers are read past first (PX43-16, CG43-4): a
	// heading, a fence and a setext underline in a block quote or a list
	// item are rendered as such too, so a fence inside a quote is code
	// (PX43-20).
	contents := make([]string, len(lines))
	// readable marks the lines outside fences, indented code and comments,
	// in one pass in Markdown's order: a fence line inside a comment is not a
	// fence, and `<!--` inside a fence, indented code or a code span is not
	// a comment (PX43-25).
	readable := make([]bool, len(lines))
	fence, fenceInContainer, inComment, para := "", false, false, false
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
			para = false
		case inComment:
			_, inComment = uncomment(content, true)
			para = false
		default:
			if m := fenceRe.FindStringSubmatch(content); m != nil {
				fence, fenceInContainer, para = m[1], content != line, false
				continue
			}
			// A line indented four spaces outside a paragraph is code.
			if !para && (strings.HasPrefix(content, "    ") || strings.HasPrefix(content, "\t")) {
				continue
			}
			// A line that starts a comment is HTML, not a heading; a
			// comment opened later in a line hides the lines after it until
			// it closes (CG43-6).
			visible, open := uncomment(content, false)
			contents[i], inComment = visible, open
			readable[i] = !strings.HasPrefix(strings.TrimLeft(content, " "), "<!--")
			para = readable[i] && strings.TrimSpace(visible) != "" && !atxRe.MatchString(visible)
		}
	}
	var out []int
	for i, content := range contents {
		if !readable[i] {
			continue
		}
		if m := atxRe.FindStringSubmatch(content); m != nil {
			if strings.HasPrefix(plainText(m[1]), name) {
				out = append(out, i)
			}
			continue
		}
		t := strings.TrimSpace(content)
		if t != "" && len(content)-len(strings.TrimLeft(content, " ")) <= 3 && i+1 < len(lines) && readable[i+1] && setextRe.MatchString(contents[i+1]) && strings.HasPrefix(plainText(t), name) {
			out = append(out, i)
		}
	}
	return out
}

// uncomment returns s without what HTML comments hold, given whether a
// comment is open at its start, and whether one is open at its end. It reads
// s once, in source order: inside a comment only `-->` counts, so a backtick
// there pairs with nothing; outside one, a code span is kept as written and
// `<!--` in it opens nothing (PX43-25).
func uncomment(s string, in bool) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(s); {
		if in {
			k := strings.Index(s[i:], "-->")
			if k < 0 {
				return b.String(), true
			}
			i, in = i+k+3, false
			continue
		}
		switch {
		case s[i] == '`':
			n := runAt(s, i)
			if end := closingRun(s, i+n, n); end >= 0 {
				b.WriteString(s[i : end+n])
				i = end + n
				continue
			}
			b.WriteString(s[i : i+n])
			i += n
		case strings.HasPrefix(s[i:], "<!--"):
			i, in = i+4, true
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), in
}

// runAt returns the length of the backtick run starting at s[i].
func runAt(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

// closingRun returns where the backtick run of length n that closes a code
// span starts, searching s from from, or -1 if none does.
func closingRun(s string, from, n int) int {
	for j := from; j < len(s); {
		if s[j] != '`' {
			j++
			continue
		}
		m := runAt(s, j)
		if m == n {
			return j
		}
		j += m
	}
	return -1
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
// (PX43-19), also around a code span (PX43-24), and a code span's text is
// kept as it is, underscores included (PX43-22).
func plainText(s string) string {
	// Each code span is set aside behind a placeholder while emphasis is
	// removed, then put back.
	var spans []string
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '`' {
			b.WriteByte(s[i])
			i++
			continue
		}
		n := runAt(s, i)
		end := closingRun(s, i+n, n)
		if end < 0 {
			b.WriteString(s[i : i+n])
			i += n
			continue
		}
		fmt.Fprintf(&b, "\x00%d\x00", len(spans))
		spans = append(spans, s[i+n:end])
		i = end + n
	}
	t := b.String()
	for k := 0; k < 3; k++ {
		t = strongStarRe.ReplaceAllString(t, "$1")
		t = emStarRe.ReplaceAllString(t, "$1")
		t = strongUnderRe.ReplaceAllString(t, "$1$2$3")
		t = emUnderRe.ReplaceAllString(t, "$1$2$3")
	}
	for k, span := range spans {
		t = strings.Replace(t, fmt.Sprintf("\x00%d\x00", k), span, 1)
	}
	return strings.TrimSpace(t)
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

// markerHidden reports whether a line holding marker is inside a fenced
// block or an HTML comment that an earlier line opened: such a block is not
// what a reader sees, so a pinned copy hidden there must not pass (PX74-1).
func markerHidden(text, marker string) bool {
	fence, inComment := "", false
	// An indented code block starts at an indent of four columns past every
	// open container: the block quotes and list items open on earlier lines,
	// in the order they nest, each line's prefixes read in that order, and
	// tabs expanded from the start of the line (PX74-13, PX74-14, CG74-6,
	// CG74-7). It cannot interrupt a paragraph, so the line before it is
	// blank, a heading, a thematic break, a closing fence or code; an indented
	// line after a paragraph line continues the paragraph. A container a line
	// does not continue is closed after a blank line or a code line, or by a
	// new block marker, and is kept for a lazy paragraph line. Lines inside
	// a fence or a comment open no container, and a closing fence ends a
	// paragraph.
	prevBlank, prevCode := true, false
	var open []container
	for _, line := range strings.Split(text, "\n") {
		content := containerRe.ReplaceAllString(line, "")
		rest := expandTabs(strings.TrimRight(line, "\r"))
		n := 0
		for ; n < len(open); n++ {
			if open[n].quote {
				m := quoteMarkRe.FindString(rest)
				if m == "" {
					break
				}
				rest = rest[len(m):]
			} else {
				if indentWidth(rest) < open[n].width {
					break
				}
				rest = rest[open[n].width:]
			}
		}
		blank := strings.TrimSpace(rest) == ""
		inBlock := fence != "" || inComment
		code, ends := false, blank
		if !inBlock && !blank {
			if n < len(open) && (prevBlank || prevCode || startsBlock(rest)) {
				open = open[:n]
			}
			code = (prevBlank || prevCode) && indentWidth(rest) >= 4
			for !code {
				if breakRe.MatchString(rest) || headingStartRe.MatchString(rest) {
					ends = true
					break
				}
				if m := quoteMarkRe.FindString(rest); m != "" {
					open = append(open, container{quote: true})
					rest = rest[len(m):]
					// A new block quote's first line may itself be code.
					code = indentWidth(rest) >= 4
				} else if m := listItemRe.FindStringSubmatch(rest); m != nil {
					open = append(open, container{width: len(m[1])})
					rest = rest[len(m[1]):]
				} else {
					break
				}
			}
		}
		prevBlank, prevCode = ends, code
		// Hiding is decided at the marker's own column: a comment that closes
		// earlier on the line does not hide it, and one that opens earlier on
		// the line does (PX74-7).
		if i := strings.Index(line, marker); i >= 0 {
			if fence != "" || code {
				return true
			}
			if _, open := uncomment(line[:i], inComment); open {
				return true
			}
		}
		switch {
		case fence != "":
			if m := fenceRe.FindStringSubmatch(content); m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(content[strings.Index(content, m[1])+len(m[1]):]) == "" {
				fence = ""
				prevBlank, prevCode = true, false
			}
		case inComment:
			_, inComment = uncomment(content, true)
		default:
			if m := fenceRe.FindStringSubmatch(content); m != nil {
				fence = m[1]
				continue
			}
			_, inComment = uncomment(content, false)
		}
	}
	return false
}

// startsBlock reports whether s opens a block quote, a list item, a heading or
// a thematic break, which ends a paragraph instead of continuing it lazily.
func startsBlock(s string) bool {
	return quoteMarkRe.MatchString(s) || listItemRe.MatchString(s) || headingStartRe.MatchString(s) || breakRe.MatchString(s)
}

// hiddenMarkers returns a problem for each normative marker of path that
// sits inside a fence or a comment.
func hiddenMarkers(path, text string) []string {
	var problems []string
	for _, m := range []string{beginMarker, endMarker} {
		if markerHidden(text, m) {
			problems = append(problems, fmt.Sprintf("%s: %q is inside a fenced block or an HTML comment, so the text it marks is not what a reader sees", path, m))
		}
	}
	return problems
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
	if p := hiddenMarkers(protocolPath, protoText); p != nil {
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
		at := headingLines(prdText, name)
		if len(at) != 1 {
			return []string{fmt.Sprintf("%s: %d Markdown headings start with %q; exactly one must, so that the frozen check reads the only copy", prdPath, len(at), name)}, nil
		}
		// The line the check reads must be that visible heading, not a
		// copy hidden in a comment or code (PX43-23).
		if loc := headingLine("## " + name).FindStringIndex(prdText); loc == nil || strings.Count(prdText[:loc[0]], "\n") != at[0] {
			return []string{fmt.Sprintf("%s: the line starting %q is not the visible %s heading, so the frozen check would read a hidden copy", prdPath, "## "+name, name)}, nil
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

// CheckPinnedMarkers checks that the normative block of a single protocol
// page, such as docs/protocol-0.1.md, has the pinned hash: a kept version has
// no PRD copy to compare it with, so the hash is its only check.
func CheckPinnedMarkers(path, want string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	if p := single(path, text, strings.Count, beginMarker, endMarker); p != nil {
		return p, nil
	}
	if p := hiddenMarkers(path, text); p != nil {
		return p, nil
	}
	block, ok := ExtractMarkers(text)
	if !ok {
		return []string{fmt.Sprintf("%s has no normative block between the markers", path)}, nil
	}
	if got := Hash(block); got != want {
		return []string{fmt.Sprintf("the normative block of %s is not the pinned protocol text: its SHA-256 is %s, and the pinned value is %s. A change to the protocol is a versioned protocol change that needs the maintainer's approval", path, got, want)}, nil
	}
	return nil, nil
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
