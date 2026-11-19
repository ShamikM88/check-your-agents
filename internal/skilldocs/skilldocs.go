// Package skilldocs checks that each skill's docs page lists the same
// commands, permission and allowed-tools list as its SKILL.md. A command is
// listed by a table row whose first cell is a code span; the permission is
// the line that starts with "Permission:"; the allowed-tools list is a code
// span that holds the front matter's allowed-tools value. All three are read
// outside fenced code blocks only. Every
// skills/<name>/SKILL.md needs a page at docs/skills/<name>.md, and every
// page there needs its skill.
package skilldocs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	commandRowRe = regexp.MustCompile("^\\|\\s*`([^`]+)`\\s*\\|")
	// codeSpanRe is one code span on a page.
	codeSpanRe = regexp.MustCompile("`([^`]+)`")
	// toolRe is one tool in an allowed-tools list: a Claude Code tool name
	// or an MCP tool name (mcp__server__tool), with or without an argument
	// in parentheses, such as `Bash(git log:*)` or a bare `Bash`.
	toolRe = `(?:Bash|Read|Write|Edit|MultiEdit|Glob|Grep|LS|WebFetch|WebSearch|NotebookRead|NotebookEdit|Task|TodoWrite|mcp__[A-Za-z0-9_-]+)(?:\([^()]*\))?`
	// toolListRe is a code span made only of tools, separated by commas or
	// spaces. Every such span is a tool list, with or without parentheses
	// (PX45-8, CG45-2); a span such as `CLAIM` is not one.
	toolListRe = regexp.MustCompile(`^` + toolRe + `(?:(?:,\s*|\s+)` + toolRe + `)*$`)
	// htmlCommentRe is an HTML comment, which a reader does not see.
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// collapse turns every run of whitespace into one space, as Markdown does
// inside a code span that wraps onto the next line.
func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// allowedTools reads the allowed-tools field of a SKILL.md's front matter as
// YAML. It returns the value, whether the field is there at all, and whether
// its value is one line of text; a list or a mapping is not.
func allowedTools(skill string) (value string, present, text bool) {
	t := strings.ReplaceAll(skill, "\r\n", "\n")
	if !strings.HasPrefix(t, "---\n") {
		return "", false, false
	}
	end := strings.Index(t[4:], "\n---")
	if end < 0 {
		return "", false, false
	}
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(t[4:4+end]), &fm); err != nil {
		return "", false, false
	}
	v, ok := fm["allowed-tools"]
	if !ok {
		return "", false, false
	}
	s, isText := v.(string)
	return collapse(s), true, isText
}

// codeSpans returns every code span a reader sees on a page, outside fences
// and outside HTML comments (PX45-9), with its whitespace collapsed. A span
// may wrap onto the next line, as in Markdown, so the lines are joined
// first.
func codeSpans(md string) []string {
	var out []string
	visible := htmlCommentRe.ReplaceAllString(strings.Join(pageLines(md), "\n"), "")
	for _, m := range codeSpanRe.FindAllStringSubmatch(visible, -1) {
		out = append(out, collapse(m[1]))
	}
	return out
}

// pageLines returns a page's lines outside fenced code blocks, so that an
// example inside a fence is never taken for the page's own table or
// Permission line. As in Markdown, a fence line is indented by at most three
// spaces: a fence opens with three or more backticks or tildes and closes with
// at least as many of the same character. A line indented further, or by a
// tab, is content, and so is a line of backticks followed by text containing
// a backtick, which is inline code.
func pageLines(md string) []string {
	var out []string
	var fence string
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if len(line)-len(strings.TrimLeft(line, " ")) > 3 || strings.HasPrefix(strings.TrimLeft(line, " "), "\t") {
			t = "" // too indented to be a fence line
		}
		if fence != "" {
			if t != "" && strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		for _, c := range []string{"`", "~"} {
			if strings.HasPrefix(t, c+c+c) {
				n := len(t) - len(strings.TrimLeft(t, c))
				// A backtick fence's info string may not contain a backtick;
				// such a line is inline code, not a fence.
				if c == "`" && strings.Contains(t[n:], "`") {
					continue
				}
				fence = strings.Repeat(c, n)
			}
		}
		if fence == "" {
			out = append(out, line)
		}
	}
	return out
}

// commands returns the commands a page lists, sorted and de-duplicated.
func commands(md string) []string {
	seen := map[string]bool{}
	var out []string
	for _, line := range pageLines(md) {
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
	for _, line := range pageLines(md) {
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
	switch want, present, text := allowedTools(skill); {
	case present && !text:
		p = append(p, fmt.Sprintf("%s: the allowed-tools field of SKILL.md is not one line of text, so it was not compared with the docs page", name))
	case present && want != "":
		// The page must show the value, and every other tool list it
		// shows must be the same list: a second, wider list would tell a
		// reader to allow more than the skill does.
		found := false
		for _, s := range codeSpans(docs) {
			switch {
			case s == want:
				found = true
			case toolListRe.MatchString(s):
				p = append(p, fmt.Sprintf("%s: allowed-tools differs: SKILL.md says `%s`, the docs page also shows `%s`", name, want, s))
			}
		}
		if !found {
			p = append(p, fmt.Sprintf("%s: the docs page does not show the allowed-tools list; SKILL.md says `%s`", name, want))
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
	// The other direction: a docs page whose skill is gone.
	pages, err := filepath.Glob(filepath.Join(root, "docs", "skills", "*.md"))
	if err != nil {
		return nil, err
	}
	for _, page := range pages {
		name := strings.TrimSuffix(filepath.Base(page), ".md")
		if _, err := os.Stat(filepath.Join(root, "skills", name, "SKILL.md")); err != nil {
			p = append(p, fmt.Sprintf("%s: the docs page docs/skills/%s.md has no skill at skills/%s/SKILL.md", name, name, name))
		}
	}
	sort.Strings(p)
	return p, nil
}
