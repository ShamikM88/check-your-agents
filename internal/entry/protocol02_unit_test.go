package entry

import (
	"strings"
	"testing"
)

func TestParseCovers(t *testing.T) {
	a, b := "CL-20261110T150000Z", "CL-20261110T120000Z-2"
	for _, tc := range []struct {
		in   string
		want []CoverRef
	}{
		{"assertion 2", []CoverRef{{2, ""}}},
		{"assertions 1 and 3", []CoverRef{{1, ""}, {3, ""}}},
		{"assertions 1, 2 and 3", []CoverRef{{1, ""}, {2, ""}, {3, ""}}},
		{"assertion 2 of " + a, []CoverRef{{2, a}}},
		{"assertion 2 of " + a + ", assertion 1 of " + b, []CoverRef{{2, a}, {1, b}}},
		{"assertions 1 and 2 of " + b + " and assertion 3 of " + a, []CoverRef{{1, b}, {2, b}, {3, a}}},
		{"assertion 2 of CL-20261110T150000Z-20", []CoverRef{{2, "CL-20261110T150000Z-20"}}},
		{"assertion 1 of CL-20261110T150000Z-200, assertion 2 of CL-20261110T150000Z-13", []CoverRef{{1, "CL-20261110T150000Z-200"}, {2, "CL-20261110T150000Z-13"}}},
	} {
		got, ok := ParseCovers(tc.in)
		if !ok || len(got) != len(tc.want) {
			t.Errorf("ParseCovers(%q) = %v, %v; want %v", tc.in, got, ok, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("ParseCovers(%q)[%d] = %v, want %v", tc.in, i, got[i], tc.want[i])
			}
		}
	}
	for _, in := range []string{"", "1 and 3", "assertion", "assertion one", "assertion 0", "assertions 1 and", "the first one", "assertion 2 of", "assertion 2 of CL-1", "assertion 1 extra"} {
		if got, ok := ParseCovers(in); ok {
			t.Errorf("ParseCovers(%q) = %v, want refused", in, got)
		}
	}
}

func TestParseCheckInBy(t *testing.T) {
	own := "CL-20261110T090000Z"
	for _, tc := range []struct {
		in string
		ok bool
	}{
		{"2026-11-10T18:00:00Z", true},
		{"2026-11-10T09:00:00Z", true},
		{"90 minutes", true},
		{"1 minute", true},
		{"6 hours", true},
		{"1 hour", true},
		{"2 days", true},
		{"2026-11-10T08:59:59Z", false},
		{"2026-11-10T18:00:00+01:00", false},
		{"2026-11-10 18:00", false},
		{"0 minutes", false},
		{"-3 hours", false},
		{"6 hours (or so)", false},
		{"6h", false},
		{"", false},
	} {
		_, err := CheckInByDeadline(tc.in, own)
		if (err == nil) != tc.ok {
			t.Errorf("CheckInByDeadline(%q): err = %v, want ok=%v", tc.in, err, tc.ok)
		}
	}
}

// An entry cited twice is one entry: an unqualified Covers still names its
// assertion (RV71-2).
func TestV02CoversWithAnEntryCitedTwice(t *testing.T) {
	md := fixture(t, "v02", "valid", "covers.md")
	const one = "- **Cites:** CL-20261110T150000Z\n- **Method:** inspected, **Verdict:** supported at e4f5a6b\n- **Covers:** assertion 2\n"
	n := strings.Count(strings.ReplaceAll(md, "\r\n", "\n"), one)
	if n != 1 {
		t.Fatalf("fixture: want the one unqualified Covers, found %d", n)
	}
	md = strings.Replace(strings.ReplaceAll(md, "\r\n", "\n"), one, strings.Replace(one, "CL-20261110T150000Z", "CL-20261110T150000Z, CL-20261110T150000Z", 1), 1)
	if p := Check(md, Options{Protocol: Protocol02}); len(p) != 0 {
		t.Errorf("want no problem, got %v", p)
	}
}
