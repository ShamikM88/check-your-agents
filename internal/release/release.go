// Package release holds the release checks for the public repository (R6,
// #10): the README's opening, the LICENSE, and the committed outside-link
// report. None of them uses the network; the report is a dated observation
// that `cya-check outside-links` writes, and this check reads it.
package release

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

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
	dateRe   = regexp.MustCompile(`(?m)^Date: [0-9]{4}-[0-9]{2}-[0-9]{2}\s*$`)
	rowRe    = regexp.MustCompile(`(?m)^\| (https?://\S+) \| ([^|]*?) \|`)
	statusOK = regexp.MustCompile(`^[23][0-9]{2}$`)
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
	if i >= len(lines) || !strings.HasPrefix(lines[i], definition) {
		p = append(p, "README.md: the first paragraph must start with the definition sentence "+definition)
	}
	for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
		i++ // the rest of the first paragraph
	}
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) || strings.TrimSpace(lines[i]) != tagline {
		p = append(p, "README.md: the line after the first paragraph must be the tagline "+tagline)
	}
	if !strings.Contains(text, "](docs/security.md)") {
		p = append(p, "README.md: must link docs/security.md")
	}
	return p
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
	if !dateRe.MatchString(text) {
		p = append(p, ReportPath+": the report is not dated (a line `Date: YYYY-MM-DD`)")
	}
	status := map[string]string{}
	for _, m := range rowRe.FindAllStringSubmatch(text, -1) {
		status[m[1]] = strings.TrimSpace(m[2])
	}
	for _, u := range outsidelinks.Collect(markdown(root)) {
		s, ok := status[u]
		switch {
		case !ok:
			p = append(p, ReportPath+": "+u+" is linked from the pages but is not in the report")
		case !statusOK.MatchString(s):
			p = append(p, ReportPath+": "+u+" is dead in the report (status "+s+")")
		}
	}
	return p
}
