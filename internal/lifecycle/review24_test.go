package lifecycle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Tests added for the review findings on PR #24 (CG24-*, CL24-*). Each
// builds a variant of a shipped fixture in memory and states what the
// check must say about it.

func fixtureText(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func compareText(text string, exp *Expected) []string {
	return Compare(entry.Parse(text), exp)
}

func mustReplace(t *testing.T, s, old, repl string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("fixture does not contain %q", old)
	}
	return strings.Replace(s, old, repl, 1)
}

func hasProblem(problems []string, sub string) bool {
	return strings.Contains(strings.Join(problems, "\n"), sub)
}

func TestReview24_RotationMarker(t *testing.T) {
	ledger := fixtureText(t, "rotation.md")
	t.Run("a marker on a non-ledger task is reported (CL24-1)", func(t *testing.T) {
		exp := loadExpected(t, "rotation.expected.json")
		exp.Rotation.Marker = "CG-20261112T090500Z" // a STATUS on example/app#30
		exp.Rotation.Carried = nil
		problems := compareText(ledger, exp)
		if !hasProblem(problems, "ledger: task") {
			t.Fatalf("expected a problem saying the marker is not on a ledger: task, got %v", problems)
		}
	})
	t.Run("a marker that is not a STATUS is reported", func(t *testing.T) {
		exp := loadExpected(t, "rotation.expected.json")
		exp.Rotation.Marker = "CG-20261112T090000Z" // a CLAIM
		problems := compareText(ledger, exp)
		if !hasProblem(problems, "not a STATUS") {
			t.Fatalf("expected a not-a-STATUS problem, got %v", problems)
		}
	})
	t.Run("a carried claim with the wrong task is reported", func(t *testing.T) {
		exp := loadExpected(t, "rotation.expected.json")
		exp.Rotation.Carried[0].Task = "example/app#99"
		if problems := compareText(ledger, exp); !hasProblem(problems, "expected example/app#99") {
			t.Fatalf("expected a task mismatch problem, got %v", problems)
		}
	})
	t.Run("a carried claim that is not open at the marker is reported", func(t *testing.T) {
		exp := loadExpected(t, "rotation.expected.json")
		exp.Rotation.Carried[0].Claim = "CX-20261112T090100Z" // closed by its OUTCOME
		if problems := compareText(ledger, exp); !hasProblem(problems, "not open at the marker") {
			t.Fatalf("expected a not-open problem, got %v", problems)
		}
	})
	t.Run("a carry-over by another actor is reported (CL24-9)", func(t *testing.T) {
		text := mustReplace(t, ledger,
			"- **Actor:** CG, model example-model-3 (self-declared)\n- **Cites:** CG-20261112T090000Z\n- **Note:** carry-over",
			"- **Actor:** CX, model example-model-2 (self-declared)\n- **Cites:** CG-20261112T090000Z\n- **Note:** carry-over")
		exp := loadExpected(t, "rotation.expected.json")
		if problems := compareText(text, exp); !hasProblem(problems, "actor") {
			t.Fatalf("expected an actor problem, got %v", problems)
		}
	})
	t.Run("a later entry with a forged earlier Time does not change the marker state (CG24-3, CL24-6)", func(t *testing.T) {
		release := "\n### RELEASE · example/app#30 · CG (example-model-3)\n\n" +
			"- **Entry ID:** CG-20261112T093600Z\n- **Task ID:** example/app#30\n- **Type:** RELEASE\n" +
			"- **Actor:** CG, model example-model-3 (self-declared)\n- **Cites:** CG-20261112T090000Z\n" +
			"- **Note:** posted after the marker, but its exported Time says before it.\n" +
			"- **Source URI:** https://github.com/example/app/issues/31#issuecomment-207\n- **Time:** 2026-11-12T09:25:00Z\n"
		exp := loadExpected(t, "rotation.expected.json")
		exp.Claims["CG-20261112T090000Z"] = "released"
		for _, p := range compareText(ledger+release, exp) {
			if strings.Contains(p, "rotation:") {
				t.Fatalf("a post-marker entry must not change the state at the marker, got %q", p)
			}
		}
	})
}

