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
	"io/fs"
	"os"
	"path/filepath"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var (
	linkRe = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)\)`)
	// githubOnly matches ../issues/N and ../pull/N at any depth.
	githubOnly = regexp.MustCompile(`^(\.\./)+(issues|pull)/[0-9]+$`)
	headingRe  = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)[ \t]*#*[ \t]*$`)
	setextRe   = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	mdLinkRe   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	// htmlAnchorRe finds <a name="x"> and <a id="x">, which GitHub honours.
	htmlAnchorRe = regexp.MustCompile(`<a\s+[^>]*?(?:name|id)\s*=\s*"([^"]+)"`)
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
	open bool
	ch   byte
	n    int
}

func (f *fence) step(line string) bool {
	if f.open {
		if fenceCloses(line, f.ch, f.n) {
			f.open = false
		}
		return true
	}
	if ch, n, ok := fenceOpen(line); ok {
		f.open, f.ch, f.n = true, ch, n
		return true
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

// slug turns heading text into a GitHub anchor: markup removed, lower case,
// punctuation dropped, spaces to hyphens.
func slug(text string) string {
	text = mdLinkRe.ReplaceAllString(text, "$1")
	text = strings.NewReplacer("`", "", "*", "").Replace(text)
	for i := 0; i < 3; i++ {
		text = emphasisRe.ReplaceAllString(text, "${1}${3}${5}")
	}
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

// anchors returns the anchors of the headings in md, outside fenced blocks.
// A repeated heading's later slugs get -1, -2 and so on.
func anchors(md string) map[string]bool {
	out := map[string]bool{}
	seen := map[string]int{}
	add := func(text string) {
		sl := slug(text)
		if n := seen[sl]; n > 0 {
			out[fmt.Sprintf("%s-%d", sl, n)] = true
		} else {
			out[sl] = true
		}
		seen[sl]++
	}
	var f fence
	var para []string // the lines of the paragraph being read
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if f.step(line) {
			para = nil
			continue
		}
		// An explicit anchor counts only as HTML: not inside an inline code
		// span, and not in an indented code block.
		if !strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "\t") {
			for _, m := range htmlAnchorRe.FindAllStringSubmatch(htmlCommentRe.ReplaceAllString(stripCodeSpans(line), ""), -1) {
				out[strings.ToLower(m[1])] = true
			}
		}
		if strings.TrimSpace(line) == "" {
			para = nil
			continue
		}
		content := line
		if loc := containerRe.FindStringIndex(line); loc != nil {
			content = line[loc[1]:]
		}
		if m := headingRe.FindStringSubmatch(content); m != nil {
			add(m[1])
			para = nil
			continue
		}
		// A paragraph followed by === or --- is a setext heading, and the
		// heading is the whole paragraph, however many lines it has.
		if setextRe.MatchString(line) && len(para) > 0 {
			add(strings.Join(para, " "))
			para = nil
			continue
		}
		para = append(para, strings.TrimSpace(line))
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
		for lineNo, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
			if f.step(line) {
				continue
			}
			for _, m := range linkRe.FindAllStringSubmatch(line, -1) {
				target := m[1]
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
