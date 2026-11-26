package lifecycle

import "testing"

// PX72-22: the audit passes its repository and issue to the link rule, so a
// CORRECTION that links another repository or issue repairs nothing.
func TestV02AuditCorrectionLinksMustPointAtThisLedger(t *testing.T) {
	h, a := reviewActor("Agent A", "Model 1")
	corr := func(link string) LiveComment {
		return reviewC(104, "2026-11-20T08:10:00Z", reviewBody("CORRECTION", "AA-20261120T081000Z", v02Task, h, a,
			"- **Cites:** AA-20261120T080000Z, AA-20261120T080000Z-2\n",
			"- **Original:** "+link+"101 and "+link+"102 share an ID.\n",
			"- **Corrected:** the later one is posted again as AA-20261120T080000Z-2.\n",
			"- **Why:** both were posted in the same second.\n", "- **Evidence:** the two comments.\n"))
	}
	for _, tc := range []struct {
		name, link string
		repaired   bool
	}{
		{"this ledger", "https://github.com/example/app/issues/20#issuecomment-", true},
		{"another repository", "https://github.com/other/repo/issues/20#issuecomment-", false},
		{"another issue", "https://github.com/example/app/issues/9#issuecomment-", false},
	} {
		r := reviewRun(t, reviewSnapshot(
			reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
			reviewStatus("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", 102),
			reviewStatus("AA-20261120T080000Z-2", "2026-11-20T08:05:00Z", v02Task, "Agent A", "Model 1", 103),
			corr(tc.link)), v02)
		if got := reviewHas(r, "DUPLICATE-ID-CORRECTED", ""); got != tc.repaired {
			t.Errorf("%s: repaired = %v, want %v:\n%s", tc.name, got, tc.repaired, r.Text())
		}
	}
}
