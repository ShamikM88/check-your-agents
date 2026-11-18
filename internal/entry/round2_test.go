package entry

import (
	"strings"
	"testing"
)

func hasE(problems []string, parts ...string) bool {
	for _, p := range problems {
		ok := true
		for _, part := range parts {
			if !strings.Contains(p, part) {
				ok = false
			}
		}
		if ok {
			return true
		}
	}
	return false
}

const nearMiss = "## CLAIM - example/app#13 - Claude Code (m1)\n\n- **Entry ID:** CL-20261110T100000Z\n"

// PX46-6: a fence that never closes quotes nothing. The near-miss heading
// after it is still reported.
func TestEntry_E1_UnclosedFenceDoesNotHideANearMiss(t *testing.T) {
	md := claimA + "\n\n```\n\n" + nearMiss
	if p := Check(md, Options{}); !hasE(p, "E1", "not in the form") {
		t.Fatalf("expected E1 for the near-miss heading after an unclosed fence, got %v", p)
	}
}

// PX46-7: a fence that wraps entries (an exported ledger, an evidence file)
// is not a quotation. A near-miss heading inside it is reported.
func TestEntry_E1_NearMissInAFenceOfEntries(t *testing.T) {
	md := "```\n" + claimA + "\n#### STATUS · example/app#12 · Claude Code (m1)\n\n- **Entry ID:** CL-20261109T110000Z\n```\n"
	if p := Check(md, Options{}); !hasE(p, "E1", "not in the form") {
		t.Fatalf("expected E1 for the near-miss heading in a fence of entries, got %v", p)
	}
}

// CU44-3, CU46-1: --allow-external-cites waives where a cited entry is, not
// what a citation looks like.
func TestEntry_E9_ExternalCitesStillCheckTheForm(t *testing.T) {
	prose := strings.Replace(claimA, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Cites:** the earlier claim", 1)
	if p := Check(prose, Options{AllowExternalCites: true}); !hasE(p, "E9", "not a well-formed entry ID") {
		t.Errorf("expected E9 for a prose Cites with external citations allowed, got %v", p)
	}
	external := strings.Replace(claimA, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Cites:** CL-20261101T090000Z", 1)
	if p := Check(external, Options{AllowExternalCites: true}); len(p) != 0 {
		t.Errorf("a well-formed entry ID outside the file must pass with the option, got %v", p)
	}
	sup := strings.Replace(claimA, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Supersedes:** my earlier claim", 1)
	if p := Check(sup, Options{AllowExternalCites: true}); !hasE(p, "E9", "Supersedes") {
		t.Errorf("expected E9 for a prose Supersedes with external citations allowed, got %v", p)
	}
}

// CU46-3: a Supersedes names an earlier entry: not the entry itself, and
// not one that comes after it.
func TestEntry_E9_SupersedesAnEarlierEntry(t *testing.T) {
	second := strings.Replace(claimA, "CL-20261110T090000Z", "CL-20261110T100000Z", 1)
	self := claimA + "\n" + strings.Replace(second, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Supersedes:** CL-20261110T100000Z", 1)
	if p := Check(self, Options{}); !hasE(p, "E9", "Supersedes") {
		t.Errorf("expected E9 for an entry that supersedes itself, got %v", p)
	}
	later := strings.Replace(claimA, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Supersedes:** CL-20261110T100000Z", 1) + "\n" + second
	if p := Check(later, Options{}); !hasE(p, "E9", "Supersedes") {
		t.Errorf("expected E9 for a Supersedes that names a later entry, got %v", p)
	}
	earlier := claimA + "\n" + strings.Replace(second, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Supersedes:** CL-20261110T090000Z", 1)
	if p := Check(earlier, Options{}); len(p) != 0 {
		t.Errorf("a Supersedes that names an earlier entry must pass, got %v", p)
	}
}

// PX46-9: UnclosedFence returns the closer for the fence that is open,
// whatever its character and length.
func TestEntry_UnclosedFence(t *testing.T) {
	for md, want := range map[string]string{
		"text\n```text\nquoted\n":        "```",
		"text\n~~~~\nquoted\n":           "~~~~",
		"text\n````\n```\nquoted\n":      "````",
		"text\n```\nquoted\n```\nmore\n": "",
		"no fence at all\n":              "",
	} {
		if got := UnclosedFence(md); got != want {
			t.Errorf("UnclosedFence(%q) = %q, want %q", md, got, want)
		}
	}
}
