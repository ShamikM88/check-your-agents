package lifecycle

import "testing"

// CG133-2 (#124): under 0.3 the audit reports a repaired malformed Entry ID
// as MALFORMED-ID-CORRECTED, and a repaired duplicate in the same ledger
// still as DUPLICATE-ID-CORRECTED.
func TestV03AuditMalformedIDCorrected(t *testing.T) {
	const link = "https://github.com/example/app/issues/20#issuecomment-"
	h, a := reviewActor("Agent A", "Model 1")
	snap := reviewSnapshot(
		reviewClaim("AA-20261120T0800Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
		reviewClaim("AA-20261120T080000Z", "2026-11-20T08:01:00Z", v02Task, "Agent A", "Model 1", "", 102),
		reviewC(103, "2026-11-20T08:02:00Z", reviewBody("CORRECTION", "AA-20261120T080200Z", v02Task, h, a,
			"- **Cites:** AA-20261120T080000Z\n",
			"- **Original:** the entry in "+link+"101 gave its Entry ID without seconds.\n",
			"- **Corrected:** it is posted again as AA-20261120T080000Z.\n",
			"- **Why:** the seconds were left out.\n", "- **Evidence:** the two comments.\n")),
		reviewStatus("AA-20261120T090000Z", "2026-11-20T09:00:00Z", v02Task, "Agent A", "Model 1", 104),
		reviewStatus("AA-20261120T090000Z", "2026-11-20T09:00:00Z", v02Task, "Agent A", "Model 1", 105),
		reviewStatus("AA-20261120T090000Z-2", "2026-11-20T09:05:00Z", v02Task, "Agent A", "Model 1", 106),
		reviewC(107, "2026-11-20T09:10:00Z", reviewBody("CORRECTION", "AA-20261120T091000Z", v02Task, h, a,
			"- **Cites:** AA-20261120T090000Z, AA-20261120T090000Z-2\n",
			"- **Original:** "+link+"104 and "+link+"105 share an ID.\n",
			"- **Corrected:** the later one is posted again as AA-20261120T090000Z-2.\n",
			"- **Why:** both were posted in the same second.\n", "- **Evidence:** the two comments.\n")),
	)
	r := reviewRun(t, snap, AuditOptions{Protocol: "0.3"})
	if !reviewHas(r, "MALFORMED-ID-CORRECTED", "") {
		t.Errorf("want MALFORMED-ID-CORRECTED:\n%s", r.Text())
	}
	if !reviewHas(r, "DUPLICATE-ID-CORRECTED", "") {
		t.Errorf("want DUPLICATE-ID-CORRECTED:\n%s", r.Text())
	}
	if reviewHas(r, "E2", "") {
		t.Errorf("want no E2 blocker:\n%s", r.Text())
	}
}
