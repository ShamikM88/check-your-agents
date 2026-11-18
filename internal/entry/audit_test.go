package entry

import (
	"strings"
	"testing"
)

// Rules added after the pre-release audit (#40, CL-12). Each case is an
// entry the check used to pass although Appendix A forbids it.

const claimA = `### CLAIM · example/app#12 · Claude Code (m1)

- **Entry ID:** CL-20261110T090000Z
- **Task ID:** example/app#12
- **Type:** CLAIM
- **Actor:** Claude Code, model m1 (self-declared)
- **Scope:** src/date.ts
- **Base commit:** a1b2c3d
`

const outcomeA = `### OUTCOME · example/app#12 · Claude Code (m1)

- **Entry ID:** CL-20261110T150000Z
- **Task ID:** example/app#12
- **Type:** OUTCOME
- **Actor:** Claude Code, model m1 (self-declared)
- **Head commit:** e4f5a6b
- **Result:** completed

**Assertions**

1. The test suite passes at e4f5a6b.
   - **Level:** reported
`

func wantProblem(t *testing.T, md, rule, phrase string) {
	t.Helper()
	problems := Check(md, Options{})
	for _, p := range problems {
		if strings.Contains(p, rule) && strings.Contains(p, phrase) {
			return
		}
	}
	t.Errorf("expected a %s problem containing %q, got %v", rule, phrase, problems)
}

func wantClean(t *testing.T, md string) {
	t.Helper()
	if problems := Check(md, Options{}); len(problems) != 0 {
		t.Errorf("expected no problem, got %v", problems)
	}
}

func TestEntry_BaselineIsClean(t *testing.T) {
	wantClean(t, claimA+"\n"+outcomeA)
}

func TestEntry_E2_DuplicateEntryID(t *testing.T) {
	wantProblem(t, claimA+"\n"+claimA, "E2", "more than one entry")
}

func TestEntry_E2_TimeThatDoesNotExist(t *testing.T) {
	md := strings.Replace(claimA, "CL-20261110T090000Z", "CL-20269999T999999Z", 1)
	wantProblem(t, md, "E2", "not a real date and time")
}

func TestEntry_E9_SupersedesMustNameAnEntryInTheFile(t *testing.T) {
	md := claimA + "- **Supersedes:** CX-20991231T000000Z\n"
	wantProblem(t, md, "E9", "Supersedes")
}

func TestEntry_E9_SupersedesExistingEntryPasses(t *testing.T) {
	second := strings.Replace(claimA, "CL-20261110T090000Z", "CL-20261110T100000Z", 1) + "- **Supersedes:** CL-20261110T090000Z\n"
	wantClean(t, claimA+"\n"+second)
}

func TestEntry_E9_AnEntryCannotCiteItself(t *testing.T) {
	md := claimA + "\n" + `### RELEASE · example/app#12 · Claude Code (m1)

- **Entry ID:** CL-20261110T100000Z
- **Task ID:** example/app#12
- **Type:** RELEASE
- **Actor:** Claude Code, model m1 (self-declared)
- **Cites:** CL-20261110T100000Z
- **Note:** giving way.
`
	wantProblem(t, md, "E9", "cites itself")
}

const checkOf = `### CHECK · example/app#12 · ACTOR

- **Entry ID:** CG-20261110T160000Z
- **Task ID:** example/app#12
- **Type:** CHECK
- **Actor:** ACTORFIELD
- **Cites:** CL-20261110T150000Z
- **Method:** inspected, **Verdict:** supported
`

func TestEntry_E7_AuthorCannotCheckItsOwnOutcome(t *testing.T) {
	own := strings.NewReplacer("ACTORFIELD", "Claude Code, model m1 (self-declared)", "ACTOR", "Claude Code (m1)", "CG-2026", "CL-2026").Replace(checkOf)
	own = strings.Replace(own, "CL-20261110T160000Z", "CL-20261110T160000Z", 1)
	wantProblem(t, claimA+"\n"+outcomeA+"\n"+own, "E7", "its own")
}

