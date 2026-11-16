// Package release holds the release checks for the public repository (R6,
// #10): the README's opening, the LICENSE, and the committed outside-link
// report. None of them uses the network; the report is a dated observation
// that `cya-check outside-links` writes, and this check reads it.
package release

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/outsidelinks"
)

// ReportPath is the committed outside-link report, relative to the root.
const ReportPath = "docs/link-report.md"

const (
	definition = "**Check Your Agents is an open-source accountability protocol for multi-agent work.**"
	tagline    = "> Your agent says it's done. Here's how to check."

	// licenceSHA256 is the SHA-256 of the MIT licence as committed in the
	// scaffold commit (line endings normalised to LF).
	licenceSHA256 = "1b272ded4bda5edc83267d38992949d9909c999e2d4bfcf279636ae2592a8940"
)

var (
	dateRe   = regexp.MustCompile(`(?m)^Date: ([0-9]{4}-[0-9]{2}-[0-9]{2})\s*$`)
	statusOK = regexp.MustCompile(`^[23][0-9]{2}$`)
	// containerRe is the prefix a block quote or a list item puts before a line.
	containerRe = regexp.MustCompile(`^(?:(?: {0,3}>[ ]?)|(?: {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ ]{1,4}))+`)
)

// Check returns every problem in the release checks, sorted.
func Check(root string) []string {
	var p []string
	p = append(p, readme(root)...)
	p = append(p, licence(root)...)
	p = append(p, linkReport(root)...)
	sort.Strings(p)
	return p
}

func read(root, rel string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	return strings.ReplaceAll(string(b), "\r\n", "\n"), err
}

// readme checks that the first paragraph is the definition sentence, that the
// next non-blank line is the tagline, and that the page links the security page.
func readme(root string) []string {
	text, err := read(root, "README.md")
	if err != nil {
		return []string{"README.md: " + err.Error()}
	}
	var p []string
	lines := strings.Split(text, "\n")
	i := 0
	for i < len(lines) && (strings.TrimSpace(lines[i]) == "" || strings.HasPrefix(lines[i], "#")) {
		i++ // skip the title
	}
	var first []string
	for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
		first = append(first, strings.TrimSpace(lines[i]))
		i++
	}
	if strings.Join(first, " ") != definition {
		p = append(p, "README.md: the first paragraph must be exactly the definition sentence "+definition+", with the rest of the introduction in a later paragraph")
	}
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) || strings.TrimSpace(lines[i]) != tagline {
		p = append(p, "README.md: the line after the first paragraph must be the tagline "+tagline)
	}
	if !strings.Contains(outsideFences(text), "](docs/security.md)") {
		p = append(p, "README.md: must link docs/security.md in the text, not only inside a fenced code block")
	}
	return p
}

// outsideFences returns text with every fenced code block removed. A fence
// opens with three or more backticks or tildes, indented at most three
// spaces, and closes only with the same character, at least as long.
func outsideFences(text string) string {
	var out []string
	var open, inContainer bool
	var ch byte
	var n int
	// fenceAt reports the character and run length of a fence opening at the
	// start of s (indented at most three spaces).
	fenceAt := func(s string) (byte, int, bool) {
		t := strings.TrimLeft(s, " ")
		if len(s)-len(t) > 3 || t == "" || (t[0] != '`' && t[0] != '~') {
			return 0, 0, false
		}
		run := 0
		for run < len(t) && t[run] == t[0] {
			run++
		}
		if run < 3 || (t[0] == '`' && strings.Contains(t[run:], "`")) {
			return 0, 0, false
		}
		return t[0], run, true
	}
	for _, line := range strings.Split(text, "\n") {
		stripped := line
		if loc := containerRe.FindStringIndex(line); loc != nil {
			stripped = line[loc[1]:]
		}
		if open {
			cmp := line
			if inContainer {
				cmp = stripped
			}
			t := strings.TrimLeft(cmp, " ")
			if len(cmp)-len(t) <= 3 && t != "" && t[0] == ch {
				run := 0
				for run < len(t) && t[run] == ch {
					run++
				}
				if run >= n && strings.TrimSpace(t[run:]) == "" {
					open = false
				}
			}
			continue
		}
		if c, run, ok := fenceAt(line); ok {
			open, ch, n, inContainer = true, c, run, false
			continue
		}
		if stripped != line {
			if c, run, ok := fenceAt(stripped); ok {
				open, ch, n, inContainer = true, c, run, true
				continue
			}
		}
		// An indented code block (four spaces or a tab) is not a rendered
		// link, and neither is an inline code span.
		if strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") {
			continue
		}
		out = append(out, stripCodeSpans(line))
	}
	return strings.Join(out, "\n")
}

// stripCodeSpans removes inline code spans from a line. A span opens with a
// run of backticks and closes at the next run of the same length. An unclosed
// run stays.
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

