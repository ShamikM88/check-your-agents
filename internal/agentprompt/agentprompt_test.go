package agentprompt

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUsedFindsEveryPlaceholderOnce(t *testing.T) {
	text := "Do not edit {PROTECTED_FILES}. Post on {LEDGER_ISSUE}, headed {PRODUCT}; again {PRODUCT}. Not {lower} or {Mixed} or { SPACED }."
	got := Used(text)
	want := []string{"LEDGER_ISSUE", "PRODUCT", "PROTECTED_FILES"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Used = %v, want %v", got, want)
	}
}

func TestDefinedReadsOnlyThePlaceholderTable(t *testing.T) {
	skill := "Mentions {NOT_A_ROW} in prose.\n\n## Placeholders\n\n| Placeholder | Value |\n|---|---|\n| {PRODUCT} | the product |\n| {PREFIX} | the prefix |\n\n## The output\n\n| {LATER} | not in the table |\n"
	got, err := Defined(skill)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"PREFIX", "PRODUCT"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Defined = %v, want %v", got, want)
	}
}

func TestDefinedIgnoresFencedExamples(t *testing.T) {
	skill := "## Placeholders\n\n```\n| {FENCED} | an example |\n## Not a heading\n```\n\n| Placeholder | Value |\n|---|---|\n| {PRODUCT} | the product |\n"
	got, err := Defined(skill)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"PRODUCT"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Defined = %v, want %v", got, want)
	}
}

func TestDefinedFailsWithoutAPlaceholderTable(t *testing.T) {
	if _, err := Defined("# A skill\n\nNo table here.\n"); err == nil {
		t.Fatal("Defined: want an error when there is no Placeholders section")
	}
}

func TestCompareReportsBothDirections(t *testing.T) {
	got := Compare([]string{"PRODUCT", "PREFIX"}, []string{"PRODUCT", "LEDGER_ISSUE"})
	want := []string{
		"{PREFIX} is used in the reference files but not defined in the Placeholders table",
		"{LEDGER_ISSUE} is defined in the Placeholders table but not used in the reference files",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Compare = %q, want %q", got, want)
	}
	if p := Compare([]string{"A"}, []string{"A"}); len(p) != 0 {
		t.Fatalf("Compare of equal sets = %q, want none", p)
	}
}

// The published skill: every placeholder its two reference files use is in
// its Placeholders table, and the table defines nothing they do not use (#95).
func TestAgentPromptSkillPlaceholdersMatch(t *testing.T) {
	dir := filepath.Join("..", "..", "skills", "agent-prompt")
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	used := Used(read("guardrails.md") + "\n" + read("review-block.md"))
	defined, err := Defined(read("SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(used) == 0 {
		t.Fatal("no placeholders found in guardrails.md or review-block.md")
	}
	for _, p := range Compare(used, defined) {
		t.Error(p)
	}
}