func TestEntry_E7_AnotherActorMayCheck(t *testing.T) {
	other := strings.NewReplacer("ACTORFIELD", "ChatGPT, model m3 (self-declared)", "ACTOR", "ChatGPT (m3)").Replace(checkOf)
	wantClean(t, claimA+"\n"+outcomeA+"\n"+other)
}

func TestEntry_E7_LevelInAnyLetterCase(t *testing.T) {
	wantClean(t, claimA+"\n"+strings.Replace(outcomeA, "**Level:** reported", "**Level:** Reported", 1))
	md := strings.Replace(outcomeA, "   - **Level:** reported", "   - **Level:** Evidenced\n   - **Evidence:** https://example.org/runs/1", 1)
	wantClean(t, claimA+"\n"+md)
	wantProblem(t, claimA+"\n"+strings.Replace(outcomeA, "**Level:** reported", "**Level:** Checked", 1), "E7", "checked by its own author")
}

func TestEntry_E6_DecisionNamesThePerson(t *testing.T) {
	md := claimA + "\n" + `### DECISION · example/app#12 · Claude Code (m1)

- **Entry ID:** CL-20261110T180000Z
- **Task ID:** example/app#12
- **Type:** DECISION
- **Actor:** Claude Code, model m1 (self-declared)
- **Cites:** CL-20261110T090000Z
- **Decision:** waive a finding
`
	wantProblem(t, md, "E6", "Person")
	withPerson := strings.Replace(md, "- **Decision:** waive a finding", "- **Decision:** waive a finding, **Person:** PM, **Posted by:** Claude Code", 1)
	wantClean(t, withPerson)
}

func TestEntry_E1_HeadingThatIsNearlyAnEntry(t *testing.T) {
	for name, heading := range map[string]string{
		"two hashes":  "## CLAIM · example/app#12 · Claude Code (m1)",
		"four hashes": "#### CLAIM · example/app#12 · Claude Code (m1)",
		"hyphens":     "### CLAIM - example/app#12 - Claude Code (m1)",
	} {
		md := strings.Replace(claimA, "### CLAIM · example/app#12 · Claude Code (m1)", heading, 1)
		problems := Check(md, Options{})
		found := false
		for _, p := range problems {
			if strings.Contains(p, "E1") && strings.Contains(p, "not in the form") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: expected an E1 problem for the heading %q, got %v", name, heading, problems)
		}
	}
}

func TestEntry_E1_ProseHeadingIsNotAnEntry(t *testing.T) {
	// A heading that merely starts with a word like "Check" or names a type
	// in a sentence is prose, not a malformed entry.
	wantClean(t, "## Check suite\n\ntext\n\n### Outcome of the review\n\ntext\n\n## CHECK entries and how to read them\n")
}

// Several entries inside one fenced block used to be read as one entry, so
// only the first was checked.
func TestEntry_EveryEntryInAFencedBlockIsChecked(t *testing.T) {
	bad := strings.Replace(outcomeA, "- **Head commit:** e4f5a6b", "- **Head commit:** none", 1)
	md := "~~~markdown\n" + claimA + "\n" + bad + "~~~\n"
	entries := Parse(md)
	if len(entries) != 2 {
		t.Fatalf("expected two entries inside the fence, got %d", len(entries))
	}
	wantProblem(t, md, "E6", "Head commit")
}

// PX46-2: an entry may quote a malformed heading inside a fenced block (a
// CORRECTION showing what was wrong, say). A quoted line is not a heading,
// so it is not an E1 problem.
func TestEntry_E1_QuotedHeadingInAFenceIsNotReported(t *testing.T) {
	md := strings.Replace(claimA, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Note:** the earlier heading was:\n\n```\n## CLAIM - example/app#12 - Claude Code (m1)\n```", 1)
	for _, p := range Check(md, Options{}) {
		if strings.Contains(p, "E1") {
			t.Errorf("a heading quoted inside a fence must not be an E1 problem, got %q", p)
		}
	}
}
