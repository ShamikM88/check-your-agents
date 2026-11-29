package skillgrade

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestDecisionOptions(t *testing.T) {
	cases := []struct {
		name, cell  string
		letters     []string
		problemPart string // "" means no problem
	}{
		{"two with costs", "A: merge now (cost: the re-review is skipped); B: wait (cost: a day's delay)", []string{"A", "B"}, ""},
		{"four with costs", "A: a (cost: 1); B: b (cost: 2); C: c (cost: 3); D: d (cost: 4)", []string{"A", "B", "C", "D"}, ""},
		{"a semicolon inside a cost", "A: merge now (cost: the re-review is skipped; a day saved); B: wait (cost: a day)", []string{"A", "B"}, ""},
		{"an option without a cost", "A: merge now; B: wait (cost: a day)", nil, "option 1 has no cost"},
		{"an empty cost", "A: merge now (cost: ); B: wait (cost: a day)", nil, "option 1 has no cost"},
		{"one option", "A: merge now (cost: none)", nil, "1 option"},
		{"five options", "A: a (cost: 1); B: b (cost: 2); C: c (cost: 3); D: d (cost: 4); E: e (cost: 5)", nil, "5 options"},
		{"letters out of order", "A: a (cost: 1); C: c (cost: 3)", nil, "option 2 is lettered C, want B"},
		{"no letter", "merge now (cost: none); B: wait (cost: a day)", nil, "option 1 has no letter"},
		{"no letter and no cost", "merge now; B: wait (cost: a day)", nil, "option 1 has no cost"},
		{"empty cell", "", nil, "0 options"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			letters, problems := decisionOptions(c.cell)
			if c.problemPart == "" {
				if len(problems) != 0 {
					t.Fatalf("problems = %q, want none", problems)
				}
				if !reflect.DeepEqual(letters, c.letters) {
					t.Fatalf("letters = %v, want %v", letters, c.letters)
				}
				return
			}
			if !strings.Contains(strings.Join(problems, "\n"), c.problemPart) {
				t.Fatalf("problems = %q, want one containing %q", problems, c.problemPart)
			}
		})
	}
}

// An escaped pipe in a table row reaches decisionOptions as a plain pipe,
// after the table parser has split the row into cells.
func TestDecisionOptionsAfterTheTableParser(t *testing.T) {
	row := `| D1 | #12 | Keep it? | A: keep a \| b (cost: none); B: drop it (cost: lost reads) | A | simpler | none |`
	c := cells(row)
	if len(c) != len(decisionHeader) {
		t.Fatalf("cells = %d, want %d: %q", len(c), len(decisionHeader), c)
	}
	letters, problems := decisionOptions(c[3])
	if len(problems) != 0 || !reflect.DeepEqual(letters, []string{"A", "B"}) {
		t.Fatalf("decisionOptions(%q) = %v, %q", c[3], letters, problems)
	}
}

func TestDecisionRecommendation(t *testing.T) {
	letters := []string{"A", "B", "C"}
	for rec, want := range map[string]string{
		"B":      "",
		" C ":    "",
		"D":      "recommends D, which is not one of the options",
		"A or B": "is not one letter",
		"":       "is not one letter",
		"b":      "is not one letter",
	} {
		got := decisionRecommendation(rec, letters)
		if want == "" && got != "" || want != "" && !strings.Contains(got, want) {
			t.Errorf("decisionRecommendation(%q) = %q, want %q", rec, got, want)
		}
	}
}

// The draft skill's own text must stay gradable (#75): its output table
// header is the one the grader parses, and its Options example passes the
// cost rule.
func TestDecisionBriefSkillMatchesTheGrader(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "skills", "decision-brief", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	skill := strings.ReplaceAll(string(b), "\r\n", "\n")
	if _, _, ok := table(skill, decisionHeader); !ok {
		t.Fatalf("SKILL.md has no table with the header %q", strings.Join(decisionHeader, " | "))
	}
	m := regexp.MustCompile("for example `(A: [^`]+)`").FindStringSubmatch(skill)
	if m == nil {
		t.Fatal("SKILL.md gives no Options example of the form `A: ...`")
	}
	if _, problems := decisionOptions(m[1]); len(problems) != 0 {
		t.Fatalf("the Options example %q fails the grader: %q", m[1], problems)
	}
}
