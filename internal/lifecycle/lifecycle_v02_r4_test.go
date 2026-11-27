package lifecycle

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 4 of the review of #72 (ChatGPT and Perplexity): how a 0.2
// carry-forward reads the assertions it names.

func countProblems(problems []string, part string) int {
	n := 0
	for _, p := range problems {
		if strings.Contains(p, part) {
			n++
		}
	}
	return n
}

// CG72-3: a malformed reference is a problem with a Covers too, and beside a
// well-formed one.
func TestV02CarryForwardMalformedWithCoversOrBesideAValidOne(t *testing.T) {
	const malformed = `"assertion 1 of CL-20261112T090000Z-1"`
	st := state02(t, carryLedger("carried forward: assertion 1 of CL-20261112T090000Z-1 is unchanged", "assertion 1"), "2026-11-12T12:00:00Z", entry.Protocol02)
	if countProblems(st.Problems, malformed) != 1 || strings.Join(st.StaleResults, ",") != "CL-20261112T090000Z#2" {
		t.Errorf("with a Covers: want one problem and #2 stale, got %v %v", st.Problems, st.StaleResults)
	}
	st = state02(t, carryLedger("carried forward: assertion 1 of CL-20261112T090000Z unchanged; assertion 2 of CL-20261112T090000Z-1 unchanged", ""), "2026-11-12T12:00:00Z", entry.Protocol02)
	if countProblems(st.Problems, `"assertion 2 of CL-20261112T090000Z-1"`) != 1 || strings.Join(st.StaleResults, ",") != "CL-20261112T090000Z#2" {
		t.Errorf("beside a valid one: want one problem and #2 stale, got %v %v", st.Problems, st.StaleResults)
	}
}

// PX72-19: the plural, a capital letter and a short ID are read too.
func TestV02CarryForwardOtherForms(t *testing.T) {
	for _, tc := range []struct{ verdict, stale string }{
		{"carried forward: assertions 1 and 2 of CL-20261112T090000Z-1 unchanged", "CL-20261112T090000Z#1,CL-20261112T090000Z#2"},
		{"carried forward: Assertion 1 of CL-20261112T090000Z-1 unchanged", "CL-20261112T090000Z#1,CL-20261112T090000Z#2"},
		{"carried forward: assertion 1 of CL-2026111T090000Z unchanged", "CL-20261112T090000Z#1,CL-20261112T090000Z#2"},
		{"carried forward: Assertion 1 of CL-20261112T090000Z unchanged", "CL-20261112T090000Z#2"},
		{"carried forward: assertions 1 and 2 of CL-20261112T090000Z unchanged", ""},
	} {
		st := state02(t, carryLedger(tc.verdict, ""), "2026-11-12T12:00:00Z", entry.Protocol02)
		if got := strings.Join(st.StaleResults, ","); got != tc.stale {
			t.Errorf("%q: stale %q, want %q (problems %v)", tc.verdict, got, tc.stale, st.Problems)
		}
		wantProblem := tc.stale != "" && tc.stale != "CL-20261112T090000Z#2"
		if (countProblems(st.Problems, "not a well-formed entry ID") > 0) != wantProblem {
			t.Errorf("%q: problems %v, want a problem: %v", tc.verdict, st.Problems, wantProblem)
		}
	}
}

// PX72-20: the problem is raised once per CHECK, with two overtaken
// OUTCOMEs, and with none overtaken.
func TestV02CarryForwardProblemOncePerCheck(t *testing.T) {
	const task = "example/app#66"
	two := ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("OUTCOME", "CL-20261112T093000Z", "2026-11-12T09:30:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("OUTCOME", "CL-20261112T100000Z", "2026-11-12T10:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z, CL-20261112T093000Z",
			"- **Method:** inspected, **Verdict:** carried forward: assertion 1 of CL-20261112T090000Z-1 unchanged")
	if n := countProblems(state02(t, two, "2026-11-12T12:00:00Z", entry.Protocol02).Problems, "not a well-formed entry ID"); n != 1 {
		t.Errorf("two overtaken OUTCOMEs: want the problem once, got %d", n)
	}
	none := ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z",
			"- **Method:** inspected, **Verdict:** carried forward: assertion 1 of CL-20261112T090000Z-1 unchanged")
	if n := countProblems(state02(t, none, "2026-11-12T12:00:00Z", entry.Protocol02).Problems, "not a well-formed entry ID"); n != 1 {
		t.Errorf("nothing overtaken: want the problem once, got %d", n)
	}
}

// PX72-21: a cited entry in this file but later than as_of is not one on
// another ledger, so a verdict on it is still a problem under 0.2, as in 0.1.
func TestV02VerdictOnALaterEntryIsNotExternal(t *testing.T) {
	const task = "example/app#67"
	md := ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z, CL-20261112T130000Z",
			"- **Method:** inspected, **Verdict:** assertion 9 of CL-20261112T130000Z supported") +
		ent("OUTCOME", "CL-20261112T130000Z", "2026-11-12T13:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions)
	for _, p := range []entry.Protocol{entry.Protocol01, entry.Protocol02} {
		if st := state02(t, md, "2026-11-12T12:00:00Z", p); countProblems(st.Problems, "CL-20261112T130000Z, which is not an") != 1 {
			t.Errorf("under %s: want the problem, got %v", p, st.Problems)
		}
	}
}
