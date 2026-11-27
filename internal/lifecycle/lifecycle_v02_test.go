package lifecycle

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// The 0.2 lifecycle rules (#68). Each fixture's expected state is the 0.2
// state, so it matches under 0.2, and the same ledger read as 0.1 differs
// in the way 0.1 reads it.

func v02Check(t *testing.T, name string, p entry.Protocol) []string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", "lifecycle", "v02")
	problems, err := CheckFileWithOptions(filepath.Join(dir, name+".md"), filepath.Join(dir, name+".expected.json"), FileOptions{Protocol: p})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return problems
}

func TestV02LifecycleFixtures(t *testing.T) {
	for _, tc := range []struct {
		name  string
		under01 string // a problem the same ledger gives when read as 0.1
	}{
		{"close", "claim CL-20261112T090000Z: computed open, expected closed"},
		{"check-in-by", "claim CL-20261112T090000Z: computed open, expected stale"},
		{"short-ids", "decision PM-20261112T100000Z: computed [example/app#36:CG-13], expected"},
		{"suffix", "claim CL-20261112T090000Z: computed superseded, expected open"},
		{"covers", "check CG-20261112T110000Z: verdict CL-20261112T093000Z#1 is expected but not computed"},
		{"rotation-last-entry", "rotation: carry-over CG-20261112T093500Z does not cite the claim CG-20261112T090000Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if problems := v02Check(t, tc.name, entry.Protocol02); len(problems) != 0 {
				t.Errorf("under 0.2: want the expected state, got:\n%s", strings.Join(problems, "\n"))
			}
			for _, p := range []entry.Protocol{"", entry.Protocol01} {
				problems := v02Check(t, tc.name, p)
				found := false
				for _, pr := range problems {
					if strings.Contains(pr, tc.under01) {
						found = true
					}
				}
				if !found {
					t.Errorf("under %q: want 0.1's reading, a problem containing %q, got:\n%s", p, tc.under01, strings.Join(problems, "\n"))
				}
			}
		})
	}
}

// D5: under 0.2 a carry-over may cite the claim or the task's last entry
// before the marker; one that cites neither still fails.
func TestV02RotationCarryOverCitingNeither(t *testing.T) {
	problems := v02Check(t, "rotation-neither", entry.Protocol02)
	want := "rotation: carry-over CG-20261112T093500Z cites neither the claim CG-20261112T090000Z nor the task's last entry before the marker, CG-20261112T090500Z"
	if len(problems) != 1 || problems[0] != want {
		t.Errorf("want exactly %q, got:\n%s", want, strings.Join(problems, "\n"))
	}
}

// D10: under 0.2 a token that is not `prefixPR-n` (lower case, a dash after
// the prefix, no finding number, three letters) names no finding, so an
// expected state that lists one fails.
func TestV02MalformedShortFindingIDsNameNothing(t *testing.T) {
	problems := v02Check(t, "short-ids-malformed", entry.Protocol02)
	want := "decision PM-20261112T100000Z: computed [], expected [cg36-12]"
	if len(problems) != 1 || problems[0] != want {
		t.Errorf("want exactly %q, got:\n%s", want, strings.Join(problems, "\n"))
	}
}

// The 0.1 fixtures are unchanged when read as 0.2 where 0.2 does not change
// their meaning: none of them uses a 0.2 field, a suffix, a short finding ID
// or a DECISION close.
func TestV02ExistingFixturesUnchanged(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "lifecycle")
	for _, pair := range [][2]string{
		{"ledger.md", "expected-ok.json"},
		{"ledger.md", "expected-v2-ok.json"},
		{"takeover.md", "takeover.expected.json"},
		{"carry-forward.md", "carry-forward.expected.json"},
		{"check-contradiction.md", "check-contradiction.expected.json"},
		{"rotation.md", "rotation.expected.json"},
	} {
		for _, p := range []entry.Protocol{entry.Protocol01, entry.Protocol02} {
			problems, err := CheckFileWithOptions(filepath.Join(dir, pair[0]), filepath.Join(dir, pair[1]), FileOptions{Protocol: p})
			if err != nil || len(problems) != 0 {
				t.Errorf("%s with %s under %s: want a match, got %v %v", pair[0], pair[1], p, err, problems)
			}
		}
	}
}
