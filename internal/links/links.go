// Package links checks that every relative link in README.md, docs/** and
// skills/** resolves to a file in the repository. http(s) links and mailto
// links are skipped, and (../)+issues/N and (../)+pull/N are allowed as
// GitHub-only links. A link may carry a #fragment: the file is looked up
// without it, and when the target is a Markdown file (or the page itself) the
// fragment must match one of its headings. Links inside fenced code blocks
// are not checked.
package links

import (
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var (
	linkRe = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)\)`)
	// refDefRe is a reference-style link definition, `[label]: target`.
	// A label that starts with ^ is a footnote, `[^1]: text`, not a link.
	refDefRe = regexp.MustCompile(`^ {0,3}\[[^\]^][^\]]*\]:[ \t]*<?([^\s>]+)>?`)
	// githubOnly matches ../issues/N and ../pull/N at any depth.
	githubOnly = regexp.MustCompile(`^(\.\./)+(issues|pull)/[0-9]+$`)
	headingRe  = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)[ \t]*#*[ \t]*$`)
	setextRe   = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	mdLinkRe   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	// htmlAnchorRe finds <a name="x"> and <a id="x">, which GitHub honours.
	htmlAnchorRe = regexp.MustCompile(`<a\s+(?:[^>]*?\s)?(?:name|id)\s*=\s*"([^"]+)"`)
	// anchorTagRe finds an <a> tag on one line, and anchorAttrRe each
	// name="x" and id="x" in it, so a tag with both gives both (PX48-18).
	anchorTagRe  = regexp.MustCompile(`<a\s[^>]*(?:>|$)`)
	anchorAttrRe = regexp.MustCompile(`\s(?:name|id)\s*=\s*"([^"]+)"`)
	// htmlTagRe finds an inline HTML tag in heading text.
	htmlTagRe = regexp.MustCompile(`</?[A-Za-z][^>]*>`)
	// emphasisRe matches _text_ and __text__ used as emphasis: the underscores
	// sit at a word edge. Underscores inside a word (snake_case) do not match.
	emphasisRe = regexp.MustCompile(`(^|[^\p{L}\p{N}_])(_{1,3})([^_]+)(_{1,3})([^\p{L}\p{N}_]|$)`)
	// htmlCommentRe finds an HTML comment on one line.
	htmlCommentRe = regexp.MustCompile(`<!--.*?-->`)
	// containerRe matches the prefix a block quote or a list item puts before
	// a heading: one or more block quote markers (> with at most three spaces
	// before it and one after) or list markers (a bullet or a number, at most
	// three spaces before it, one to four after). A line with no such prefix
	// keeps its own indentation, so four spaces still make a code block.
	containerRe = regexp.MustCompile(`^(?:(?: {0,3}>[ ]?)|(?: {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ ]{1,4}))+`)
	// bareMarkersRe matches a list marker with nothing after it: an empty
	// list item.
	bareMarkersRe = regexp.MustCompile(`^ {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ \t]*$`)
)

// fenceOpen reports whether line opens a fenced code block, and with which
// character and run length: at most three spaces of indent, three or more
// backticks or tildes, and no backtick in a backtick fence's info string.
func fenceOpen(line string) (ch byte, n int, ok bool) {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 || t == "" || (t[0] != '`' && t[0] != '~') {
		return 0, 0, false
	}
	ch = t[0]
	for n < len(t) && t[n] == ch {
		n++
	}
	if n < 3 || (ch == '`' && strings.Contains(t[n:], "`")) {
		return 0, 0, false
	}
	return ch, n, true
}

// fenceCloses reports whether line closes a fence opened with ch and n: the
// same character, at least as long, and nothing but spaces after it.
func fenceCloses(line string, ch byte, n int) bool {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 || t == "" || t[0] != ch {
		return false
	}
	run := 0
	for run < len(t) && t[run] == ch {
		run++
	}
	return run >= n && strings.TrimSpace(t[run:]) == ""
}

// fence tracks whether a line is inside a fenced block. step returns true
// for a fence line and for any line inside a fence.
type fence struct {
	open      bool
	ch        byte
	n         int
	container bool // the opening line had a block quote or list prefix
}

// stripContainer removes a block quote or list prefix from line. A list
// marker followed by five or more spaces starts an indented code block, so
// padded reports that the rest of the line is code, not text.
func stripContainer(line string) (content string, padded bool) {
	loc := containerRe.FindStringIndex(line)
	if loc == nil {
		return line, false
	}
	prefix, rest := line[:loc[1]], line[loc[1]:]
	return rest, strings.HasSuffix(prefix, "    ") && strings.HasPrefix(rest, " ")
}

