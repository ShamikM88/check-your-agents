package entry

import "testing"

// Issue #22: a placeholder such as TBD is not a Base commit or a Head
// commit. Both fields must start with a commit ID (hexadecimal, 7 to 40
// characters); free text may follow it.

func TestEntry_E6_CommitIDForm(t *testing.T) {
	t.Run("a placeholder Base commit is reported", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e6-claim-placeholder-base-commit.md"}, Options{})
		if !hasRule(problems, "E6") {
			t.Fatalf("expected an E6 problem for a placeholder Base commit, got %v", problems)
		}
	})
	t.Run("a placeholder Head commit is reported", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e6-outcome-placeholder-head-commit.md"}, Options{})
		if !hasRule(problems, "E6") {
			t.Fatalf("expected an E6 problem for a placeholder Head commit, got %v", problems)
		}
	})
	t.Run("a short and a full commit ID pass, with trailing text", func(t *testing.T) {
		problems := problemsFor(t, []string{"valid", "commit-ids.md"}, Options{})
		if len(problems) != 0 {
			t.Fatalf("expected a short and a full commit ID to pass, got %v", problems)
		}
	})
}

// Issue #37: a commit ID written as code, in backticks, is still a commit ID.
func TestEntry_E6_CommitIDInBackticks(t *testing.T) {
	claim := func(base string) string {
		return "### CLAIM · example/app#12 · CL (example-model-1)\n\n" +
			"- **Entry ID:** CL-20261110T090000Z\n- **Task ID:** example/app#12\n- **Type:** CLAIM\n" +
			"- **Actor:** CL, model example-model-1 (self-declared)\n- **Scope:** fix the date parser\n" +
			"- **Base commit:** " + base + "\n"
	}
	for _, c := range []struct {
		name  string
		value string
		ok    bool
	}{
		{"a backticked 7-character ID", "`27fdef7`", true},
		{"a backticked 40-character ID", "`27fdef72b152f2bcfac293260ae5508a2d5e22e9`", true},
		{"a backticked ID with trailing text", "`27fdef7` (main at the time)", true},
		{"a plain ID still passes", "27fdef7", true},
		{"a backticked placeholder fails", "`TBD`", false},
		{"a backticked HEAD fails", "`HEAD`", false},
		{"a backticked 6-character run fails", "`27fdef`", false},
		{"a backticked 41-character run fails", "`27fdef72b152f2bcfac293260ae5508a2d5e22e9a`", false},
		{"two backticks fail", "``27fdef7``", false},
		{"an unclosed backtick fails", "`27fdef7", false},
		{"an unclosed backtick with trailing words fails", "`27fdef7 then words", false},
		{"a lone backtick fails", "`", false},
		{"a backtick in the middle fails", "27fd`ef7", false},
		{"a backticked non-hex run fails", "`27fdefg`", false},
		{"a backtick closed too late fails", "`27fdef7 (main)`", false},
		{"a plain ID with a backtick after it passes", "27fdef7`", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := hasRule(Check(claim(c.value), Options{}), "E6")
			if c.ok && got {
				t.Fatalf("%s should pass E6", c.value)
			}
			if !c.ok && !got {
				t.Fatalf("%s should fail E6", c.value)
			}
		})
	}
}
