// Package agentprompt checks the agent-prompt skill's own files (#95): the
// placeholders its two reference files use, guardrails.md and
// review-block.md, must be exactly the ones its SKILL.md Placeholders table
// defines, so that a built prompt never keeps an unfilled {PLACEHOLDER}.
package agentprompt

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	placeholderRe = regexp.MustCompile(`\{([A-Z][A-Z0-9_]*)\}`)
	rowRe         = regexp.MustCompile(`^\|\s*\{([A-Z][A-Z0-9_]*)\}\s*\|`)
)

// Used returns the distinct placeholder names in text, sorted.
func Used(text string) []string {
	seen := map[string]bool{}
	for _, m := range placeholderRe.FindAllStringSubmatch(text, -1) {
		seen[m[1]] = true
	}
	return sorted(seen)
}

// Defined returns the placeholder names in the first column of the table
// under the "## Placeholders" heading of skill, sorted. It is an error when
// the section is missing.
func Defined(skill string) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(skill, "\r\n", "\n"), "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## Placeholders" {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return nil, errors.New(`SKILL.md has no "## Placeholders" section`)
	}
	seen := map[string]bool{}
	for _, l := range lines[start:] {
		if strings.HasPrefix(l, "## ") {
			break
		}
		if m := rowRe.FindStringSubmatch(l); m != nil {
			seen[m[1]] = true
		}
	}
	return sorted(seen), nil
}

// Compare lists each placeholder used but not defined, then each defined
// but not used.
func Compare(used, defined []string) []string {
	var p []string
	for _, u := range used {
		if !contains(defined, u) {
			p = append(p, fmt.Sprintf("{%s} is used in the reference files but not defined in the Placeholders table", u))
		}
	}
	for _, d := range defined {
		if !contains(used, d) {
			p = append(p, fmt.Sprintf("{%s} is defined in the Placeholders table but not used in the reference files", d))
		}
	}
	return p
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
