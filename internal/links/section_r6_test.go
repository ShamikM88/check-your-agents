package links

import "testing"

// Review round 6: link targets are read from what a reader sees, with
// comments and code spans in source order (PX44-11, PX44-12, PX44-13,
// CG44-2, and CG48-6 and PX48-18, raised on #48, whose anchors this reader
// supplies once both merge).
func TestAnchors_R6(t *testing.T) {
	for name, c := range map[string]struct {
		md, frag string
		want     bool
	}{
		"comment opener in indented code":      {"# R\n\nText.\n\n    <!--\n\n### Shown\n", "shown", true},
		"anchor in a quote's indented code":    {"# R\n\n>     <a name=\"evidence\"></a>\n", "evidence", false},
		"backtick inside a comment":            {"# R\n\n<!-- ` --> `\n\n## Shown\n", "shown", true},
		"anchor after a comment closes":        {"# R\n\n<!--\nold --> <a id=\"shown\"></a>\n", "shown", true},
		"anchor after a backtick in a comment": {"# R\n\n<!-- ` --> <a name=\"shown\"></a> `\n", "shown", true},
		"comment at a heading's end":           {"# R\n\n## Visible <!-- hidden words -->\n\nbody\n", "visible", true},
		"comment right after a heading":        {"# R\n\n## Real<!-- comment -->\n", "real", true},
		"id and name on one tag, the id":       {"# R\n\n<a id=\"one\" name=\"two\"></a>\n", "one", true},
		"id and name on one tag, the name":     {"# R\n\n<a id=\"one\" name=\"two\"></a>\n", "two", true},
	} {
		if got := hasAnchor(c.md, c.frag); got != c.want {
			t.Errorf("%s: hasAnchor(#%s) = %v, want %v", name, c.frag, got, c.want)
		}
	}
	if _, ok := Section("# R\n\n## Visible <!-- hidden words -->\n\nbody\n", "visible"); !ok {
		t.Error("a heading's comment is not part of its name, so #visible names the section")
	}
}
