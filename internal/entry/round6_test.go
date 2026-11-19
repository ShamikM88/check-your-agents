package entry

import "testing"

// PX46-17: an assertion's text column counts every space after its marker,
// so a fence left of that column ends the item even when the marker is
// followed by more than one space.
func TestEntry_E7_FenceEndsAPaddedAssertion(t *testing.T) {
	md := fenceHead + "**Assertions**\n\n1.   Claim without level.\n\n   ~~~\n   quoted\n   ~~~\n\n   - **Level:** reported\n"
	if p := Check(md, Options{}); !hasE(p, "E7") {
		t.Errorf("expected E7 for an assertion whose Level follows a fence left of its text, got %v", p)
	}
	// The control: a fence indented to the text keeps the item open.
	md = fenceHead + "**Assertions**\n\n1.   A claim with a quotation.\n\n     ~~~\n     quoted\n     ~~~\n\n     - **Level:** reported\n"
	if p := Check(md, Options{}); len(p) != 0 {
		t.Errorf("a fence indented to the text keeps the assertion open, got %v", p)
	}
}

// PX46-18: a placeholder names something; an empty bracket pair is not one.
func TestEntry_E1_EmptyPlaceholders(t *testing.T) {
	for _, heading := range []string{"### TYPE · < > · < >", "### TYPE · <> · <actor>", "### TYPE · <task ID> · < > (< >)"} {
		md := claimA + "\n" + heading + "\n\n- **Entry ID:** CL-20261110T100000Z\n"
		if p := Check(md, Options{}); !hasE(p, "E1") {
			t.Errorf("%q: expected E1, got %v", heading, p)
		}
	}
}
