package links

import (
	"strings"
	"testing"
)

// PX48-7: a character whose lower case has another byte length (the Kelvin
// sign, U+212A) must not shift the tag offsets or panic.
func TestLinks_UnicodeBeforeAndInATag(t *testing.T) {
	p := checkPage(t, "# P\n\nK <a href=\"missing.md\" title=\"K\">x</a> K <A HREF=\"missing-2.md\">y</a>\n")
	all := strings.Join(p, "\n")
	if len(p) != 2 || !strings.Contains(all, `"missing.md"`) || !strings.Contains(all, `"missing-2.md"`) {
		t.Fatalf("expected both broken links reported, got %v", p)
	}
}

// PX48-8: href is read as an attribute of the tag, never from inside
// another attribute's quoted value.
func TestLinks_HrefInsideAnotherAttribute(t *testing.T) {
	if p := checkPage(t, "# P\n\n<a title=\"pretend href='missing-decoy.md'\" href=\"README.md\">x</a>\n"); len(p) != 0 {
		t.Errorf("expected the real target, README.md, to be checked and pass, got %v", p)
	}
	if p := checkPage(t, "# P\n\n<a title='a \"quoted\" word' href=missing-bare.md>x</a>\n"); len(p) != 1 || !strings.Contains(p[0], "missing-bare.md") {
		t.Errorf("expected the unquoted href to be read, got %v", p)
	}
}

// PX48-9: a fence line inside an HTML comment does not open a fence, so
// the comment still ends and a link after it is checked.
func TestLinks_FenceInsideAComment(t *testing.T) {
	p := checkPage(t, "# P\n\n<!--\n```\n-->\n\n[x](missing-after.md)\n")
	if len(p) != 1 || !strings.Contains(p[0], "missing-after.md") {
		t.Fatalf("expected the link after the comment to be reported, got %v", p)
	}
}

// PX48-10: five spaces after a list marker make indented code, so a
// definition there is not a link.
func TestLinks_ReferenceDefinitionInIndentedCode(t *testing.T) {
	if p := checkPage(t, "# P\n\n-     [ref]: missing-code.md\n"); len(p) != 0 {
		t.Errorf("a definition in indented code is not a link, got %v", p)
	}
}

// PX48-12: a line that closes one comment, shows a link and opens another
// comment shows that link.
func TestLinks_LinkBetweenTwoComments(t *testing.T) {
	p := checkPage(t, "# P\n\n<!--\nold --> <a href=\"missing-between.md\">real</a> <!-- new\n-->\n")
	if len(p) != 1 || !strings.Contains(p[0], "missing-between.md") {
		t.Fatalf("expected the link between the comments to be reported, got %v", p)
	}
}

// PX48-13: an empty block-quote line ends the paragraph, so a tag is not
// carried past it.
func TestLinks_EmptyQuoteLineEndsACarriedTag(t *testing.T) {
	if p := checkPage(t, "# P\n\n> A stray <a\n>\n> href=\"missing-not-a-link.md\"> text\n"); len(p) != 0 {
		t.Errorf("a tag must not be carried past an empty quote line, got %v", p)
	}
}
