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
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle", "ledger.md"))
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
