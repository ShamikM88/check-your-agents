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