func (f *fence) step(line string) bool {
	content, padded := stripContainer(line)
	if f.open {
		if f.container {
			line = content
		}
		if fenceCloses(line, f.ch, f.n) {
			f.open = false
		}
		return true
	}
	if ch, n, ok := fenceOpen(line); ok {
		f.open, f.ch, f.n, f.container = true, ch, n, false
		return true
	}
	if content != line && !padded {
		if ch, n, ok := fenceOpen(content); ok {
			f.open, f.ch, f.n, f.container = true, ch, n, true
			return true
		}
	}
	return false
}

// stripCodeSpans removes inline code spans from a line. A span opens with a
// run of backticks and closes at the next run of the same length, so a
// double-backtick span can hold a single backtick. An unclosed run stays.
func stripCodeSpans(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		n := j - i
		k := j
		closed := -1
		for k < len(line) {
			if line[k] != '`' {
				k++
				continue
			}
			m := k
			for m < len(line) && line[m] == '`' {
				m++
			}
			if m-k == n {
				closed = m
				break
			}
			k = m
		}
		if closed < 0 {
			b.WriteString(line[i:j])
			i = j
			continue
		}
		i = closed
	}
	return b.String()
}

// uncommented returns line without what HTML comments hold, given whether a
// comment is open at its start, and whether one is open at its end. It reads
// the line once, in source order (PX44-12): inside a comment only `-->`
// counts, so a backtick there pairs with nothing; outside one, a code span
// (a backtick run closed later on the line by a run of the same length) is
// kept as written, and `<!--` in it opens nothing.
func uncommented(line string, in bool) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(line); {
		if in {
			k := strings.Index(line[i:], "-->")
			if k < 0 {
				return b.String(), true
			}
			i, in = i+k+3, false
			continue
		}
		switch {
		case line[i] == '`':
			n := 0
			for i+n < len(line) && line[i+n] == '`' {
				n++
			}
			end := -1
			for j := i + n; j < len(line); {
				if line[j] != '`' {
					j++
					continue
				}
				m := 0
				for j+m < len(line) && line[j+m] == '`' {
					m++
				}
				if m == n {
					end = j + m
					break
				}
				j += m
			}
			if end < 0 {
				end = i + n
			}
			b.WriteString(line[i:end])
			i = end
		case strings.HasPrefix(line[i:], "<!--"):
			i, in = i+4, true
		default:
			b.WriteByte(line[i])
			i++
		}
	}
	return b.String(), in
}

// slug turns heading text into a GitHub anchor: markup removed, lower case,
// punctuation dropped, spaces to hyphens.
func slug(text string) string {
	text = mdLinkRe.ReplaceAllString(text, "$1")
	// Code spans are lifted out first: markup inside them is literal.
	var spans []string
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '`' {
			out.WriteByte(text[i])
			i++
			continue
		}
		j := i
		for j < len(text) && text[j] == '`' {
			j++
		}
		n := j - i
		end := -1
		for k := j; k < len(text); {
			if text[k] != '`' {
				k++
				continue
			}
			m := k
			for m < len(text) && text[m] == '`' {
				m++
			}
			if m-k == n {
				end = k
				break
			}
			k = m
		}
		if end < 0 {
			i = j // an unclosed run of backticks is dropped
			continue
		}
		spans = append(spans, text[j:end])
		out.WriteRune(rune(0xE000 + len(spans) - 1))
		i = end + n
	}
	text = out.String()
	text = htmlTagRe.ReplaceAllString(text, "")
	text = html.UnescapeString(text)
	text = strings.ReplaceAll(text, "*", "")
	for i := 0; i < 3; i++ {
		text = emphasisRe.ReplaceAllString(text, "${1}${3}${5}")
	}
	var b strings.Builder
	for _, r := range text {
		if r >= 0xE000 && int(r-0xE000) < len(spans) {
			b.WriteString(spans[r-0xE000])
			continue
		}
		b.WriteRune(r)
	}
	var s strings.Builder
	for _, r := range strings.ToLower(b.String()) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_' || r == '-':
			s.WriteRune(r)
		case r == ' ':
			s.WriteByte('-')
		}
	}
	return s.String()
}

// heading is one heading of a page: its anchor, its level, the line where
// it starts (a setext heading starts at its paragraph's first line), and
// the line after it, where its section starts.
type heading struct {
	anchor      string
	level       int
	first, body int
}

