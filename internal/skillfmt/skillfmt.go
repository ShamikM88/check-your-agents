// Package skillfmt checks that a skill directory meets the Agent Skills
// format: rules S1 to S10 and S14 are required, S13/S15/S16 are accepted
// fields, and recommendations (S11, S12, S17 to S20) are not failures.
//
// Decisions taken in the plan for #5, and their differences from the
// reference validator (skills-ref at commit 83021e2):
//
//   - D1: names are ASCII-only ("Lowercase letters, numbers, and hyphens
//     only", the specification's table). The validator also accepts Unicode
//     lowercase names, so a non-ASCII name is a known disagreement.
//   - D2: lengths count Unicode code points, as the validator's len() does.
//   - D3: the file must be named SKILL.md exactly; a lowercase skill.md
//     fails. The validator accepts the lowercase spelling.
//   - D4: an empty compatibility fails ("Must be 1-500 characters if
//     provided"). The validator passes it, so an empty compatibility is a
//     known disagreement and never appears in a cross-checked folder.
//
// C1 is this repository's own rule (#137), which the validator does not have:
// allowed-tools may not pre-approve gh api.
package skillfmt

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// allowedFields is the complete set of frontmatter fields the specification
// defines; any other field fails (S16), matching the validator.
var allowedFields = map[string]bool{
	"name": true, "description": true, "license": true,
	"compatibility": true, "metadata": true, "allowed-tools": true,
}

// CheckDir checks one skill directory and returns one problem string per
// violated rule, each prefixed with its rule ID (for example "S7:"). An empty
// slice means the skill passes.
func CheckDir(dir string) []string {
	var problems []string
	problem := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	// S1 (with D3): the directory contains a file named exactly SKILL.md.
	// The name is taken from the directory listing, not os.Stat, because
	// case-insensitive filesystems (NTFS, macOS default) resolve a lookup
	// for "SKILL.md" to a file stored as "skill.md". The listing reports
	// the stored case, so the check behaves the same everywhere.
	skillPath := filepath.Join(dir, "SKILL.md")
	hasSkillMd := false
	hasWrongCase := false
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if e.Name() == "SKILL.md" {
				hasSkillMd = true
			} else if strings.EqualFold(e.Name(), "skill.md") {
				hasWrongCase = true
			}
		}
	}
	if !hasSkillMd {
		if hasWrongCase {
			problem("S1: the file must be named SKILL.md; a lowercase skill.md was found (D3)")
		} else {
			problem("S1: no SKILL.md in %s", dir)
		}
		return problems
	}
	data, err := os.ReadFile(skillPath)
	if err != nil {
		problem("S1: reading SKILL.md: %v", err)
		return problems
	}
	text := string(data)

	// S2: YAML frontmatter, opened and closed with ---, that parses as a
	// mapping.
	if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "---\r\n") {
		problem("S2: SKILL.md must start with a --- frontmatter block")
		return problems
	}
	body := text[strings.Index(text, "\n")+1:]
	closeIdx := -1
	for i, line := range strings.Split(body, "\n") {
		if strings.TrimRight(line, "\r") == "---" {
			closeIdx = i
			break
		}
	}
	if closeIdx < 0 {
		problem("S2: the frontmatter block is not closed with a second ---")
		return problems
	}
	frontmatter := strings.Join(strings.Split(body, "\n")[:closeIdx], "\n")
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(frontmatter), &fm); err != nil || fm == nil {
		problem("S2: the frontmatter does not parse as a YAML mapping")
		return problems
	}

	str := func(key string) (string, bool) {
		v, ok := fm[key]
		if !ok {
			return "", false
		}
		s, isString := v.(string)
		return s, isString
	}

	// S16: only the six specification fields are allowed.
	for key := range fm {
		if !allowedFields[key] {
			problem("S16: unknown frontmatter field %q", key)
		}
	}

	// S3 to S8: the name.
	name, _ := str("name")
	if name == "" {
		problem("S3: name is required")
	} else {
		if strings.ToLower(name) != name {
			problem("S3: name %q must be lowercase", name)
		}
		if n := utf8.RuneCountInString(name); n > 64 {
			problem("S4: name is %d characters, the maximum is 64", n)
		}
		for _, r := range name {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				problem("S5: name %q may only contain lowercase ASCII letters, numbers and hyphens (D1: ASCII only)", name)
				break
			}
		}
		if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
			problem("S6: name %q must not start or end with a hyphen", name)
		}
		if strings.Contains(name, "--") {
			problem("S7: name %q must not contain consecutive hyphens", name)
		}
		if base := filepath.Base(filepath.Clean(dir)); name != base {
			problem("S8: name %q does not match the directory name %q", name, base)
		}
	}

	// S9, S10: the description.
	if desc, ok := str("description"); !ok || strings.TrimSpace(desc) == "" {
		problem("S9: description is required")
	} else if n := utf8.RuneCountInString(desc); n > 1024 {
		problem("S10: description is %d characters, the maximum is 1024", n)
	}

	// S13: a non-empty license is accepted.
	if lic, ok := str("license"); ok && strings.TrimSpace(lic) == "" {
		problem("S13: license, when present, must be non-empty")
	}

	// S14: compatibility must be 1 to 500 characters if provided.
	if comp, ok := fm["compatibility"]; ok {
		s, isString := comp.(string)
		switch {
		case !isString:
			problem("S14: compatibility must be a string")
		case utf8.RuneCountInString(s) == 0:
			problem("S14: compatibility, when provided, must be 1 to 500 characters (D4: an empty value fails)")
		case utf8.RuneCountInString(s) > 500:
			problem("S14: compatibility is %d characters, the maximum is 500", utf8.RuneCountInString(s))
		}
	}

	// S15: metadata is a map of string keys to string values.
	if meta, ok := fm["metadata"]; ok {
		m, isMap := meta.(map[string]any)
		if !isMap {
			problem("S15: metadata must be a mapping of string keys to string values")
		} else {
			for k, v := range m {
				if _, isString := v.(string); !isString {
					problem("S15: metadata value for %q must be a string", k)
				}
			}
		}
	}

	// S16: allowed-tools is a space-separated string.
	if at, ok := fm["allowed-tools"]; ok {
		if _, isString := at.(string); !isString {
			problem("S16: allowed-tools must be a space-separated string")
		} else if tool := preapprovesGhAPI(at.(string)); tool != "" {
			// C1 is this repository's own rule, not the specification's.
			problem("C1: allowed-tools pre-approves gh api through %s, and an allow-list cannot limit gh api to reads", tool)
		}
	}

	return problems
}

