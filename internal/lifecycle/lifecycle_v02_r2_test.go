package lifecycle

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 2 of the review of #72 (Perplexity).

// PX72-2: read as 0.1, each 0.2 lifecycle fixture gives exactly the problems
// main's binary gave for it, recorded in testdata/lifecycle/v02/golden01.
func TestV02LifecycleFixturesUnder01MatchMain(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "lifecycle", "v02", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle", "v02", "golden01", name+".txt"))
		if err != nil {
			t.Errorf("%s: no golden: %v", name, err)
			continue
		}
		for _, p := range []entry.Protocol{"", entry.Protocol01} {
			got := strings.Join(v02Check(t, name, p), "\n")
			if w := strings.TrimSpace(strings.ReplaceAll(string(want), "\r\n", "\n")); strings.TrimSpace(got) != w {
				t.Errorf("%s under %q:\n got: %q\nwant: %q", name, p, got, w)
			}
		}
	}
}

// ent builds one exported entry.
func ent(typ, id, at, task, actor string, lines ...string) string {
	head := map[string]string{"CL": "CL (example-model-1)", "CG": "CG (example-model-3)", "PM": "PM (a person)"}[actor]
	field := map[string]string{"CL": "CL, model example-model-1 (self-declared)", "CG": "CG, model example-model-3 (self-declared)", "PM": "PM, a person"}[actor]
	s := fmt.Sprintf("### %s · %s · %s\n\n- **Entry ID:** %s\n- **Task ID:** %s\n- **Type:** %s\n- **Actor:** %s\n", typ, task, head, id, task, typ, field)
	tail := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "\n") {
			tail += l
		} else {
			s += l + "\n"
		}
	}
	return s + "- **Time:** " + at + "\n" + tail + "\n"
}

const twoAssertions = "\n**Assertions**\n\n1. One.\n   - **Level:** reported\n2. Two.\n   - **Level:** reported\n"

func state02(t *testing.T, md, asOf string, p entry.Protocol) *State {
	t.Helper()
	st, err := ComputeStateFor(entry.Parse(md), asOf, "24h", p)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// PX72-1: a carry-forward with a Covers carries only what Covers names.
func TestV02CarryForwardHonoursCovers(t *testing.T) {
	const task = "example/app#60"
	md := ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("OUTCOME", "CL-20261112T100000Z", "2026-11-12T10:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z",
			"- **Method:** inspected, **Verdict:** carried forward: the files are untouched", "- **Covers:** assertion 1")
	st := state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol02)
	if strings.Join(st.StaleResults, ",") != "CL-20261112T090000Z#2" {
		t.Errorf("0.2: want only assertion 2 stale, got %v", st.StaleResults)
	}
	st = state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol01)
	if len(st.StaleResults) != 0 {
		t.Errorf("0.1: want both carried, as before, got %v", st.StaleResults)
	}
}

// PX72-3: `assertion 1 of …Z-1` does not name `…Z`.
func TestV02AssertionRefIsAWholeID(t *testing.T) {
	const task = "example/app#61"
	md := ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("OUTCOME", "CL-20261112T100000Z", "2026-11-12T10:00:00Z", task, "CL", "- **Head commit:** b2c3d4e", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** CL-20261112T090000Z",
			"- **Method:** inspected, **Verdict:** carried forward: assertion 1 of CL-20261112T090000Z-1 is unchanged")
	st := state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol02)
	if strings.Join(st.StaleResults, ",") != "CL-20261112T090000Z#1,CL-20261112T090000Z#2" {
		t.Errorf("want both assertions stale, since the carry-forward names another ID, got %v", st.StaleResults)
	}
}

