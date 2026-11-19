package entry

import "testing"

// PX46-15: only the template's own placeholders make the template line; a
// heading whose task or actor merely starts or holds "<" is an entry with an
// unknown type.
func TestEntry_E1_TypeWithPartPlaceholders(t *testing.T) {
	for _, heading := range []string{
		"### TYPE · <not a task · Alice <",
		"### TYPE · <task ID> · Alice",
		"### TYPE · example/app#12 · <actor>",
		"### TYPE · <task ID> · <actor> extra",
	} {
		md := claimA + "\n" + heading + "\n\n- **Entry ID:** CL-20261110T100000Z\n"
		if p := Check(md, Options{}); !hasE(p, "E1") {
			t.Errorf("%q: expected E1, got %v", heading, p)
		}
	}
	for _, line := range []string{"### TYPE · <task ID> · <actor>", "### TYPE · <task ID> · <product> (<model>)"} {
		if p := Check(claimA+"\n"+line+"\n", Options{}); len(p) != 0 {
			t.Errorf("%q is the template line; got %v", line, p)
		}
	}
}

// PX46-16: a fence that starts left of an assertion's text ends the
// assertion's list item, so a Level after it is not that assertion's.
func TestEntry_E7_FenceEndsTheAssertion(t *testing.T) {
	md := fenceHead + "**Assertions**\n\n1. Real claim without level.\n\n~~~\nquoted\n~~~\n\n   - **Level:** reported\n"
	if p := Check(md, Options{}); !hasE(p, "E7") {
		t.Errorf("expected E7 for an assertion whose Level follows a top-level fence, got %v", p)
	}
	// The control: a fence inside the assertion's item keeps it open.
	md = fenceHead + "**Assertions**\n\n1. A claim with a quotation.\n\n   ~~~\n   quoted\n   ~~~\n\n   - **Level:** reported\n"
	if p := Check(md, Options{}); len(p) != 0 {
		t.Errorf("a fence inside the item keeps the assertion open, got %v", p)
	}
}