// bashToolRe matches a Bash entry of an allowed-tools value, with the command
// pattern in its brackets when it has one.
var bashToolRe = regexp.MustCompile(`\bBash\b(?:\(([^)]*)\))?`)

// ghAPIRe finds a gh api call anywhere in a command, whether gh is named
// bare, by its path, as gh.exe or after a wrapper. Its last group is what
// follows, which is empty for the bare command.
var ghAPIRe = regexp.MustCompile(`(?:^|[\s/])gh(?:\.exe)?\s+api(?:$|\s+(.*))`)

// ghCutRe matches a prefix that stops at gh, or part of the way into "api".
var ghCutRe = regexp.MustCompile(`(?:^|[\s/])gh(?:\.exe)?(?:\s+ap?)?$`)

// wrapperRe matches a prefix that starts with a program whose work is to run
// another command. What follows it is not read: options, their values and the
// command itself cannot be told apart safely, so any wildcard is refused.
var wrapperRe = regexp.MustCompile(`^(?:\w+=\S*\s+)*(?:\S*/)?(?:env|command|exec|eval|sudo|xargs|nohup|nice|time|timeout)(?:\.exe)?(?:\s|$)`)

// interpreterRe matches a prefix that starts with a shell or a language and
// does not go on to name a script file.
var interpreterRe = regexp.MustCompile(`^(?:\w+=\S*\s+)*(?:\S*/)?(?:bash|sh|zsh|cmd|powershell|pwsh|python[\d.]*|py|node|deno|bun|perl|ruby|php)(?:\.exe)?(?:\s+[-/]|$)`)

// preapprovesGhAPI returns the first Bash entry of an allowed-tools value that
// lets a gh api call run without asking, or "" when none does (#137). A
// pattern with a wildcard allows every command that starts with the text
// before it, so one that stops short of "gh api" covers it too. It knows the
// forms above and cannot know every program that starts another, so a test
// also holds this repository's own skills to a list of commands.
func preapprovesGhAPI(tools string) string {
	for _, m := range bashToolRe.FindAllStringSubmatch(tools, -1) {
		pattern := strings.ToLower(strings.Join(strings.Fields(m[1]), " "))
		pattern = strings.NewReplacer(`"`, "", "'", "", `\`, "/").Replace(pattern)
		prefix, _, wild := strings.Cut(pattern, "*")
		prefix = strings.TrimSpace(strings.TrimSuffix(prefix, ":"))
		if prefix == "" {
			return m[0]
		}
		if call := ghAPIRe.FindStringSubmatch(prefix); call != nil && (wild || call[1] != "") {
			return m[0]
		}
		if !wild {
			continue
		}
		// A single word cut short, such as "g*" or "/usr/bin/*".
		word := prefix[strings.LastIndex(prefix, "/")+1:]
		short := !strings.Contains(prefix, " ") && strings.HasPrefix("gh", word)
		if short || ghCutRe.MatchString(prefix) || wrapperRe.MatchString(prefix) || interpreterRe.MatchString(prefix) {
			return m[0]
		}
	}
	return ""
}
