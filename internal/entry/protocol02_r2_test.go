package entry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Round 2 of the review of #71 (Perplexity).

// PX71-1: read as 0.1, every 0.2 fixture gives exactly the problems main's
// binary gave for it, recorded in testdata/entry/v02/golden01.
func TestV02FixturesUnder01MatchMain(t *testing.T) {
	for _, kind := range []string{"valid", "invalid"} {
		files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "entry", "v02", kind, "*.md"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no %s fixtures: %v", kind, err)
		}
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".md")
			want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "entry", "v02", "golden01", kind+"-"+name+".txt"))
			if err != nil {
				t.Errorf("%s/%s: no golden: %v", kind, name, err)
				continue
			}
			for _, p := range []Protocol{"", Protocol01} {
				got := strings.Join(v02(t, kind, name+".md", p), "\n")
				if w := strings.TrimSpace(strings.ReplaceAll(string(want), "\r\n", "\n")); strings.TrimSpace(got) != w {
					t.Errorf("%s/%s under %q:\n got: %q\nwant: %q", kind, name, p, got, w)
				}
			}
		}
	}
}

// PX71-6: an assertion named twice, and the singular with two numbers, are
// refused.
func TestParseCoversRefusesRepeatsAndTheSingularForSeveral(t *testing.T) {
	const a = "CL-20261110T150000Z"
	for _, in := range []string{"assertions 1 and 1", "assertion 1, assertion 1", "assertion 1 and 3", "assertion 2 of " + a + ", assertion 2 of " + a} {
		if got, ok := ParseCovers(in); ok {
			t.Errorf("ParseCovers(%q) = %v, want refused", in, got)
		}
	}
	for _, in := range []string{"assertions 1 and 3", "assertion 2", "assertions 2", "assertion 1 of " + a + ", assertion 1 of " + a + "-2"} {
		if _, ok := ParseCovers(in); !ok {
			t.Errorf("ParseCovers(%q) refused, want accepted", in)
		}
	}
}

// PX71-2: when every cited entry is in the file and none holds assertions,
// a Covers number names nothing.
func TestV02CoversNumberWithNoHolder(t *testing.T) {
	md := fixture(t, "v02", "valid", "covers.md")
	md = strings.ReplaceAll(md, "\r\n", "\n")
	const one = "- **Cites:** CL-20261110T150000Z\n- **Method:** inspected, **Verdict:** supported at e4f5a6b\n- **Covers:** assertion 2\n"
	if strings.Count(md, one) != 1 {
		t.Fatal("fixture changed")
	}
	md = strings.Replace(md, one, strings.Replace(one, "CL-20261110T150000Z", "CL-20261110T090000Z", 1), 1) // cite the CLAIM
	found := false
	for _, p := range Check(md, Options{Protocol: Protocol02}) {
		if strings.Contains(p, "E11: Covers names assertion 2, but the CHECK cites no entry that holds assertions") {
			found = true
		}
	}
	if !found {
		t.Errorf("want E11 for a number with no holder, got %v", Check(md, Options{Protocol: Protocol02}))
	}
	// A cited entry on another ledger still leaves the number unchecked.
	ext := strings.Replace(md, "- **Cites:** CL-20261110T090000Z\n- **Method:** inspected, **Verdict:** supported at e4f5a6b\n- **Covers:** assertion 2\n",
		"- **Cites:** CL-20261110T090000Z, ZZ-20261110T090000Z\n- **Method:** inspected, **Verdict:** supported at e4f5a6b\n- **Covers:** assertion 2\n", 1)
	for _, p := range Check(ext, Options{Protocol: Protocol02, AllowExternalCites: true}) {
		if strings.Contains(p, "E11") {
			t.Errorf("an external cited entry: want no E11, got %v", p)
		}
	}
}

// The maintainer's decision of 2026-11-26 (PX72-8): a duration counts from
// the posting time when it is known.
func TestCheckInByDeadlineFromThePostingTime(t *testing.T) {
	posted := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	d, err := CheckInByDeadlineFrom("2 hours", "CL-20261110T090000Z", posted)
	if err != nil || !d.Equal(posted.Add(2*time.Hour)) {
		t.Errorf("from the posting time: got %v, %v", d, err)
	}
	d, err = CheckInByDeadlineFrom("2 hours", "CL-20261110T090000Z", time.Time{})
	if err != nil || !d.Equal(time.Date(2026, 11, 10, 11, 0, 0, 0, time.UTC)) {
		t.Errorf("from the Entry ID time: got %v, %v", d, err)
	}
	if _, err := CheckInByDeadlineFrom("2026-11-10T08:00:00Z", "CL-20261110T090000Z", posted); err == nil {
		t.Error("a UTC time before the Entry ID time: want refused")
	}
}

// Round 3 (Perplexity): PX71-10, no cap but an overflow guard; PX71-15, the
// number and the unit agree.
func TestCheckInByDurationsRound3(t *testing.T) {
	for _, tc := range []struct {
		in string
		ok bool
	}{
		{"100001 minutes", true},
		{"100000 days", true},
		{"1 hour", true},
		{"2 hours", true},
		{"1 hours", false},
		{"2 hour", false},
		{"99999999999999 days", false},
	} {
		if _, err := CheckInByDeadline(tc.in, "CL-20261110T090000Z"); (err == nil) != tc.ok {
			t.Errorf("%q: err = %v, want ok=%v", tc.in, err, tc.ok)
		}
	}
}

// PX71-14: a number named twice once an unqualified one is read against its
// entry.
func TestV02CoversRepeatAfterResolving(t *testing.T) {
	md := strings.ReplaceAll(fixture(t, "v02", "valid", "covers.md"), "\r\n", "\n")
	const one = "- **Covers:** assertion 2\n"
	if strings.Count(md, one) != 1 {
		t.Fatal("fixture changed")
	}
	md = strings.Replace(md, one, "- **Covers:** assertion 2, assertion 2 of CL-20261110T150000Z\n", 1)
	found := false
	for _, p := range Check(md, Options{Protocol: Protocol02}) {
		if strings.Contains(p, "E11: Covers names assertion 2 of CL-20261110T150000Z twice") {
			found = true
		}
	}
	if !found {
		t.Errorf("want E11 for the repeat, got %v", Check(md, Options{Protocol: Protocol02}))
	}
}

// PX71-20: the overflow guard's exact boundary in days.
func TestCheckInByOverflowBoundary(t *testing.T) {
	if _, err := CheckInByDeadline("106751 days", "CL-20261110T090000Z"); err != nil {
		t.Errorf("106751 days: want accepted, got %v", err)
	}
	if _, err := CheckInByDeadline("106752 days", "CL-20261110T090000Z"); err == nil {
		t.Error("106752 days: want refused")
	}
}
