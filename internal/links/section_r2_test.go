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
