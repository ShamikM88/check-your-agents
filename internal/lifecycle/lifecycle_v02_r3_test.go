package lifecycle

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 3 of the review of #72 (Perplexity).

func carryLedger(verdict, covers string) string {
	const task = "example/app#65"
	check := []string{"- **Cites:** CL-20261112T090000Z", "- **Method:** inspected, **Verdict:** " + verdict}
	if covers != "" {
		check = append(check, "- **Covers:** "+covers)
	}
	return ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("OUTCOME", "CL-20261112T100000Z", "2026-11-12T10:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", check...)
}

// PX72-15: a reason that only uses the word "assertion" names none, so it
// carries all, as D7 (a) and 0.1 say.
func TestV02CarryForwardWordOnlyCarriesAll(t *testing.T) {
	for _, v := range []string{
		"carried forward: all assertions still hold, files untouched",
		"carried forward: Assertion text unchanged",
	} {
		for _, p := range []entry.Protocol{entry.Protocol01, entry.Protocol02} {
			st := state02(t, carryLedger(v, ""), "2026-11-12T12:00:00Z", p)
			if len(st.StaleResults) != 0 || len(st.Problems) != 0 {
				t.Errorf("%q under %s: want everything carried and no problem, got %v %v", v, p, st.StaleResults, st.Problems)
			}
		}
	}
}

// PX72-3 with PX72-15: an assertion named by a malformed entry ID carries
// nothing, and the check says so.
func TestV02CarryForwardMalformedIDIsAProblem(t *testing.T) {
	st := state02(t, carryLedger("carried forward: assertion 1 of CL-20261112T090000Z-1 is unchanged", ""), "2026-11-12T12:00:00Z", entry.Protocol02)
	if strings.Join(st.StaleResults, ",") != "CL-20261112T090000Z#1,CL-20261112T090000Z#2" {
		t.Errorf("want both stale, got %v", st.StaleResults)
	}
	if !strings.Contains(strings.Join(st.Problems, "\n"), `its carry-forward names "assertion 1 of CL-20261112T090000Z-1", which is not a well-formed entry ID`) {
		t.Errorf("want the problem, got %v", st.Problems)
	}
}

// PX72-16: a carry-forward reference outside Covers is a problem, as for
// supported and contradicted.
func TestV02CarryForwardReferenceOutsideCovers(t *testing.T) {
	st := state02(t, carryLedger("carried forward: assertion 2 of CL-20261112T090000Z unchanged", "assertion 1"), "2026-11-12T12:00:00Z", entry.Protocol02)
	if strings.Join(st.StaleResults, ",") != "CL-20261112T090000Z#2" {
		t.Errorf("want only #2 stale, got %v", st.StaleResults)
	}
	if !strings.Contains(strings.Join(st.Problems, "\n"), "its carry-forward names assertion 2 of CL-20261112T090000Z, which its Covers leaves out") {
		t.Errorf("want the problem, got %v", st.Problems)
	}
}

// CG72-2: a per-assertion verdict on a cited entry from another ledger is not
// checked here, as for Covers; one on an entry it does not cite still is.
func TestV02VerdictOnAnExternalCitedEntry(t *testing.T) {
	md := coversCheck("CL-20261112T090000Z, ZZ-20261112T080000Z", "assertion 3 of ZZ-20261112T080000Z supported", "assertion 3 of ZZ-20261112T080000Z")
	if st := state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol02); len(st.Problems) != 0 {
		t.Errorf("cited external entry: want no problem, got %v", st.Problems)
	}
	md = coversCheck("CL-20261112T090000Z", "assertion 3 of ZZ-20261112T080000Z supported", "assertion 1")
	if st := state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol02); !strings.Contains(strings.Join(st.Problems, "\n"), "ZZ-20261112T080000Z, which is not an") {
		t.Errorf("an entry it does not cite: want the problem, got %v", st.Problems)
	}
}
