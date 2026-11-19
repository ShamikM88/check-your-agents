package entry

import (
	"strings"
	"testing"
)

// CU46-4: a "<" anywhere on a line used to switch the near-miss rule off.
// Only the template's own placeholder line, whose TYPE is the word TYPE,
// is exempt.
func TestEntry_E1_NearMissWithAnAngleBracket(t *testing.T) {
	md := claimA + "\n#### OUTCOME · example/app#12 · <actor>\n\n- **Entry ID:** CL-20261110T100000Z\n"
	if p := Check(md, Options{}); !hasE(p, "E1", "not in the form") {
		t.Fatalf("expected E1 for a near-miss heading holding '<', got %v", p)
	}
	if n := TopLevelHeadings("### FOO · x · <actor>\n"); n != 1 {
		t.Errorf("an unknown TYPE with '<' is still an entry heading to count, got %d", n)
	}
	if n := TopLevelHeadings("### TYPE · <task ID> · <actor>\n"); n != 0 {
		t.Errorf("the template's placeholder line is not an entry, got %d", n)
	}
}

// PX46-11, CU46-6: a Cites or Supersedes that holds only separators names
// no entry at all.
func TestEntry_E9_SeparatorsOnly(t *testing.T) {
	release := "### RELEASE · example/app#12 · Claude Code (m1)\n\n- **Entry ID:** CL-20261110T100000Z\n- **Task ID:** example/app#12\n- **Type:** RELEASE\n- **Actor:** Claude Code, model m1 (self-declared)\n- **Cites:** ,;\n- **Note:** giving way.\n"
	for _, opt := range []Options{{}, {AllowExternalCites: true}} {
		if p := Check(claimA+"\n"+release, opt); !hasE(p, "E9", "Cites") {
			t.Errorf("external=%v: expected E9 for a Cites of separators only, got %v", opt.AllowExternalCites, p)
		}
	}
	sup := strings.Replace(claimA, "- **Base commit:** a1b2c3d", "- **Base commit:** a1b2c3d\n- **Supersedes:** ;", 1)
	if p := Check(sup, Options{AllowExternalCites: true}); !hasE(p, "E9", "Supersedes") {
		t.Errorf("expected E9 for a Supersedes of separators only, got %v", p)
	}
}

// PX46-10: NearMisses reports the near-miss headings of one text on its
// own, so a ledger comment's unclosed fence can be judged before the
// comments are joined.
func TestEntry_NearMisses(t *testing.T) {
	md := claimA + "\n~~~\n## STATUS · example/app#12 · Claude Code (m1)\n"
	if p := NearMisses(md); len(p) != 1 || !strings.Contains(p[0], "E1") {
		t.Fatalf("expected one E1 near-miss inside the unclosed fence, got %v", p)
	}
}
