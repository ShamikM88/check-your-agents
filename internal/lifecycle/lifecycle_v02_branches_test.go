package lifecycle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Branches of the 0.2 CHECK attribution (D7) that the fixtures do not
// reach: each problem of a Covers, a suffixed entry ID in a verdict, and an
// entry cited twice (review pass on #72).

func coversLedger(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle", "v02", "covers.md"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// withSecondCheck replaces the second CHECK's Cites, Method and Covers lines.
func withSecondCheck(t *testing.T, md, cites, method, covers string) string {
	t.Helper()
	const old = "- **Cites:** CL-20261112T100000Z, CL-20261112T093000Z\n- **Method:** inspected, **Verdict:** contradicted\n- **Covers:** assertion 2 of CL-20261112T100000Z\n"
	if strings.Count(md, old) != 1 {
		t.Fatal("fixture: the second CHECK's lines are not as expected")
	}
	repl := "- **Cites:** " + cites + "\n- **Method:** inspected, **Verdict:** " + method + "\n"
	if covers != "" {
		repl += "- **Covers:** " + covers + "\n"
	}
	return strings.Replace(md, old, repl, 1)
}

func v02State(t *testing.T, md string) *State {
	t.Helper()
	st, err := ComputeStateFor(entry.Parse(md), "2026-11-12T12:00:00Z", "24h", entry.Protocol02)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestV02CoversProblems(t *testing.T) {
	const o, s = "CL-20261112T100000Z", "CL-20261112T093000Z"
	for _, tc := range []struct {
		name, cites, covers, want string
	}{
		{"malformed", o + ", " + s, "the second one", "its Covers \"the second one\" is not a list of assertions"},
		{"unqualified with several holders", o + ", " + s, "assertion 2", "its Covers names assertion 2 without its entry"},
		{"entry not cited", o, "assertion 1 of " + s, "its Covers names " + s + ", which it does not cite"},
		{"no such assertion", o + ", " + s, "assertion 3 of " + o, "its Covers names assertion 3 of " + o + ", which has 2 assertions"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := v02State(t, withSecondCheck(t, coversLedger(t), tc.cites, "contradicted", tc.covers))
			if !strings.Contains(strings.Join(st.Problems, "\n"), tc.want) {
				t.Errorf("want a problem containing %q, got %v", tc.want, st.Problems)
			}
			if v := st.CheckVerdicts["CG-20261112T110100Z"]; len(v) != 0 {
				t.Errorf("want no verdict recorded, got %v", v)
			}
		})
	}
}

// An entry cited twice counts once, so an unqualified Covers names its
// assertion (RV71-2).
func TestV02CoversEntryCitedTwice(t *testing.T) {
	const o = "CL-20261112T100000Z"
	st := v02State(t, withSecondCheck(t, coversLedger(t), o+", "+o, "contradicted", "assertion 2"))
	if got := st.CheckVerdicts["CG-20261112T110100Z"]; len(got) != 1 || got[o+"#2"] != "contradicted" || len(st.Problems) != 0 {
		t.Errorf("want only %s#2 contradicted and no problem, got %v %v", o, got, st.Problems)
	}
}

// Under 0.2 a per-assertion verdict may name a STATUS, and an entry ID with
// a suffix of two digits.
func TestV02VerdictNamesAStatusAndASuffixedID(t *testing.T) {
	const s = "CL-20261112T093000Z"
	md := withSecondCheck(t, coversLedger(t), "CL-20261112T100000Z, "+s, "assertion 1 of "+s+" supported", "")
	st := v02State(t, md)
	if got := st.CheckVerdicts["CG-20261112T110100Z"]; len(got) != 1 || got[s+"#1"] != "supported" {
		t.Errorf("want %s#1 supported, got %v %v", s, got, st.Problems)
	}
	suffixed := strings.ReplaceAll(md, s, s+"-12")
	st = v02State(t, suffixed)
	if got := st.CheckVerdicts["CG-20261112T110100Z"]; got[s+"-12#1"] != "supported" {
		t.Errorf("want %s-12#1 supported, got %v %v", s, got, st.Problems)
	}
}
