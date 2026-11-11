// Package skilldocs checks that each skill's docs page lists the same
// commands and permission as its SKILL.md. A command is listed by a table row
// whose first cell is a code span; the permission is the line that starts
// with "Permission:". Every skills/<name>/SKILL.md needs a page at
// docs/skills/<name>.md.
package skilldocs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var commandRowRe = regexp.MustCompile("^\\|\\s*`([^`]+)`\\s*\\|")

// commands returns the commands a page lists, sorted and de-duplicated.
func commands(md string) []string {
	seen := map[string]bool{}
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if m := commandRowRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	sort.Strings(out)
	return out
}

// permission returns the page's "Permission:" line, trimmed, or "".
func permission(md string) string {
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if l := strings.TrimSpace(line); strings.HasPrefix(l, "Permission:") {
			return l
		}
	}
	return ""
}

// Compare returns every difference between a skill's SKILL.md and its docs
// page, sorted. name labels the problems.
func Compare(skill, docs, name string) []string {
	var p []string
	sc, dc := commands(skill), commands(docs)
	in := func(list []string, s string) bool {
		i := sort.SearchStrings(list, s)
		return i < len(list) && list[i] == s
	}
	for _, c := range sc {
		if !in(dc, c) {
			p = append(p, fmt.Sprintf("%s: the docs page does not list the command `%s` that SKILL.md lists", name, c))
		}
	}
	for _, c := range dc {
		if !in(sc, c) {
			p = append(p, fmt.Sprintf("%s: the docs page lists the command `%s`, which SKILL.md does not", name, c))
		}
	}
	sp, dp := permission(skill), permission(docs)
	switch {
	case sp != "" && dp == "":
		p = append(p, fmt.Sprintf("%s: the docs page has no Permission line; SKILL.md says %q", name, sp))
	case sp != dp:
		p = append(p, fmt.Sprintf("%s: Permission differs: SKILL.md says %q, the docs page says %q", name, sp, dp))
	}
	sort.Strings(p)
	return p
}

// CheckRepo checks every skills/<name>/SKILL.md under root against
// docs/skills/<name>.md. It returns nil, nil when root has no skills/.
func CheckRepo(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "skills"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p := []string{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		skill, err := os.ReadFile(filepath.Join(root, "skills", name, "SKILL.md"))
		if err != nil {
			continue // the skills check reports a missing SKILL.md
		}
		docsPath := "docs/skills/" + name + ".md"
		docs, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(docsPath)))
		if err != nil {
			p = append(p, fmt.Sprintf("%s: no docs page at %s", name, docsPath))
			continue
		}
		p = append(p, Compare(string(skill), string(docs), name)...)
	}
	sort.Strings(p)
	return p, nil
}
