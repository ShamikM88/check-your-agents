package lifecycle

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 5 of the review of #72, on the maintainer's decision of 2026-11-27.

// PX72-24, CG72-4, option C: the carry-forward reader finds the entry ID after
// `of` through Markdown wrapping and trailing punctuation. A token is a
// problem only when it looks like a broken entry ID; another word names no
// assertion, so the carry-forward carries all, as before round 4.
// PX72-25: a number that cannot be read is malformed. PX72-26 (a): the word
// `assertion` may be repeated in a list.
func TestV02CarryForwardTokens(t *testing.T) {
	const id = "CL-20261112T090000Z"
	const one, both = id + "#2", id + "#1," + id + "#2"
	for _, tc := range []struct {
		verdict, stale string
		problem        bool
	}{
		{"assertion 1 of `" + id + "` unchanged", one, false},
		{"assertion 1 of **" + id + "** unchanged", one, false},
		{"assertion 1 of _" + id + "_ unchanged", one, false},
		{`assertion 1 of "` + id + `" unchanged`, one, false},
		{"assertion 1 of (" + id + ") unchanged", one, false},
		{"assertion 1 of [" + id + "] unchanged", one, false},
		{"assertion 1 of " + id + "! unchanged", one, false},
		{"assertion 1 of " + id + "? unchanged", one, false},
		{"assertion 1 of " + id + "] unchanged", one, false},
		{"assertion 1 of " + id + "'s evidence unchanged", one, false},
		{"assertion 1 of " + id + ". Unchanged", one, false},
		{"assertion 1 of " + id + ", unchanged", one, false},
		{"assertion 1 and assertion 2 of " + id + " unchanged", "", false},
		{"assertions 1, and 2 of `" + id + "` unchanged", "", false},
		// Not an entry ID at all: it names no assertion.
		{"assertion 1 of the OUTCOME unchanged", "", false},
		{"assertion 1 of it is unchanged", "", false},
		// Broken entry IDs: a problem, and nothing carried for them.
		{"assertion 1 of `" + id + "-1` unchanged", both, true},
		{"assertion 1 of " + id + "x unchanged", both, true},
		{"assertion 1 of CL-2026111T090000Z unchanged", both, true},
		{"assertion 99999999999999999999 of " + id + " unchanged", both, true},
		{"assertions 1 and 99999999999999999999 of " + id + " unchanged", both, true},
		// PX72-27: a carry-forward that names only another OUTCOME carries
		// nothing of this one.
		{"assertion 1 of CL-20261112T100000Z unchanged", both, false},
	} {
		st := state02(t, carryLedger("carried forward: "+tc.verdict, ""), "2026-11-12T12:00:00Z", entry.Protocol02)
		if got := strings.Join(st.StaleResults, ","); got != tc.stale {
			t.Errorf("%q: stale %q, want %q (problems %v)", tc.verdict, got, tc.stale, st.Problems)
		}
		if got := countProblems(st.Problems, "so it carries nothing for it") > 0; got != tc.problem {
			t.Errorf("%q: problems %v, want a problem: %v", tc.verdict, st.Problems, tc.problem)
		}
	}
}

// PX72-26 (b): a malformed reference named twice is reported once.
func TestV02CarryForwardRepeatedMalformedOnce(t *testing.T) {
	const bad = "CL-20261112T090000Z-1"
	st := state02(t, carryLedger("carried forward: assertion 1 of "+bad+" and assertion 1 of "+bad+" unchanged", ""), "2026-11-12T12:00:00Z", entry.Protocol02)
	if n := countProblems(st.Problems, "not a well-formed entry ID"); n != 1 {
		t.Errorf("want the problem once, got %d: %v", n, st.Problems)
	}
}

// PX72-27: a Covers that names an entry in the file but later than as_of is
// not taken for one on another ledger (the Covers half of PX72-21).
func TestV02CoversOnALaterEntryIsNotExternal(t *testing.T) {
	const task = "example/app#68"
	md := ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z, CL-20261112T130000Z",
			"- **Method:** inspected, **Verdict:** supported", "- **Covers:** assertion 1 of CL-20261112T130000Z") +
		ent("OUTCOME", "CL-20261112T130000Z", "2026-11-12T13:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions)
	if st := state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol02); countProblems(st.Problems, "its Covers names CL-20261112T130000Z") != 1 {
		t.Errorf("want the problem, got %v", st.Problems)
	}
}

// PX72-27: Cites separated by `;` are read when a carry-forward's reference
// is checked against its Covers: a Covers that names an assertion without its
// entry needs exactly one cited OUTCOME, here beside an entry on another
// ledger.
func TestV02CarryForwardCoversWithSemicolonCites(t *testing.T) {
	const task = "example/app#69"
	md := func(verdict string) string {
		return ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
			ent("OUTCOME", "CL-20261112T100000Z", "2026-11-12T10:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions) +
			ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z; PX-20261112T080000Z",
				"- **Method:** inspected, **Verdict:** carried forward: "+verdict, "- **Covers:** assertion 1")
	}
	for verdict, want := range map[string]int{
		"assertion 1 of CL-20261112T090000Z unchanged": 0,
		"assertion 2 of CL-20261112T090000Z unchanged": 1,
	} {
		if st := state02(t, md(verdict), "2026-11-12T12:00:00Z", entry.Protocol02); countProblems(st.Problems, "which its Covers leaves out") != want {
			t.Errorf("%q: want %d Covers problem, got %v", verdict, want, st.Problems)
		}
	}
}
