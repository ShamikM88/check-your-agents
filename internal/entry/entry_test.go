package entry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testdataDir = "testdata-entry"

// fixture reads a fixture from the repository's testdata/entry directory.
func fixture(t *testing.T, parts ...string) string {
	t.Helper()
	parts = append([]string{"..", "..", "testdata", "entry"}, parts...)
	b, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return string(b)
}

func problemsFor(t *testing.T, parts []string, opt Options) []string {
	t.Helper()
	return Check(fixture(t, parts...), opt)
}

// hasRule reports whether any problem carries the given rule ID.
func hasRule(problems []string, rule string) bool {
	for _, p := range problems {
		if strings.Contains(p, rule+":") {
			return true
		}
	}
	return false
}

func TestEntry_ValidAllTypes(t *testing.T) {
	problems := problemsFor(t, []string{"valid", "all-types.md"}, Options{})
	if len(problems) != 0 {
		t.Fatalf("expected the full synthetic story to pass, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestEntry_ParseCount(t *testing.T) {
	entries := Parse(fixture(t, "valid", "all-types.md"))
	if len(entries) != 8 {
		t.Fatalf("expected 8 entries (CLAIM, CLAIM, RELEASE, STATUS, OUTCOME, CHECK, CORRECTION, DECISION), got %d", len(entries))
	}
	wantTypes := []string{"CLAIM", "CLAIM", "RELEASE", "STATUS", "OUTCOME", "CHECK", "CORRECTION", "DECISION"}
	for i, want := range wantTypes {
		if entries[i].Type != want {
			t.Errorf("entry %d: type = %q, want %q", i, entries[i].Type, want)
		}
	}
}

func TestEntry_E2_EntryIDForm(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		if problems := problemsFor(t, []string{"valid", "all-types.md"}, Options{}); hasRule(problems, "E2") {
			t.Errorf("unexpected E2 problem: %v", problems)
		}
	})
	t.Run("fail", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e2-bad-entry-id.md"}, Options{})
		if !hasRule(problems, "E2") {
			t.Errorf("expected an E2 problem for a malformed entry ID, got %v", problems)
		}
	})
}

func TestEntry_E3_TaskIDForm(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		if problems := problemsFor(t, []string{"valid", "ledger-task-id.md"}, Options{}); len(problems) != 0 {
			t.Errorf("expected a ledger: task ID to pass, got %v", problems)
		}
	})
	t.Run("fail", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e3-bad-task-id.md"}, Options{})
		if !hasRule(problems, "E3") {
			t.Errorf("expected an E3 problem for a malformed task ID, got %v", problems)
		}
	})
}

func TestEntry_E4_HeadingAndType(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		if problems := problemsFor(t, []string{"valid", "all-types.md"}, Options{}); hasRule(problems, "E4") {
			t.Errorf("unexpected E4 problem: %v", problems)
		}
	})
	t.Run("fail", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e4-type-mismatch.md"}, Options{})
		if !hasRule(problems, "E4") {
			t.Errorf("expected an E4 problem when the heading and the Type field disagree, got %v", problems)
		}
	})
}

func TestEntry_E5_CommonRequiredFields(t *testing.T) {
	t.Run("missing actor", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e5-missing-actor.md"}, Options{})
		if !hasRule(problems, "E5") {
			t.Errorf("expected an E5 problem for a missing Actor, got %v", problems)
		}
	})
	t.Run("missing task id", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e5-missing-task-id.md"}, Options{})
		if !hasRule(problems, "E5") {
			t.Errorf("expected an E5 problem for a missing Task ID, got %v", problems)
		}
	})
}

func TestEntry_E6_RequiredFieldsPerType(t *testing.T) {
	cases := []struct {
		name   string
		file   string
	}{
		{"claim missing scope", "e6-claim-missing-scope.md"},
		{"claim missing base commit", "e6-claim-missing-base-commit.md"},
		{"outcome missing head commit", "e6-outcome-missing-head-commit.md"},
		{"outcome missing result", "e6-outcome-missing-result.md"},
		{"outcome bad result", "e6-outcome-bad-result.md"},
		{"outcome no assertions", "e6-outcome-no-assertions.md"},
		{"release missing cites", "e6-release-missing-cites.md"},
		{"check missing method", "e6-check-missing-method.md"},
		{"check bad method", "e6-check-bad-method.md"},
		{"decision missing value", "e6-decision-missing-value.md"},
		{"decision bad value", "e6-decision-bad-value.md"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := problemsFor(t, []string{"invalid", tc.file}, Options{})
			if !hasRule(problems, "E6") {
				t.Errorf("expected an E6 problem, got %v", problems)
			}
		})
	}
}

func TestEntry_E7_Assertions(t *testing.T) {
	cases := []struct {
		name string
		file string
	}{
		{"author marks checked", "e7-level-checked.md"},
		{"unknown level", "e7-bad-level.md"},
		{"missing level", "e7-missing-level.md"},
		{"evidenced without evidence", "e7-evidenced-no-evidence.md"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := problemsFor(t, []string{"invalid", tc.file}, Options{})
			if !hasRule(problems, "E7") {
				t.Errorf("expected an E7 problem, got %v", problems)
			}
		})
	}
	t.Run("reported without evidence passes", func(t *testing.T) {
		if problems := problemsFor(t, []string{"valid", "all-types.md"}, Options{}); hasRule(problems, "E7") {
			t.Errorf("unexpected E7 problem: %v", problems)
		}
	})
}

func TestEntry_E8_ExportedCopies(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		problems := problemsFor(t, []string{"valid", "exported.md"}, Options{Exported: true})
		if len(problems) != 0 {
			t.Errorf("expected an exported entry with Source URI and Time to pass, got %v", problems)
		}
	})
	t.Run("fail without time", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e8-exported-missing-time.md"}, Options{Exported: true})
		if !hasRule(problems, "E8") {
			t.Errorf("expected an E8 problem for a missing Time in exported mode, got %v", problems)
		}
	})
	t.Run("posted comment needs neither", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e8-exported-missing-time.md"}, Options{})
		if hasRule(problems, "E8") {
			t.Errorf("a posted comment does not carry Source URI or Time, got %v", problems)
		}
	})
}

func TestEntry_E9_Citations(t *testing.T) {
	t.Run("fail on unknown cite", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e9-unknown-cite.md"}, Options{})
		if !hasRule(problems, "E9") {
			t.Errorf("expected an E9 problem for a cite that is not in the file, got %v", problems)
		}
	})
	t.Run("pass with allow-external-cites", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e9-unknown-cite.md"}, Options{AllowExternalCites: true})
		if hasRule(problems, "E9") {
			t.Errorf("expected --allow-external-cites to accept the cite, got %v", problems)
		}
	})
}
