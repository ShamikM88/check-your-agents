package lifecycle

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 6 of the review of #72.

// PX72-28: a number too large to read is reported as that, not as a broken
// entry ID.
func TestV02CarryForwardUnreadableNumberMessage(t *testing.T) {
	const id = "CL-20261112T090000Z"
	st := state02(t, carryLedger("carried forward: assertion 99999999999999999999 of "+id+" unchanged", ""), "2026-11-12T12:00:00Z", entry.Protocol02)
	if n := countProblems(st.Problems, "an assertion number that cannot be read"); n != 1 {
		t.Errorf("want one unreadable-number problem, got %d: %v", n, st.Problems)
	}
	if n := countProblems(st.Problems, "not a well-formed entry ID"); n != 0 {
		t.Errorf("a well-formed ID reported as broken: %v", st.Problems)
	}
}

// PX72-29: one malformed reference is reported once, whatever punctuation
// follows it and whatever the case of the word "assertion".
func TestV02CarryForwardMalformedOncePerReference(t *testing.T) {
	const bad = "CL-20261112T090000Z-1"
	for _, v := range []string{
		"assertion 1 of " + bad + ". Also assertion 1 of " + bad + ", unchanged",
		"assertion 1 of " + bad + " and Assertion 1 of " + bad + " unchanged",
		"assertion 1 of `" + bad + "` and assertion 1 of " + bad + " unchanged",
	} {
		st := state02(t, carryLedger("carried forward: "+v, ""), "2026-11-12T12:00:00Z", entry.Protocol02)
		if n := countProblems(st.Problems, "not a well-formed entry ID"); n != 1 {
			t.Errorf("%q: want the problem once, got %d: %v", v, n, st.Problems)
		}
	}
	// Two different references are two problems.
	st := state02(t, carryLedger("carried forward: assertion 1 of "+bad+" and assertion 2 of "+bad+" unchanged", ""), "2026-11-12T12:00:00Z", entry.Protocol02)
	if n := countProblems(st.Problems, "not a well-formed entry ID"); n != 2 {
		t.Errorf("two references: want two problems, got %d: %v", n, st.Problems)
	}
}

// PX72-30: the quote wrappers and the ID shape the ruling names are each
// tested.
func TestV02CarryForwardQuotesAndIDShape(t *testing.T) {
	const id = "CL-20261112T090000Z"
	const one = id + "#2"
	for _, tc := range []struct{ verdict, stale string }{
		{"assertion 1 of '" + id + "' unchanged", one},
		{"assertion 1 of “" + id + "” unchanged", one},
		{"assertion 1 of ‘" + id + "’ unchanged", one},
		// Not ID-shaped: no digit after the dash, or lower-case letters.
		{"assertion 1 of PX-abc unchanged", ""},
		{"assertion 1 of cl-20261112T090000Z unchanged", ""},
	} {
		st := state02(t, carryLedger("carried forward: "+tc.verdict, ""), "2026-11-12T12:00:00Z", entry.Protocol02)
		if got := strings.Join(st.StaleResults, ","); got != tc.stale {
			t.Errorf("%q: stale %q, want %q (problems %v)", tc.verdict, got, tc.stale, st.Problems)
		}
		if n := countProblems(st.Problems, "carries nothing for it"); n != 0 {
			t.Errorf("%q: want no problem, got %v", tc.verdict, st.Problems)
		}
	}
}