// readHeadings returns the headings of md, outside fenced blocks, in page
// order, with GitHub's anchors (a repeated heading's later slugs get -1, -2
// and so on), and the explicit HTML anchors (`<a name>`, `<a id>`). The
// links check and Section both read headings here, so an anchor one
// accepts the other finds.
func readHeadings(md string) ([]heading, map[string]bool) {
	var hs []heading
	explicit := map[string]bool{}
	taken := map[string]bool{}
	seen := map[string]int{}
	anchorOf := func(text string) string {
		sl := slug(text)
		if !taken[sl] {
			taken[sl] = true
			return sl
		}
		// The slug is taken: count up until a free one is found, as GitHub
		// does, so a heading "Foo 1" after two "Foo" becomes foo-1-1.
		n := seen[sl]
		for {
			n++
			if cand := fmt.Sprintf("%s-%d", sl, n); !taken[cand] {
				taken[cand] = true
				seen[sl] = n
				return cand
			}
		}
	}
	var f fence
	var para []string // the lines of the paragraph being read
	paraStart := 0
	paraKind := "plain" // the container of the paragraph being read
	listCol := 0        // the content column of the open list item, or 0
	inComment := false
	// addAnchors records the explicit anchors in what a reader sees of a
	// line: not inside a code span. Every name and id of a tag counts
	// (PX48-18).
	addAnchors := func(visible string) {
		for _, tag := range anchorTagRe.FindAllString(stripCodeSpans(visible), -1) {
			for _, m := range anchorAttrRe.FindAllStringSubmatch(tag, -1) {
				explicit[strings.ToLower(m[1])] = true
			}
		}
	}
	for i, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		// Inside an HTML comment nothing is a heading or an anchor, and a
		// fence line is not a fence, until the comment ends (CG48-4,
		// PX48-16). The line that ends it is HTML, but an anchor after the
		// end is read (PX44-12).
		if inComment {
			var rest string
			rest, inComment = uncommented(line, true)
			addAnchors(rest)
			para = nil
			continue
		}
		if f.step(line) {
			para = nil
			continue
		}
		if strings.TrimSpace(line) == "" {
			para = nil
			continue
		}
		// Indented code, outside a paragraph, is code: it holds no heading,
		// no anchor and no comment opener (PX44-10, PX44-11). Four spaces
		// count from the container's content start.
		content, padded := stripContainer(line)
		if content == line && listCol > 0 && len(line)-len(strings.TrimLeft(line, " ")) >= listCol {
			content = line[listCol:]
		}
		if padded || (len(para) == 0 && (strings.HasPrefix(content, "    ") || strings.HasPrefix(content, "\t"))) {
			// A list marker followed by five or more spaces starts
			// indented code too.
			para = nil
			continue
		}
		// What a reader sees of the line: comments removed, read in source
		// order with code spans (PX44-12). A comment opened here hides the
		// lines after it; a line that starts with one is HTML, not a
		// heading or a paragraph. A comment inside a heading is not part of
		// its name (PX44-13, CG44-2).
		line, inComment = uncommented(line, false)
		addAnchors(line)
		if strings.HasPrefix(strings.TrimLeft(content, " "), "<!--") {
			para = nil
			continue
		}
		content, _ = stripContainer(line)
		// The container a line belongs to (PX44-8): a block quote of some
		// depth, a list item (a marker line starts a new one), a list item's
		// continuation (indented to its content), or none.
		kind, newItem := "plain", false
		if prefix := line[:len(line)-len(content)]; prefix != "" {
			if listMarkerRe.MatchString(prefix) {
				kind, newItem, listCol = fmt.Sprintf("list:%d", len(prefix)), true, len(prefix)
			} else {
				kind = fmt.Sprintf("quote:%d", strings.Count(prefix, ">"))
			}
		} else if listCol > 0 && len(line)-len(strings.TrimLeft(line, " ")) >= listCol {
			kind, content = fmt.Sprintf("list:%d", listCol), line[listCol:]
		} else {
			listCol = 0
		}
		inContainer := kind != "plain"
		if m := headingRe.FindStringSubmatch(content); m != nil {
			t := strings.TrimLeft(content, " ")
			hs = append(hs, heading{anchorOf(m[1]), len(t) - len(strings.TrimLeft(t, "#")), i, i + 1})
			para = nil
			continue
		}
		// Inside a block quote or list item, a paragraph and its setext
		// underline are both prefixed; such a paragraph is read on its own,
		// never joined to a plain one (PX44-6).
		// A paragraph and its underline must be in the same container, and a
		// new list item starts a new paragraph.
		if kind != paraKind || newItem {
			para = nil
		}
		paraKind = kind
		if inContainer {
			if m := setextRe.FindStringSubmatch(content); m != nil && len(para) > 0 && !newItem {
				level := 2
				if m[1][0] == '=' {
					level = 1
				}
				hs = append(hs, heading{anchorOf(strings.Join(para, " ")), level, paraStart, i + 1})
				para = nil
				continue
			}
			if strings.TrimSpace(content) == "" {
				para = nil
				continue
			}
			// Four spaces past the container's content start indented code,
			// which cannot start a paragraph (PX44-10).
			if len(para) == 0 && (strings.HasPrefix(content, "    ") || strings.HasPrefix(content, "\t")) {
				continue
			}
			if len(para) == 0 {
				paraStart = i
			}
			para = append(para, strings.TrimSpace(content))
			continue
		}
		// An indented line cannot start a paragraph, so it is code; inside a
		// paragraph it is a continuation line.
		if (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) && len(para) == 0 {
			continue
		}
		// A paragraph followed by === or --- is a setext heading, and the
		// heading is the whole paragraph, however many lines it has.
		if m := setextRe.FindStringSubmatch(line); m != nil && len(para) > 0 {
			level := 2
			if m[1][0] == '=' {
				level = 1
			}
			hs = append(hs, heading{anchorOf(strings.Join(para, " ")), level, paraStart, i + 1})
			para = nil
			continue
		}
		if len(para) == 0 {
			paraStart = i
		}
		para = append(para, strings.TrimSpace(line))
	}
	return hs, explicit
}

