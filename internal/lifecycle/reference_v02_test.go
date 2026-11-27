package lifecycle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// The reference ledger's part 3, the protocol 0.2 cases (#69): a takeover that adopts
// delivered work (D2 (a)), a DECISION close that ends a silent holder's
// claim (D2 (c)) and a claim with its own check-in time (D1). They pass the
// entries and lifecycle checks under 0.2; read as 0.1, the close and the
// check-in time have no effect, so the states differ. The parts 1 and 2 entries
// on the same page read the same under 0.2.
func TestReferenceLedgerV02Cases(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "reference-ledger", "v02")
	ledger := filepath.Join("..", "..", "docs", "reference-ledger.md")
	b, err := os.ReadFile(ledger)
	if err != nil {
		t.Fatal(err)
	}
	if p := entry.Check(string(b), entry.Options{Exported: true, Protocol: entry.Protocol02}); len(p) != 0 {
		t.Errorf("entries --exported under 0.2: want no problem, got:\n%s", strings.Join(p, "\n"))
	}
	for _, tc := range []struct{ expected, under01 string }{
		{"during-the-build.expected.json", "claim CG-20261126T100333Z: computed stale, expected closed"},
		{"after-the-check-in-time.expected.json", "claim CG-20261126T100333Z: computed stale, expected closed"},
	} {
		problems, err := CheckFileWithOptions(ledger, filepath.Join(dir, tc.expected), FileOptions{Protocol: entry.Protocol02})
		if err != nil || len(problems) != 0 {
			t.Errorf("%s under 0.2: want a match, got %v\n%s", tc.expected, err, strings.Join(problems, "\n"))
		}
		problems, _ = CheckFileWithOptions(ledger, filepath.Join(dir, tc.expected), FileOptions{})
		if !strings.Contains(strings.Join(problems, "\n"), tc.under01) {
			t.Errorf("%s under 0.1: want %q, got:\n%s", tc.expected, tc.under01, strings.Join(problems, "\n"))
		}
	}
	// Under 0.1 the check-in time does not count: during the build the
	// claim is already stale, ten minutes after its last entry.
	problems, _ := CheckFileWithOptions(ledger, filepath.Join(dir, "during-the-build.expected.json"), FileOptions{})
	if !strings.Contains(strings.Join(problems, "\n"), "claim CX-20261126T100336Z: computed stale, expected open") {
		t.Errorf("under 0.1: want the check-in time ignored, got:\n%s", strings.Join(problems, "\n"))
	}
}
