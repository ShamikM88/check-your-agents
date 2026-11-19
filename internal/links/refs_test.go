package links

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Reference-style links and HTML links used to be skipped, so a broken one
// passed (#40, CL-19).
func TestLinks_ReferenceAndHTMLLinks(t *testing.T) {
	root := t.TempDir()
	md := "# Page\n\n" +
		"[a reference link][r1] and [a good one][r2].\n\n" +
		"<a href=\"missing-two.md\">an HTML link</a> and <a href=\"README.md\">a good one</a>.\n\n" +
		"`[r9]: in-a-code-span.md` is not a definition.\n\n" +
		"[r1]: missing-one.md\n" +
		"[r2]: README.md \"a title\"\n" +
		"[r3]: https://example.org/\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(CheckTree(root), "\n")
	for _, want := range []string{`"missing-one.md" does not resolve`, `"missing-two.md" does not resolve`} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %s, got:\n%s", want, got)
		}
	}
	if n := len(CheckTree(root)); n != 2 {
		t.Errorf("expected exactly the two broken links, got %d:\n%s", n, got)
	}
}

// PX48-1: a footnote definition, `[^1]: text`, is not a link.
func TestLinks_FootnoteIsNotALink(t *testing.T) {
	root := t.TempDir()
	md := "# Page\n\nA claim.[^1]\n\n[^1]: A footnote, not a file.\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	if p := CheckTree(root); len(p) != 0 {
		t.Fatalf("expected a footnote to pass, got %v", p)
	}
}

// CG48-1: an HTML link may put `<a` and `href=` on different lines.
func TestLinks_MultilineHTMLLink(t *testing.T) {
	root := t.TempDir()
	md := "# Page\n\n<a\n  href=\"missing.md\">broken</a>\n\n<a class=\"x\"\n   href=\"README.md\">good</a>\n\n`<a` in a code span\nhref=\"not-a-link.md\" is prose.\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	p := CheckTree(root)
	if len(p) != 1 || !strings.Contains(p[0], `"missing.md" does not resolve`) || !strings.Contains(p[0], "README.md:3:") {
		t.Fatalf("expected one problem for the broken multi-line link, on line 3, got %v", p)
	}
}