// anchors returns the anchors of the headings in md, outside fenced blocks,
// and its explicit HTML anchors.
func anchors(md string) map[string]bool {
	hs, out := readHeadings(md)
	for _, h := range hs {
		out[h.anchor] = true
	}
	return out
}

// markdownFiles returns README.md at the root plus every .md file under
// docs/ and skills/, sorted for a stable order.
func markdownFiles(root string) ([]string, error) {
	var files []string
	if info, err := os.Stat(filepath.Join(root, "README.md")); err == nil && !info.IsDir() {
		files = append(files, "README.md")
	}
	for _, dir := range []string{"docs", "skills"} {
		base := filepath.Join(root, dir)
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil // the directory is not there yet
				}
				return err
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				rel, _ := filepath.Rel(root, path)
				files = append(files, filepath.ToSlash(rel))
			}
			if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

// CheckTree walks README.md, docs/ and skills/ under root and returns one
// problem string per link that does not resolve.
func CheckTree(root string) []string {
	files, err := markdownFiles(root)
	if err != nil {
		return []string{fmt.Sprintf("links: %v", err)}
	}
	var problems []string
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			problems = append(problems, fmt.Sprintf("links: %s: %v", rel, err))
			continue
		}
		var f fence
		// An HTML tag may run over several lines: `<a` on one line and
		// `href=` on the next. The open tag is carried to the next line,
		// and its link is reported on the line where the tag began.
		// An HTML tag may run over several lines: `<a` on one line and
		// `href=` on the next. The open tag is carried to the next line, and
		// its link is reported on the line where the tag began; a blank line
		// ends it. An HTML comment may run over several lines too.
		var openTag string
		openLine := 0
		inComment := false
		for lineNo, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
			// Inside an HTML comment nothing is read, not even a fence
			// line, until the comment ends (PX48-9).
			if !inComment && f.step(line) {
				openTag = ""
				continue
			}
			if strings.TrimSpace(line) == "" {
				openTag = ""
			}
			// A link inside a code span or an HTML comment is not a link.
			// Inline links, reference-style definitions and HTML links are
			// all checked, inside block quotes and list items too. What a
			// line shows between comments is read whatever the state at its
			// end (PX48-12).
			var text string
			text, inComment = visibleText(line, inComment)
			content, padded := stripContainer(text)
			if strings.TrimSpace(content) == "" || bareMarkersRe.MatchString(content) {
				// An empty line, or an empty block-quote or list line (a
				// bare marker too, PX48-15), ends the paragraph, so no tag
				// is carried past it (PX48-13).
				openTag = ""
			}
			if padded {
				// A list marker and five or more spaces: indented code.
				content = ""
			}
			type target struct {
				value string
				line  int
			}
			var targets []target
			for _, m := range linkRe.FindAllStringSubmatch(text, -1) {
				targets = append(targets, target{m[1], lineNo + 1})
			}
			if m := refDefRe.FindStringSubmatch(content); m != nil {
				targets = append(targets, target{m[1], lineNo + 1})
			}
			html, carried := content, 0
			if openTag != "" {
				html, carried = openTag+" "+content, len(openTag)+1
			}
			tags, open, openAt := aTags(html)
			for _, tag := range tags {
				at := lineNo + 1
				if tag.start < carried {
					at = openLine
				}
				if href, ok := hrefOf(tag.text); ok {
					targets = append(targets, target{href, at})
				}
			}
			openTag = open
			if open != "" && openAt >= carried {
				openLine = lineNo + 1
			}
			for _, tg := range targets {
				target, lineNo := tg.value, tg.line-1
				if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
					strings.HasPrefix(target, "mailto:") {
					continue
				}
				if githubOnly.MatchString(target) {
					continue
				}
				fileTarget, frag, hasFrag := strings.Cut(target, "#")
				if fileTarget == "" {
					// A link to a heading on the same page.
					if hasFrag && frag != "" && !hasAnchor(string(data), frag) {
						problems = append(problems, fmt.Sprintf("%s:%d: link to %q: anchor %q is not a heading on this page", rel, lineNo+1, target, frag))
					}
					continue
				}
				resolved := filepath.Clean(filepath.Join(filepath.Dir(rel), strings.TrimSuffix(fileTarget, "/")))
				if fileTarget == "/" {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q does not resolve", rel, lineNo+1, target))
					continue
				}
				// The link must stay inside the repository root, whether or
				// not the outside target happens to exist on this machine.
				if resolved == ".." || strings.HasPrefix(resolved, ".."+string(filepath.Separator)) {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q escapes the repository", rel, lineNo+1, target))
					continue
				}
				targetPath := filepath.Join(root, resolved)
				if _, err := os.Stat(targetPath); err != nil {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q does not resolve", rel, lineNo+1, target))
					continue
				}
				// A symlink inside the tree can point outside it; compare
				// canonical paths after resolving symlinks.
				if escapesRoot(root, targetPath) {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q escapes the repository", rel, lineNo+1, target))
					continue
				}
				if hasFrag && frag != "" && strings.HasSuffix(strings.ToLower(resolved), ".md") {
					other, err := os.ReadFile(targetPath)
					if err == nil && !hasAnchor(string(other), frag) {
						problems = append(problems, fmt.Sprintf("%s:%d: link to %q: anchor %q is not a heading in %s", rel, lineNo+1, target, frag, filepath.ToSlash(resolved)))
					}
				}
			}
		}
	}
	return problems
}

