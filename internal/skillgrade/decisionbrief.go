package skillgrade

import (
	"fmt"
	"regexp"
	"strings"
)

// decisionHeader is the decision-brief skill's output table (#75). The
// grading mode itself is built before the skill is published in 0.3; until
// then, a test keeps the draft skill's header and Options format gradable.
var decisionHeader = []string{"Decision ID", "Source", "Question", "Options", "Recommendation", "Reason", "Not verified"}

var (
	costRe         = regexp.MustCompile(`\(cost: (.*)\)$`)
	optionLetterRe = regexp.MustCompile(`^([A-Z]): `)
	// An option starts at "; " only when a letter and ": " follow, so a
	// semicolon inside a cost does not split it.
	optionBreakRe = regexp.MustCompile(`; [A-Z]: `)
)

// decisionOptions reads an Options cell: two to four options separated by
// "; ", lettered A, B, C, D in order, each ending in a non-empty
// "(cost: ...)". It returns the letters and every way the cell breaks the
// rule.
func decisionOptions(cell string) (letters []string, problems []string) {
	cell = strings.TrimSpace(cell)
	var parts []string
	if cell != "" {
		start := 0
		for _, at := range optionBreakRe.FindAllStringIndex(cell, -1) {
			parts = append(parts, cell[start:at[0]])
			start = at[0] + 2
		}
		parts = append(parts, cell[start:])
	}
	if n := len(parts); n < 2 || n > 4 {
		problems = append(problems, fmt.Sprintf("%d options, want two to four", n))
	}
	for i, part := range parts {
		part = strings.TrimSpace(part)
		want := string(rune('A' + i))
		l := optionLetterRe.FindStringSubmatch(part)
		switch {
		case l == nil:
			problems = append(problems, fmt.Sprintf("option %d has no letter", i+1))
		case l[1] != want:
			problems = append(problems, fmt.Sprintf("option %d is lettered %s, want %s", i+1, l[1], want))
		}
		if m := costRe.FindStringSubmatch(part); m == nil || strings.TrimSpace(m[1]) == "" {
			problems = append(problems, fmt.Sprintf("option %d has no cost", i+1))
		}
		if l != nil {
			letters = append(letters, l[1])
		}
	}
	return letters, problems
}

// decisionRecommendation checks a Recommendation cell: exactly one capital
// letter, and one of the decision's options.
func decisionRecommendation(cell string, letters []string) string {
	rec := strings.TrimSpace(cell)
	if len(rec) != 1 || rec[0] < 'A' || rec[0] > 'Z' {
		return fmt.Sprintf("the recommendation %q is not one letter", cell)
	}
	if !contains(letters, rec) {
		return fmt.Sprintf("recommends %s, which is not one of the options", rec)
	}
	return ""
}
