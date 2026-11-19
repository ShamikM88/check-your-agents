package entry

import (
	"strings"
	"testing"
)

// PX46-12: only the template's placeholder line is exempt: TYPE as the type
// and placeholders for the task and the actor. A real task and actor under
// TYPE is an unknown type, and reported.
func TestEntry_E1_TypeWordWithARealTask(t *testing.T) {
	md := claimA + "\n### TYPE · example/demo#1 · Demo\n\n- **Entry ID:** CL-20261110T100000Z\n"
	if p := Check(md, Options{}); !hasE(p, "E1") {
		t.Errorf("expected E1 for TYPE with a real task and actor, got %v", p)
	}
	for _, line := range []string{"### TYPE · <task ID> · <actor>", "### TYPE · <task ID> · <product> (<model>)"} {
		if n := TopLevelHeadings(line + "\n"); n != 0 {
			t.Errorf("%q is the template line, not an entry; got %d", line, n)
		}
	}
}

// PX46-13: separators and any white space, a non-breaking space included,
// still name no entry.
func TestEntry_E9_UnicodeSeparatorsOnly(t *testing.T) {
	release := "### RELEASE · example/app#12 · Claude Code (m1)\n\n- **Entry ID:** CL-20261110T100000Z\n- **Task ID:** example/app#12\n- **Type:** RELEASE\n- **Actor:** Claude Code, model m1 (self-declared)\n- **Cites:** , ;\n- **Note:** giving way.\n"
	if p := Check(claimA+"\n"+release, Options{AllowExternalCites: true}); !hasE(p, "E9", "Cites") {
		t.Errorf("expected E9 for a Cites of separators and a non-breaking space, got %v", p)
	}
}

// PX44-9: a field written inside a fenced quotation is quoted text, not the
// entry's own field.
func TestEntry_FieldInsideAFenceIsNotAField(t *testing.T) {
	md := strings.Replace(claimA, "- **Scope:** src/date.ts\n", "", 1) + "- **Note:** the old text said:\n\n```\n- **Scope:** quoted\n```\n"
	if p := Check(md, Options{}); !hasE(p, "E6", "Scope") {
		t.Errorf("expected E6 for a CLAIM whose only Scope is quoted in a fence, got %v", p)
	}
}