// licence checks that LICENSE is the scaffold commit's MIT text.
func licence(root string) []string {
	text, err := read(root, "LICENSE")
	if err != nil {
		return []string{"LICENSE: " + err.Error()}
	}
	sum := sha256.Sum256([]byte(text))
	if hex.EncodeToString(sum[:]) != licenceSHA256 {
		return []string{"LICENSE: does not match the scaffold commit's MIT licence"}
	}
	return nil
}

// markdown returns README.md and every .md file under docs/ and skills/,
// except the report itself.
func markdown(root string) []string {
	var paths []string
	add := func(path string) {
		if rel, err := filepath.Rel(root, path); err == nil && filepath.ToSlash(rel) != ReportPath {
			paths = append(paths, path)
		}
	}
	add(filepath.Join(root, "README.md"))
	for _, dir := range []string{"docs", "skills"} {
		_ = filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				add(path)
			}
			return nil
		})
	}
	sort.Strings(paths)
	return paths
}

// linkReport checks the committed report: dated, every outside link in
// README.md, docs/ and skills/ listed, and none marked dead.
func linkReport(root string) []string {
	text, err := read(root, ReportPath)
	if err != nil || strings.TrimSpace(text) == "" {
		return []string{ReportPath + ": the committed outside-link report is missing or empty; run `go run ./cmd/cya-check outside-links " + ReportPath + "`"}
	}
	var p []string
	switch dates := dateRe.FindAllStringSubmatch(text, -1); {
	case len(dates) == 0:
		p = append(p, ReportPath+": the report is not dated (a line `Date: YYYY-MM-DD`)")
	case len(dates) > 1:
		p = append(p, ReportPath+": the report has more than one `Date:` line")
	default:
		d, err := time.Parse("2006-01-02", dates[0][1])
		if err != nil {
			p = append(p, ReportPath+": the report is not dated with a real calendar date (`Date: "+dates[0][1]+"`)")
		} else if d.After(time.Now().UTC().AddDate(0, 0, 1)) {
			p = append(p, ReportPath+": the report is dated in the future (`Date: "+dates[0][1]+"`)")
		}
	}
	// Every row counts, so a duplicate or an old row cannot hide a dead link.
	status := map[string]string{}
	// Only the report's own table counts: not a row in a fenced example, not
	// a pipe line outside the table, not a second table.
	rows, ok := reportRows(text)
	if !ok {
		p = append(p, ReportPath+": no table with the header `URL | Status` in the report")
	}
	for i, cells := range rows {
		if len(cells) < 2 {
			p = append(p, fmt.Sprintf("%s: table row %d has no status (want | URL | Status | Final URL |)", ReportPath, i+1))
			continue
		}
		u, s := cells[0], cells[1]
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			p = append(p, fmt.Sprintf("%s: table row %d: %q is not a URL", ReportPath, i+1, u))
			continue
		}
		if _, dup := status[u]; dup {
			p = append(p, ReportPath+": "+u+" is listed twice in the report")
		}
		status[u] = s
		if !statusOK.MatchString(s) && !blockedToAutomation(u, s) {
			p = append(p, ReportPath+": "+u+" is dead in the report (status "+s+")")
		}
	}
	for _, u := range outsidelinks.Collect(markdown(root)) {
		if _, ok := status[u]; !ok {
			p = append(p, ReportPath+": "+u+" is linked from the pages but is not in the report")
		}
	}
	return p
}

// splitRow splits a table row into trimmed cells.
func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// reportRows returns the data rows of the first table whose header starts
// with URL and Status, outside fenced blocks.
func reportRows(text string) ([][]string, bool) {
	lines := strings.Split(outsideFences(text), "\n")
	for i := 0; i+1 < len(lines); i++ {
		h := splitRow(lines[i])
		if len(h) < 2 || h[0] != "URL" || h[1] != "Status" {
			continue
		}
		sep := splitRow(lines[i+1])
		if len(sep) == 0 {
			continue
		}
		isSep := true
		for _, c := range sep {
			if strings.Trim(c, "-: ") != "" || c == "" {
				isSep = false
			}
		}
		if !isSep {
			continue
		}
		var rows [][]string
		for j := i + 2; j < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j]), "|"); j++ {
			rows = append(rows, splitRow(lines[j]))
		}
		return rows, true
	}
	return nil, false
}

// blocked lists outside pages that answer an automated fetch with 403 while
// they open in a browser. Each is accepted at 403 only, never at another
// failing status. Keep this list short and give each entry its reason.
var blocked = map[string]string{
	// The Perplexity help centre refuses automated requests.
	"https://www.perplexity.ai/help-center/en/articles/2026102602-what-is-a-skill": "403",
}

func blockedToAutomation(url, status string) bool {
	want, ok := blocked[url]
	return ok && status == want
}
