package links

import (
	"strings"
	"testing"
)

// PX48-14, CG48-5: comments and code spans are read in source order, so a
// backtick inside a comment does not pair with one outside it and hide the
// links between them.
func TestLinks_BacktickInsideACommentPairsWithNothing(t *testing.T) {
	for name, c := range map[string]struct {
		page string
		want []string
	}{
		"comment open from the line before": {
			"# P\n\nIntro <!--\nold ` --> <a href=\"missing-r5a.md\">real</a> `\n\n[also](missing-r5b.md)\n",
			[]string{"missing-r5a.md", "missing-r5b.md"},
		},
		"two comments on one line": {
			"# P\n\n<!-- ` --> [missing](missing-r5c.md) ` <!-- tail -->\n",
			[]string{"missing-r5c.md"},
		},
	} {
		p := strings.Join(checkPage(t, c.page), "\n")
		for _, w := range c.want {
			if !strings.Contains(p, w) {
				t.Errorf("%s: expected %s to be reported, got %q", name, w, p)
			}
		}
	}
	// The controls: a link inside a code span, or inside a comment, is not
	// a link, and `<!--` inside a code span opens no comment.
	if p := checkPage(t, "# P\n\nSee `[x](missing-r5d.md)` and <!-- [y](missing-r5e.md) -->.\n"); len(p) != 0 {
		t.Errorf("links in a code span or a comment are not links, got %v", p)
	}
	if p := checkPage(t, "# P\n\nType `<!--` to start a comment. [z](missing-r5f.md)\n"); len(p) != 1 || !strings.Contains(p[0], "missing-r5f.md") {
		t.Errorf("`<!--` in a code span opens no comment, got %v", p)
	}
}

// PX48-15: a bare list marker is an empty list item, which ends a tag still
// open.
func TestLinks_BareListMarkerEndsACarriedTag(t *testing.T) {
	for _, page := range []string{
		"# P\n\n- A stray <a\n-\n- href=\"missing-r5g.md\"> text\n",
		"# P\n\n1. A stray <a\n2.\n3. href=\"missing-r5g.md\"> text\n",
	} {
		if p := checkPage(t, page); len(p) != 0 {
			t.Errorf("a tag must not be carried past an empty list item, got %v in %q", p, page)
		}
	}
}