func coversCheck(cites, verdict, covers string) string {
	const task = "example/app#62"
	return ent("OUTCOME", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Head commit:** a1b2c3d", "- **Result:** completed", twoAssertions) +
		ent("CHECK", "CG-20261112T110000Z", "2026-11-12T11:00:00Z", task, "CG", "- **Cites:** "+cites,
			"- **Method:** inspected, **Verdict:** "+verdict, "- **Covers:** "+covers)
}

// PX72-4: a per-assertion verdict on an assertion Covers leaves out.
func TestV02VerdictOutsideCovers(t *testing.T) {
	st := state02(t, coversCheck("CL-20261112T090000Z", "assertion 2 contradicted", "assertion 1"), "2026-11-12T12:00:00Z", entry.Protocol02)
	if !strings.Contains(strings.Join(st.Problems, "\n"), "its verdict names assertion 2 of CL-20261112T090000Z, which its Covers leaves out") {
		t.Errorf("want the problem, got %v", st.Problems)
	}
	if len(st.CheckVerdicts["CG-20261112T110000Z"]) != 0 {
		t.Errorf("want no verdict recorded, got %v", st.CheckVerdicts)
	}
}

// PX72-5: a Covers item that names a cited entry on another ledger is not
// checked.
func TestV02CoversItemOnAnotherLedger(t *testing.T) {
	st := state02(t, coversCheck("CL-20261112T090000Z, ZZ-20261112T080000Z", "supported", "assertion 1 of CL-20261112T090000Z, assertion 3 of ZZ-20261112T080000Z"), "2026-11-12T12:00:00Z", entry.Protocol02)
	if len(st.Problems) != 0 || st.CheckVerdicts["CG-20261112T110000Z"]["CL-20261112T090000Z#1"] != "supported" {
		t.Errorf("want assertion 1 supported and no problem, got %v %v", st.CheckVerdicts, st.Problems)
	}
}

// PX72-7: `Decision: Close` is not E6's value, so it closes nothing; and
// PX72-9: a close posted before the claim does not close it.
func TestV02CloseIsExactAndLater(t *testing.T) {
	const task = "example/app#63"
	claim := ent("CLAIM", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Scope:** x", "- **Base commit:** a1b2c3d")
	closeWith := func(id, at, value string) string {
		return ent("DECISION", id, at, task, "PM", "- **Cites:** CL-20261112T090000Z", "- **Decision:** "+value+", **Person:** PM")
	}
	for _, tc := range []struct{ name, md, want string }{
		{"exact value", claim + closeWith("PM-20261112T100000Z", "2026-11-12T10:00:00Z", "close"), "closed"},
		{"capitalised", claim + closeWith("PM-20261112T100000Z", "2026-11-12T10:00:00Z", "Close"), "open"},
		{"before the claim", closeWith("PM-20261112T080000Z", "2026-11-12T08:00:00Z", "close") + claim, "open"},
	} {
		st := state02(t, tc.md, "2026-11-12T12:00:00Z", entry.Protocol02)
		if got := st.Claims["CL-20261112T090000Z"]; got != tc.want {
			t.Errorf("%s: claim %s, want %s", tc.name, got, tc.want)
		}
	}
}

// The clock (the maintainer's decision of 2026-11-26 on PX72-8), the type
// rule and the boundary (PX72-9): a duration counts from the entry's Time;
// a Check in by on a type other than CLAIM or STATUS sets no deadline; at
// the deadline itself the claim is not yet stale.
func TestV02CheckInByClockTypeAndBoundary(t *testing.T) {
	const task = "example/app#64"
	claimAt := func(id, at, checkIn string) string {
		return ent("CLAIM", id, at, task, "CL", "- **Scope:** x", "- **Base commit:** a1b2c3d", "- **Check in by:** "+checkIn)
	}
	for _, tc := range []struct{ name, md, asOf, want string }{
		{"a duration from the Time, not the earlier Entry ID", claimAt("CL-20261112T060000Z", "2026-11-12T09:00:00Z", "2 hours"), "2026-11-12T10:00:00Z", "open"},
		{"past the deadline from the Time", claimAt("CL-20261112T060000Z", "2026-11-12T09:00:00Z", "2 hours"), "2026-11-12T11:00:01Z", "stale"},
		{"at the deadline", claimAt("CL-20261112T090000Z", "2026-11-12T09:00:00Z", "2 hours"), "2026-11-12T11:00:00Z", "open"},
		{"on a CORRECTION", ent("CLAIM", "CL-20261112T090000Z", "2026-11-12T09:00:00Z", task, "CL", "- **Scope:** x", "- **Base commit:** a1b2c3d") +
			ent("CORRECTION", "CL-20261112T091000Z", "2026-11-12T09:10:00Z", task, "CL", "- **Cites:** CL-20261112T090000Z", "- **Check in by:** 1 minute",
				"- **Original:** a", "- **Corrected:** b", "- **Why:** c", "- **Evidence:** d"), "2026-11-12T12:00:00Z", "open"},
	} {
		st := state02(t, tc.md, tc.asOf, entry.Protocol02)
		if got := st.Claims[strings.Fields(strings.SplitN(tc.md, "Entry ID:** ", 2)[1])[0]]; got != tc.want {
			t.Errorf("%s: claim %s, want %s", tc.name, got, tc.want)
		}
	}
}

// PX72-2: read as 0.1, a verdict that names a suffixed ID is not in a
// recognised form, as on main.
func TestV01VerdictWithASuffixedID(t *testing.T) {
	md := coversCheck("CL-20261112T090000Z", "assertion 1 of CL-20261112T090000Z-12 supported", "assertion 1")
	st := state02(t, md, "2026-11-12T12:00:00Z", entry.Protocol01)
	if !strings.Contains(strings.Join(st.Problems, "\n"), "not in a recognised form") {
		t.Errorf("0.1: want the verdict refused, got %v %v", st.Problems, st.CheckVerdicts)
	}
}
