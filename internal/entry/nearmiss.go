package entry

import (
	"fmt"
	"regexp"
	"strings"
)

// NearMisses returns the E1 problems for headings in md that are laid out
// like an entry heading but not in the template's form: their entries are
// not read at all, so they are reported. A line inside a closed fenced block
// that holds no entry heading is quoted, not a heading: an entry may show a
// malformed heading it is reporting. A fence that wraps entries (an exported
// ledger, an evidence file) is read like the rest of the text, and so is a
// fence that never closes, because it quotes nothing. Check runs it over the
// whole file; the ledger check also runs it over each comment on its own.
func NearMisses(md string) []string {
	var problems []string
	lines := strings.Split(md, "\n")
	quoted := quotedLines(lines)
	for i, line := range lines {
		if quoted[i] || headingRe.MatchString(line) {
			continue
		}
		if m := nearHeadingRe.FindStringSubmatch(line); m != nil && (strings.Contains(m[2], " · ") || nearRestRe.MatchString(m[2])) {
			problems = append(problems, fmt.Sprintf("line %d: E1: heading %q is not in the form `### TYPE · task ID · actor`, so its entry is not checked", i+1, strings.TrimSpace(line)))
		}
	}
	return problems
}

// isTemplateLine reports whether line is the protocol's template heading,
// whose TYPE is the word TYPE (`### TYPE · <task ID> · <actor>`): a
// placeholder, not an entry.
func isTemplateLine(line string) bool {
	m := candidateHeadingRe.FindStringSubmatch(line)
	// The task and the actor must be whole placeholders too (PX46-12,
	// PX46-15): `<task ID>`, and `<actor>` or `<product> (<model>)`. TYPE
	// with anything else is an unknown type, and reported.
	return m != nil && m[1] == "TYPE" && taskPlaceholderRe.MatchString(strings.TrimSpace(m[2])) && actorPlaceholderRe.MatchString(strings.TrimSpace(m[3]))
}

var (
	// A placeholder names something: an empty or blank pair is not one
	// (PX46-18).
	taskPlaceholderRe  = regexp.MustCompile(`^<[^<>]*[^<>\s][^<>]*>$`)
	actorPlaceholderRe = regexp.MustCompile(`^<[^<>]*[^<>\s][^<>]*>(?: \(<[^<>]*[^<>\s][^<>]*>\))?$`)
)