// escapesRoot reports whether target, after resolving symlinks, lies
// outside root. A symlink inside the tree can point outside it, and the
// link's target then resolves lexically inside the root, so only a
// canonical-path comparison catches it. Errors resolve to false: the
// caller has already checked the target exists.
func escapesRoot(root, target string) bool {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rootCanon, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return false
	}
	targetCanon, err := filepath.EvalSymlinks(targetAbs)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootCanon, targetCanon)
	if err != nil {
		return true
	}
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// hasAnchor reports whether md has a heading that makes frag an anchor. The
// comparison ignores case and decodes %-escapes, as GitHub does.
func hasAnchor(md, frag string) bool {
	if dec, err := url.PathUnescape(frag); err == nil {
		frag = dec
	}
	return anchors(md)[strings.ToLower(frag)]
}

// Section returns the part of md under the heading whose anchor is frag:
// from the line after that heading to the next heading of the same or a
// higher level, or to the end. It reads headings as the links check does
// (ATX and setext, in block quotes and list items too, outside fenced
// blocks), and compares the fragment ignoring case and after decoding
// %-escapes, as hasAnchor does. It reports whether the heading was found.
func Section(md, frag string) (string, bool) {
	if dec, err := url.PathUnescape(frag); err == nil {
		frag = dec
	}
	frag = strings.ToLower(frag)
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	hs, _ := readHeadings(md)
	for k, h := range hs {
		if h.anchor != frag {
			continue
		}
		end := len(lines)
		for _, next := range hs[k+1:] {
			if next.level <= h.level {
				end = next.first
				break
			}
		}
		return strings.Join(lines[h.body:end], "\n"), true
	}
	return "", false
}

// listMarkerRe finds a list marker in a container prefix.
var listMarkerRe = regexp.MustCompile(`(?:^|[ >])(?:[-*+]|[0-9]{1,9}[.)])[ ]`)
