package links

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkPage(t *testing.T, md string) []string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	return CheckTree(root)
}

// CU48-2: a reference definition inside a block quote or a list item is a
// definition too.
func TestLinks_ReferenceDefinitionInAContainer(t *testing.T) {
	for name, md := range map[string]string{
		"block quote": "# P\n\n> [r1]: missing-quote.md\n",
		"list item":   "# P\n\n- [r1]: missing-list.md\n",
	} {
		if p := checkPage(t, md); len(p) != 1 || !strings.Contains(p[0], "does not resolve") {
			t.Errorf("%s: expected the broken definition to be reported, got %v", name, p)
		}
	}
}

// CU48-3: an HTML comment may run over several lines; a link inside it is
// not a link.
func TestLinks_MultilineCommentHidesLinks(t *testing.T) {
	md := "# P\n\n<!--\n<a href=\"gone.md\">x</a>\n[y](gone-too.md)\n-->\n\n<a href=\"missing.md\">z</a>\n"
	p := checkPage(t, md)
	if len(p) != 1 || !strings.Contains(p[0], "missing.md") {
		t.Fatalf("expected only the link after the comment to be reported, got %v", p)
	}
}

// PX48-4: a multi-line tag in a block quote, and a tag with ">" inside a
// quoted attribute.
func TestLinks_MultilineTagEdgeCases(t *testing.T) {
	quote := checkPage(t, "# P\n\n> <a\n> href=\"missing-q.md\">x</a>\n")
	if len(quote) != 1 || !strings.Contains(quote[0], "README.md:3:") {
		t.Errorf("expected the quoted multi-line link on line 3, got %v", quote)
	}
	attr := checkPage(t, "# P\n\n<a title=\"a > b\"\nhref=\"missing-a.md\">x</a>\n")
	if len(attr) != 1 || !strings.Contains(attr[0], "missing-a.md") {
		t.Errorf("expected the link after a quoted '>' to be reported, got %v", attr)
	}
}

// PX48-5: each link is reported on its own line, and a stray "<a" is not
// carried across a blank line.
func TestLinks_MultilineTagLines(t *testing.T) {
	own := checkPage(t, "# P\n\nOpen <a\nid=\"y\">z</a> and <a href=\"missing-own.md\">q</a>\n")
	if len(own) != 1 || !strings.Contains(own[0], "README.md:4:") {
		t.Errorf("expected the second line's own link on line 4, got %v", own)
	}
	stray := checkPage(t, "# P\n\nA stray <a\n\nhref=\"not-a-link.md\" is prose.\n")
	if len(stray) != 0 {
		t.Errorf("a tag must not be carried across a blank line, got %v", stray)
	}
}
