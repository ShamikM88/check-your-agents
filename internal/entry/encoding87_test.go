package entry

import (
	"strings"
	"testing"
)

// #87: Windows PowerShell 5.1 sends text to gh as ASCII by default, so every
// middle dot in a heading reaches GitHub as "?". Such a heading used to be
// skipped without a word; it is now an E1 problem that names the likely
// encoding cause.
func TestEntry_E1_QuestionMarkHeadingNamesTheEncoding(t *testing.T) {
	for name, heading := range map[string]string{
		"both separators":    "### CLAIM ? example/app#12 ? Claude Code (m1)",
		"no spaces around":   "### CLAIM ?example/app#12? Claude Code (m1)",
		"an OUTCOME heading": "### OUTCOME ? example/app#12 ? Claude Code (m1)",
		"two hashes as well": "## CLAIM ? example/app#12 ? Claude Code (m1)",
	} {
		md := strings.Replace(claimA, "### CLAIM · example/app#12 · Claude Code (m1)", heading, 1)
		p := NearMisses(md)
		if len(p) != 1 {
			t.Errorf("%s: NearMisses = %q, want exactly one problem", name, p)
			continue
		}
		for _, want := range []string{"E1", "`?`", "not UTF-8", "Windows PowerShell 5.1"} {
			if !strings.Contains(p[0], want) {
				t.Errorf("%s: problem %q does not mention %q", name, p[0], want)
			}
		}
	}
}

// The new check flags only a heading whose separators were replaced: a valid
// heading, and a valid one with a question mark inside its actor or task, are
// not reported.
func TestEntry_E1_QuestionMarkInsideAValidHeadingIsFine(t *testing.T) {
	for name, heading := range map[string]string{
		"valid":               "### CLAIM · example/app#12 · Claude Code (m1)",
		"? in the actor name": "### CLAIM · example/app#12 · Who? (m1)",
	} {
		md := strings.Replace(claimA, "### CLAIM · example/app#12 · Claude Code (m1)", heading, 1)
		if p := NearMisses(md); len(p) != 0 {
			t.Errorf("%s: NearMisses = %q, want none", name, p)
		}
	}
	// Prose that mentions a type and asks a question is not a heading of an entry.
	for _, prose := range []string{
		"## CLAIM? What is a claim?\n\ntext\n",
		"## CLAIM? What is a claim? Please explain\n\ntext\n",
		"### STATUS? Is it done? Not yet\n",
		"## CLAIM? What? Explain\n",
		"### OUTCOME? Done? Yes\n",
	} {
		if p := NearMisses(prose); len(p) != 0 {
			t.Errorf("prose question %q: NearMisses = %q, want none", prose, p)
		}
	}
}

// The existing near-miss message is unchanged for the cases it already covered.
func TestEntry_E1_HyphenNearMissKeepsItsMessage(t *testing.T) {
	md := strings.Replace(claimA, "### CLAIM · example/app#12 · Claude Code (m1)", "### CLAIM - example/app#12 - Claude Code (m1)", 1)
	p := NearMisses(md)
	if len(p) != 1 || !strings.Contains(p[0], "is not in the form") || strings.Contains(p[0], "UTF-8") {
		t.Fatalf("NearMisses = %q, want the existing message only", p)
	}
}

// The whole check reports the fixture: a CLAIM posted from Windows
// PowerShell 5.1, synthetic, shaped like the #86 Codex runs.
func TestEntry_E1_QuestionMarkHeadingFixture(t *testing.T) {
	problems := problemsFor(t, []string{"invalid", "e1-question-mark-heading.md"}, Options{})
	if !hasRule(problems, "E1") || !strings.Contains(strings.Join(problems, "\n"), "not UTF-8") {
		t.Fatalf("expected an E1 problem naming the encoding, got %v", problems)
	}
}
