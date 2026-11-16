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
	// Formats 1 and 2 are accepted; anything else is rejected with a
	// message that names the value found and the two accepted formats.
	exp := loadExpected(t, "expected-ok.json")
	exp.Format = 3
	problems := Compare(loadLedger(t), exp)
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "want 1 or 2") {
		t.Fatalf("expected a clear rejection of format 3, got %v", problems)
	}
}

func TestLifecycle_Format2Accepted(t *testing.T) {
	// A format 2 file whose format 1 fields are right must pass, with
	// the format 2 sections also matching.
	problems := Compare(loadLedger(t), loadExpected(t, "expected-v2-ok.json"))
	if len(problems) != 0 {
		t.Fatalf("expected the format 2 fixture to match, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_Format1StillValid(t *testing.T) {
	// A format 1 file behaves exactly as before, with the format 2
	// fields absent.
	if problems := Compare(loadLedger(t), loadExpected(t, "expected-ok.json")); len(problems) != 0 {
		t.Fatalf("expected the format 1 fixture to keep matching, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLifecycle_AssertionLevels(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		// The OUTCOME mixes evidence: assertion 1 is evidenced and
		// assertion 2 only reported, and each keeps its own level.
		if problems := Compare(loadLedger(t), loadExpected(t, "expected-v2-ok.json")); len(problems) != 0 {
			t.Fatalf("expected the mixed-evidence levels to match, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail on a wrong level", func(t *testing.T) {
		problems := Compare(loadLedger(t), loadExpected(t, "levels-wrong.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when an assertion level is wrong")
		}
		joined := strings.Join(problems, "\n")
		if !strings.Contains(joined, "CL-20261112T095000Z") || !strings.Contains(joined, "evidenced") {
			t.Errorf("expected the difference to name the OUTCOME and a level, got %v", problems)
		}
	})
}

func TestLifecycle_CheckVerdicts(t *testing.T) {
	entries := loadLedgerNamed(t, "check-contradiction.md")
	t.Run("pass", func(t *testing.T) {
		// The CHECK contradicts assertion 2 and lists the contradicted
		// OUTCOME as unchanged.
		if problems := Compare(entries, loadExpected(t, "check-contradiction.expected.json")); len(problems) != 0 {
			t.Fatalf("expected the contradiction fixture to match, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail on a wrong verdict", func(t *testing.T) {
		problems := Compare(entries, loadExpected(t, "check-contradiction-wrong-verdict.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when a verdict is wrong")
		}
		if !strings.Contains(strings.Join(problems, "\n"), "PX-20261112T093000Z#2") {
			t.Errorf("expected the difference to name the assertion, got %v", problems)
		}
	})
	t.Run("fail when the contradicted entry is not listed as unchanged", func(t *testing.T) {
		problems := Compare(entries, loadExpected(t, "check-contradiction-missing-unchanged.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when the contradicted OUTCOME is not listed as unchanged")
		}
		if !strings.Contains(strings.Join(problems, "\n"), "unchanged") {
			t.Errorf("expected the difference to say unchanged, got %v", problems)
		}
	})
	t.Run("fail on a verdict naming an assertion the OUTCOME does not have", func(t *testing.T) {
		exp := loadExpected(t, "check-contradiction.expected.json")
		c := exp.Checks["CX-20261112T094000Z"]
		c.Verdicts = map[string]string{
			"PX-20261112T093000Z#3": "contradicted",
		}
		exp.Checks["CX-20261112T094000Z"] = c
		problems := Compare(entries, exp)
		if len(problems) == 0 {
			t.Fatal("expected a difference when a verdict names a missing assertion")
		}
	})
}

func TestLifecycle_Rotation(t *testing.T) {
	entries := loadLedgerNamed(t, "rotation.md")
	t.Run("pass", func(t *testing.T) {
		// The open claim of part 1 appears in part 2 with its original
		// task ID and entry ID.
		if problems := Compare(entries, loadExpected(t, "rotation.expected.json")); len(problems) != 0 {
			t.Fatalf("expected the rotation fixture to match, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail when an open claim is not carried over", func(t *testing.T) {
		problems := Compare(entries, loadExpected(t, "rotation-missing-carry.json"))
		if len(problems) == 0 {
			t.Fatal("expected a difference when an open claim is not carried over")
		}
		if !strings.Contains(strings.Join(problems, "\n"), "CG-20261112T090000Z") {
			t.Errorf("expected the difference to name the open claim, got %v", problems)
		}
	})
}

func TestLifecycle_ReferenceLedgerExpectedStates(t *testing.T) {
	// The reference ledger matches its two format 1 expected states and
	// the format 2 state that covers every case it shows.
	for _, name := range []string{
		"before-takeover.expected.json",
		"final.expected.json",
		"final-v2.expected.json",
	} {
		problems, err := CheckFile(
			filepath.Join("..", "..", "docs", "reference-ledger.md"),
			filepath.Join("..", "..", "testdata", "reference-ledger", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(problems) != 0 {
			t.Fatalf("%s: expected the reference ledger to match, got:\n%s", name, strings.Join(problems, "\n"))
		}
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
