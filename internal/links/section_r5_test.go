package links

import (
	"strings"
	"testing"
)

// PX44-10: four spaces past a container's content start indented code, so
// a code line and the underline after it are not a setext heading.
func TestSection_IndentedCodeInAContainer(t *testing.T) {
	for name, md := range map[string]string{
		"list item":   "# R\n\n- intro\n\n      Evidence\n  ----\n",
		"block quote": "# R\n\n> intro\n>\n>     Evidence\n> ----\n",
	} {
		if _, ok := Section(md, "evidence"); ok {
			t.Errorf("%s: indented code followed by an underline is not a heading", name)
		}
	}
	// The control: a list item's paragraph and its underline still are.
	if _, ok := Section("# R\n\n- intro\n\n  Evidence\n  ----\n\n  body\n", "evidence"); !ok {
		t.Error("a list item's paragraph underlined in the item is a setext heading")
	}
}

// CG48-4, PX48-16: a heading inside an HTML comment is hidden, so it names
// no anchor and no section.
func TestSection_HeadingInsideAComment(t *testing.T) {
	for name, md := range map[string]string{
		"own lines":       "# R\n\n<!--\n## Hidden anchor\n-->\n",
		"opened in text":  "# R\n\nText <!-- open\n## Hidden anchor\n-->\n",
		"setext":          "# R\n\n<!--\nHidden anchor\n---\n-->\n",
		"explicit anchor": "# R\n\n<!--\n<a name=\"hidden-anchor\"></a>\n-->\n",
	} {
		if hasAnchor(md, "hidden-anchor") {
			t.Errorf("%s: a heading or anchor inside a comment is not a link target", name)
		}
		if _, ok := Section(md, "hidden-anchor"); ok {
			t.Errorf("%s: a heading inside a comment does not name a section", name)
		}
	}
	// The controls: a heading after a closed comment, and a code span
	// holding `<!--`, are read.
	md := "# R\n\n<!-- note -->\n\n## Shown\n\nSee `<!--` here.\n\n## Also shown\n"
	for _, frag := range []string{"shown", "also-shown"} {
		if !hasAnchor(md, frag) {
			t.Errorf("expected #%s to be a link target in %q", frag, md)
		}
	}
	if got, ok := Section(md, "shown"); !ok || !strings.Contains(got, "here") {
		t.Errorf("expected the section after a closed comment, got %q, %v", got, ok)
	}
}
