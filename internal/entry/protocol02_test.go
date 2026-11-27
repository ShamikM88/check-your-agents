package entry

import (
	"strings"
	"testing"
)

// The 0.2 entry rules (#67): D1 Check in by (E10), D7 Covers (E11) and the
// D11 Entry ID suffix (E2, E9). Each applies only when the ledger is read as
// 0.2; the same input read as 0.1 is checked as before.

func v02(t *testing.T, kind, name string, p Protocol) []string {
	t.Helper()
	return problemsFor(t, []string{"v02", kind, name}, Options{Protocol: p})
}

func TestV02ValidFixturesPass(t *testing.T) {
	for _, name := range []string{"check-in-by.md", "covers.md", "suffix.md"} {
		if problems := v02(t, "valid", name, Protocol02); len(problems) != 0 {
			t.Errorf("%s under 0.2: want no problem, got:\n%s", name, strings.Join(problems, "\n"))
		}
	}
}

func TestV02InvalidFixturesFail(t *testing.T) {
	for _, tc := range []struct {
		name, rule, want string
	}{
		{"check-in-by-before-entry-time.md", "E10", "before the entry's own time"},
		{"check-in-by-malformed.md", "E10", "not a UTC time"},
		{"check-in-by-zero-duration.md", "E10", "not a UTC time"},
		{"check-in-by-on-outcome.md", "E10", "only on a CLAIM or STATUS"},
		{"covers-no-such-assertion.md", "E11", "assertion 4"},
		{"covers-no-such-assertion-qualified.md", "E11", "assertion 3"},
		{"covers-unqualified-with-several-entries.md", "E11", "names each assertion with its entry"},
		{"covers-entry-not-cited.md", "E11", "does not cite"},
		{"covers-malformed.md", "E11", "not a list of assertions"},
		{"suffix-one.md", "E2", "-1"},
		{"suffix-leading-zero.md", "E2", "-02"},
		{"suffix-cite-not-a-prefix.md", "E9", "CL-20261110T090000Z-2 is not in this file"},
	} {
		problems := v02(t, "invalid", tc.name, Protocol02)
		found := false
		for _, p := range problems {
			if strings.Contains(p, tc.rule+":") && strings.Contains(p, tc.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s under 0.2: want a %s problem containing %q, got:\n%s", tc.name, tc.rule, tc.want, strings.Join(problems, "\n"))
		}
	}
}

// Under 0.1, Check in by and Covers are labels the check does not know, so
// they are ignored as before, and a suffixed Entry ID fails E2 as before.
func TestV02RulesDoNotApplyUnder01(t *testing.T) {
	cases := map[string][]string{
		"valid": {"check-in-by.md", "covers.md"},
		"invalid": {
			"check-in-by-before-entry-time.md", "check-in-by-malformed.md", "check-in-by-zero-duration.md",
			"check-in-by-on-outcome.md", "covers-no-such-assertion.md", "covers-no-such-assertion-qualified.md",
			"covers-unqualified-with-several-entries.md", "covers-entry-not-cited.md", "covers-malformed.md",
		},
	}
	for kind, names := range cases {
		for _, name := range names {
			for _, p := range []Protocol{"", Protocol01} {
				if problems := v02(t, kind, name, p); len(problems) != 0 {
					t.Errorf("%s/%s under %q: want 0.1's result, no problem, got:\n%s", kind, name, p, strings.Join(problems, "\n"))
				}
			}
		}
	}
	for _, f := range [][2]string{{"valid", "suffix.md"}, {"invalid", "suffix-one.md"}, {"invalid", "suffix-leading-zero.md"}} {
		if problems := v02(t, f[0], f[1], Protocol01); !hasRule(problems, "E2") {
			t.Errorf("%s under 0.1: want E2 for the suffixed IDs, got %v", f[1], problems)
		}
	}
}

// A suffixed ID is a whole ID: CL-…Z-2 never stands for CL-…Z, nor the
// other way round.
func TestV02SuffixIsAWholeID(t *testing.T) {
	problems := v02(t, "invalid", "suffix-cite-not-a-prefix.md", Protocol02)
	if len(problems) != 1 {
		t.Errorf("want exactly the one E9 problem, got:\n%s", strings.Join(problems, "\n"))
	}
}
