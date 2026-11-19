package links

import (
	"strings"
	"testing"
)

// CU44-1: the fragment is compared after decoding %-escapes, as hasAnchor
// and GitHub do.
func TestSection_PercentEncodedFragment(t *testing.T) {
	md := "# Results\n\n## Café run 1\n\nthe entries\n\n## Other\n"
	got, ok := Section(md, "caf%C3%A9-run-1")
	if !ok || !strings.Contains(got, "the entries") {
		t.Fatalf("expected the section under the encoded anchor, got %q, %v", got, ok)
	}
}

// CU44-2: every heading form the links check accepts names a section:
// setext, and ATX inside a block quote or a list item. The section ends at
// the next heading of the same or a higher level, in any form.
func TestSection_EveryHeadingForm(t *testing.T) {
	md := "# Results\n\nSetext run\n----------\n\nsetext body\n\n> ## Quoted run\n\nquoted body\n\n- ## Listed run\n\nlisted body\n\nNext\n----\n\nafter\n"
	for frag, want := range map[string]string{
		"setext-run": "setext body",
		"quoted-run": "quoted body",
		"listed-run": "listed body",
	} {
		got, ok := Section(md, frag)
		if !ok || !strings.Contains(got, want) {
			t.Errorf("%s: expected a section holding %q, got %q, %v", frag, want, got, ok)
			continue
		}
		if strings.Contains(got, "after") {
			t.Errorf("%s: the section runs past the next heading: %q", frag, got)
		}
	}
	// Anchors agree with the links check: whatever hasAnchor accepts,
	// Section finds.
	for _, frag := range []string{"results", "setext-run", "quoted-run", "listed-run", "next"} {
		if !hasAnchor(md, frag) {
			t.Fatalf("test setup: hasAnchor does not accept %q", frag)
		}
		if _, ok := Section(md, frag); !ok {
			t.Errorf("hasAnchor accepts %q but Section does not find it", frag)
		}
	}
}

// PX44-6: a setext heading inside a block quote names a section.
func TestSection_SetextInABlockQuote(t *testing.T) {
	md := "# R\n\n> Evidence\n> --------\n>\n> the body\n\n## Next\n"
	if got, ok := Section(md, "evidence"); !ok || !strings.Contains(got, "the body") {
		t.Fatalf("expected the quoted setext heading's section, got %q, %v", got, ok)
	}
	if !hasAnchor(md, "evidence") {
		t.Fatal("hasAnchor must accept it too")
	}
}

// PX44-5: an explicit HTML anchor is a link target, not a section: Section
// reads headings only, and the docs say so.
func TestSection_ExplicitAnchorIsNotASection(t *testing.T) {
	md := "# R\n\n<a id=\"run\"></a>\n\n## Evidence\n\nbody\n"
	if !hasAnchor(md, "run") {
		t.Fatal("test setup: hasAnchor must accept the explicit anchor")
	}
	if _, ok := Section(md, "run"); ok {
		t.Error("an explicit anchor must not name a section")
	}
}

// PX44-8: a list item's paragraph and its indented underline are one
// heading; a quote line followed by a new list item is not.
func TestSection_ContainerKinds(t *testing.T) {
	if got, ok := Section("# R\n\n- Evidence\n  --------\n\n  the body\n\n## Next\n", "evidence"); !ok || !strings.Contains(got, "the body") {
		t.Errorf("expected the list item's setext heading to name a section, got %q, %v", got, ok)
	}
	if _, ok := Section("# R\n\n> Evidence\n- ----\n\nbody\n", "evidence"); ok {
		t.Error("a quote line followed by a list item is not a setext heading")
	}
}