func TestReview24_CheckVerdicts(t *testing.T) {
	ledger := fixtureText(t, "check-contradiction.md")
	bare := mustReplace(t, ledger, "**Verdict:** assertion 2 contradicted:", "**Verdict:** contradicted:")
	t.Run("a bare verdict is computed for the cited OUTCOME's assertions (CL24-2)", func(t *testing.T) {
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks = map[string]CheckExpectation{}
		problems := compareText(bare, exp)
		if !hasProblem(problems, "has verdicts but is not in the expected file") {
			t.Fatalf("a bare contradicted verdict must be computed, got %v", problems)
		}
	})
	t.Run("a bare verdict matches when stated for every assertion", func(t *testing.T) {
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks["CX-20261112T094000Z"] = CheckExpectation{
			Verdicts:  map[string]string{"PX-20261112T093000Z#1": "contradicted", "PX-20261112T093000Z#2": "contradicted"},
			Unchanged: []string{"PX-20261112T093000Z"},
		}
		if problems := compareText(bare, exp); len(problems) != 0 {
			t.Fatalf("expected the stated bare verdicts to match, got %v", problems)
		}
	})
	t.Run("a verdict in no recognised form is reported", func(t *testing.T) {
		odd := mustReplace(t, ledger, "**Verdict:** assertion 2 contradicted:", "**Verdict:** assertion 2 is contradicted:")
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks = map[string]CheckExpectation{}
		if problems := compareText(odd, exp); !hasProblem(problems, "recognised form") {
			t.Fatalf("expected a not-recognised problem, got %v", problems)
		}
	})
	t.Run("a malformed clause next to a valid one is reported (CG24-4)", func(t *testing.T) {
		mixed := mustReplace(t, ledger, "**Verdict:** assertion 2 contradicted:", "**Verdict:** assertion 1 supported; assertion 2 is contradicted:")
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks["CX-20261112T094000Z"] = CheckExpectation{
			Verdicts: map[string]string{"PX-20261112T093000Z#1": "supported"},
		}
		if problems := compareText(mixed, exp); !hasProblem(problems, "recognised form") {
			t.Fatalf("a malformed clause must not hide behind a valid one, got %v", problems)
		}
	})
	t.Run("a bare verdict followed by a malformed assertion clause is reported (CG24-4)", func(t *testing.T) {
		mixed := mustReplace(t, ledger, "**Verdict:** assertion 2 contradicted:", "**Verdict:** supported; assertion 2 is contradicted:")
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks = map[string]CheckExpectation{
			"CX-20261112T094000Z": {
				Verdicts: map[string]string{"PX-20261112T093000Z#1": "supported", "PX-20261112T093000Z#2": "supported"},
			},
		}
		if problems := compareText(mixed, exp); !hasProblem(problems, "recognised form") {
			t.Fatalf("a bare verdict must not hide a malformed assertion clause after it, got %v", problems)
		}
	})
	t.Run("two well-formed clauses are both computed", func(t *testing.T) {
		both := mustReplace(t, ledger, "**Verdict:** assertion 2 contradicted:", "**Verdict:** assertion 1 supported; assertion 2 contradicted:")
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks["CX-20261112T094000Z"] = CheckExpectation{
			Verdicts:  map[string]string{"PX-20261112T093000Z#1": "supported", "PX-20261112T093000Z#2": "contradicted"},
			Unchanged: []string{"PX-20261112T093000Z"},
		}
		if problems := compareText(both, exp); len(problems) != 0 {
			t.Fatalf("expected both clauses to match, got %v", problems)
		}
	})
	t.Run("a verdict injected through a Note is not computed", func(t *testing.T) {
		text := mustReplace(t, ledger, "- **Source URI:** https://github.com/example/app/issues/20#issuecomment-103",
			"- **Note:** assertion 1 contradicted, assertion 1 of PX-20261112T093000Z contradicted.\n- **Source URI:** https://github.com/example/app/issues/20#issuecomment-103")
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.Checks["CX-20261112T094000Z"] = CheckExpectation{
			Verdicts:  map[string]string{"PX-20261112T093000Z#2": "contradicted", "PX-20261112T093000Z#1": "contradicted"},
			Unchanged: []string{"PX-20261112T093000Z"},
		}
		if problems := compareText(text, exp); !hasProblem(problems, "expected but not computed") {
			t.Fatalf("a Note must not inject a verdict, got %v", problems)
		}
	})
	t.Run("an unchanged entry that is not contradicted is reported (CL24-8)", func(t *testing.T) {
		exp := loadExpected(t, "check-contradiction.expected.json")
		c := exp.Checks["CX-20261112T094000Z"]
		c.Unchanged = append(c.Unchanged, "CX-20261112T094000Z")
		exp.Checks["CX-20261112T094000Z"] = c
		if problems := compareText(ledger, exp); !hasProblem(problems, "does not contradict") {
			t.Fatalf("expected a does-not-contradict problem, got %v", problems)
		}
	})
	t.Run("levels computed but not stated are reported", func(t *testing.T) {
		exp := loadExpected(t, "check-contradiction.expected.json")
		exp.AssertionLevels = map[string]map[string]string{}
		if problems := compareText(ledger, exp); !hasProblem(problems, "computed but not in the expected file") {
			t.Fatalf("expected a levels problem, got %v", problems)
		}
	})
}

func TestReview24_ParseExpected(t *testing.T) {
	good := `{"format":2,"as_of":"2026-11-12T10:00:00Z","stale_interval":"24h","claims":{}}`
	if _, err := ParseExpected([]byte(good)); err != nil {
		t.Fatalf("a valid format 2 file must parse: %v", err)
	}
	t.Run("a misspelt format 2 section is reported (CL24-7)", func(t *testing.T) {
		bad := `{"format":2,"as_of":"2026-11-12T10:00:00Z","stale_interval":"24h","claims":{},"rotations":{}}`
		if _, err := ParseExpected([]byte(bad)); err == nil {
			t.Fatal("expected an error for an unknown field in a format 2 file")
		}
	})
	t.Run("a format 1 file keeps accepting extra fields", func(t *testing.T) {
		v1 := `{"format":1,"as_of":"2026-11-12T10:00:00Z","stale_interval":"24h","claims":{},"checks":{}}`
		if _, err := ParseExpected([]byte(v1)); err != nil {
			t.Fatalf("a format 1 file must parse as before: %v", err)
		}
	})
}
