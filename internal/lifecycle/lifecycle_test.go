package lifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

func loadLedger(t *testing.T) []entry.Entry {
	t.Helper()
	return loadLedgerNamed(t, "ledger.md")
}

func loadLedgerNamed(t *testing.T, name string) []entry.Entry {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle", name))
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	entries := entry.Parse(string(b))
	if len(entries) == 0 {
		t.Fatal("no entries parsed from the fixture ledger")
	}
	return entries
}

func loadExpected(t *testing.T, name string) *Expected {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle", name))
	if err != nil {
		t.Fatalf("read expected state: %v", err)
	}
	var exp Expected
	if err := json.Unmarshal(b, &exp); err != nil {
		t.Fatalf("unmarshal expected state: %v", err)
	}
	return &exp
}

func TestLifecycle_ClaimStates(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		if problems := Compare(loadLedger(t), loadExpected(t, "expected-ok.json")); len(problems) != 0 {
			t.Fatalf("expected the fixture ledger to match, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail on a wrong state", func(t *testing.T) {
		problems := Compare(loadLedger(t), loadExpected(t, "expected-wrong-state.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when a claim state is wrong")
		}
		if !strings.Contains(strings.Join(problems, "\n"), "CX-20261112T090100Z") {
			t.Errorf("expected the difference to name the wrong claim, got %v", problems)
		}
	})
}

func TestLifecycle_StaleResults(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		if problems := Compare(loadLedger(t), loadExpected(t, "expected-ok.json")); len(problems) != 0 {
			t.Fatalf("expected the fixture ledger to match, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail on a missing stale result", func(t *testing.T) {
		problems := Compare(loadLedger(t), loadExpected(t, "expected-missing-stale.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when a stale result is missing from the expected file")
		}
	})
}

func TestLifecycle_Decisions(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		if problems := Compare(loadLedger(t), loadExpected(t, "expected-ok.json")); len(problems) != 0 {
			t.Fatalf("expected the fixture ledger to match, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail on a wrong decision mapping", func(t *testing.T) {
		problems := Compare(loadLedger(t), loadExpected(t, "expected-wrong-decisions.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when a decision covers the wrong findings")
		}
	})
}

func TestLifecycle_FormatVersion(t *testing.T) {
	exp := loadExpected(t, "expected-ok.json")
	exp.Format = 2
	if problems := Compare(loadLedger(t), exp); len(problems) == 0 {
		t.Fatal("expected a difference when the expected-state format is not 1")
	}
}

func TestLifecycle_IgnoresEntriesAfterAsOf(t *testing.T) {
	// A takeover CLAIM posted after as_of must not supersede the claim it
	// names; the claim was stale at as_of and must be computed stale.
	problems := Compare(loadLedgerNamed(t, "takeover.md"), loadExpected(t, "takeover.expected.json"))
	if len(problems) != 0 {
		t.Fatalf("expected the state before the takeover to match, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_CarryForwardPerAssertion(t *testing.T) {
	// A CHECK whose verdict carries "assertion 1 of <ID>" forward carries
	// only that assertion; assertion 2 stays stale.
	problems := Compare(loadLedgerNamed(t, "carry-forward.md"), loadExpected(t, "carry-forward.expected.json"))
	if len(problems) != 0 {
		t.Fatalf("expected only the unnamed assertion to be stale, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_CarryForwardAllWhenUnnamed(t *testing.T) {
	// A CHECK whose verdict says "carried forward: <reason>" without naming
	// an assertion carries every assertion of the cited OUTCOME.
	problems := Compare(loadLedgerNamed(t, "carry-forward-all.md"), loadExpected(t, "carry-forward-all.expected.json"))
	if len(problems) != 0 {
		t.Fatalf("expected a carry-forward naming no assertion to carry them all, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_NotCarriedForward(t *testing.T) {
	// A CHECK that says the result was "not carried forward" must not
	// suppress the stale results.
	problems := Compare(loadLedgerNamed(t, "carry-forward-negative.md"), loadExpected(t, "carry-forward-negative.expected.json"))
	if len(problems) != 0 {
		t.Fatalf("expected both assertions to stay stale, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_CarryForwardOnlyFromVerdict(t *testing.T) {
	// A Note that quotes "**Verdict:** carried forward: ..." must not
	// carry a result forward; only the Method field's Verdict counts.
	problems := Compare(loadLedgerNamed(t, "carry-forward-note-injection.md"), loadExpected(t, "carry-forward-note-injection.expected.json"))
	if len(problems) != 0 {
		t.Fatalf("expected both assertions to stay stale despite the Note, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_MissingTimeFails(t *testing.T) {
	// A ledger entry without a Time must fail with a message that names it,
	// never default to fresh.
	problems := Compare(loadLedgerNamed(t, "missing-time.md"), loadExpected(t, "missing-time.expected.json"))
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "Time") {
		t.Fatalf("expected a problem naming the missing Time, got %v", problems)
	}
}

func TestLifecycle_InvalidAsOfFails(t *testing.T) {
	// An invalid as_of must fail with a clear message, not skip the stale
	// computation.
	exp := loadExpected(t, "expected-ok.json")
	exp.AsOf = "not-a-time"
	problems := Compare(loadLedger(t), exp)
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "as_of") {
		t.Fatalf("expected a problem naming the invalid as_of, got %v", problems)
	}
}
