package links

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue #30: a link may carry an anchor. The fragment is removed before the
// file lookup, and for a Markdown target it must match a heading.

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestLinks_Anchors(t *testing.T) {
	other := "# Other\n\n## Section\n\n## Dup\n\n## Dup\n\n## Check 11: agent-run results (`results`)\n\n## What it runs (4 commands)\n\n```\n## Not a heading\n```\n"
	cases := []struct {
		name    string
		readme  string
		wantErr string // empty: the tree must pass
	}{
		{"an existing anchor in another page", "[x](docs/other.md#section)\n", ""},
		{"a repeated heading's second slug", "[x](docs/other.md#dup-1)\n", ""},
		{"a heading with code and punctuation", "[x](docs/other.md#check-11-agent-run-results-results)\n", ""},
		{"a heading with parentheses and digits", "[x](docs/other.md#what-it-runs-4-commands)\n", ""},
		{"a missing anchor names the anchor", "[x](docs/other.md#nope)\n", `anchor "nope"`},
		{"a heading inside a fence is not an anchor", "[x](docs/other.md#not-a-heading)\n", `anchor "not-a-heading"`},
		{"a missing file with an anchor still fails", "[x](docs/gone.md#section)\n", "does not resolve"},
		{"a same-page anchor", "# Title\n\n## Here\n\n[x](#here)\n", ""},
		{"a missing same-page anchor", "# Title\n\n[x](#nowhere)\n", `anchor "nowhere"`},
		{"an anchor on a file that is not Markdown", "[x](docs/data.json#whatever)\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := tree(t, map[string]string{"README.md": c.readme, "docs/other.md": other, "docs/data.json": "{}"})
			p := strings.Join(CheckTree(root), "\n")
			if c.wantErr == "" && p != "" {
				t.Fatalf("expected no problem, got %s", p)
			}
			if c.wantErr != "" && !strings.Contains(p, c.wantErr) {
				t.Fatalf("expected a problem containing %q, got %q", c.wantErr, p)
			}
		})
	}
}

// Review of PR #31 (CG31-1, CG31-2, CG31-3, PX31-1, PX31-2, PX31-3).
func TestLinks_AnchorsReview(t *testing.T) {
	other := "# Other\n\nRelease notes\n-------------\n\nSetext one\n==========\n\n<a name=\"migration\"></a>\n\n<a id=\"by-id\"></a>\n\n## _Emphasised_ heading\n\n## snake_case_name\n\n## __Strong__ words\n\n~~~md\n```\n## Fake heading\n~~~\n\n## After the fence\n"
	cases := []struct {
		name    string
		readme  string
		wantErr string
	}{
		{"a setext heading with dashes", "[x](docs/other.md#release-notes)\n", ""},
		{"a setext heading with equals signs", "[x](docs/other.md#setext-one)\n", ""},
		{"an a name anchor", "[x](docs/other.md#migration)\n", ""},
		{"an a id anchor", "[x](docs/other.md#by-id)\n", ""},
		{"underscore emphasis is not part of the slug", "[x](docs/other.md#emphasised-heading)\n", ""},
		{"underscores inside a word stay", "[x](docs/other.md#snake_case_name)\n", ""},
		{"double-underscore strong is not part of the slug", "[x](docs/other.md#strong-words)\n", ""},
		{"a fence is closed only by its own marker", "[x](docs/other.md#fake-heading)\n", `anchor "fake-heading"`},
		{"a heading after that fence is real", "[x](docs/other.md#after-the-fence)\n", ""},
		{"a bare hash on the same page is the top of the page", "# T\n\n[x](#)\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := tree(t, map[string]string{"README.md": c.readme, "docs/other.md": other})
			p := strings.Join(CheckTree(root), "\n")
			if c.wantErr == "" && p != "" {
				t.Fatalf("expected no problem, got %s", p)
			}
			if c.wantErr != "" && !strings.Contains(p, c.wantErr) {
				t.Fatalf("expected a problem containing %q, got %q", c.wantErr, p)
			}
		})
	}
	t.Run("a link inside a fence opened by one marker is not checked", func(t *testing.T) {
		readme := "~~~md\n```\n[x](missing.md)\n~~~\n"
		if p := CheckTree(tree(t, map[string]string{"README.md": readme})); len(p) != 0 {
			t.Fatalf("expected the link inside the fence to be ignored, got %v", p)
		}
	})
}

// Second review of PR #31 (CG31-5, PX31-5, CG31-6, CG31-7).
func TestLinks_AnchorsSecondReview(t *testing.T) {
	other := "# Other\n\nFoo\nBar\n===\n\nA line\nwith two\nlines\n---\n\n" +
		"Text with `<a name=\"incode\"></a>` inside code.\n\n" +
		"    <a name=\"indented\"></a>\n\n" +
		"## ___Triple___ words\n\n" +
		"<a name=\"real\"></a>\n"
	cases := []struct {
		name    string
		readme  string
		wantErr string
	}{
		{"a two-line setext heading is one heading", "[x](docs/other.md#foo-bar)\n", ""},
		{"a three-line setext heading with dashes", "[x](docs/other.md#a-line-with-two-lines)\n", ""},
		{"only the last line is not the anchor", "[x](docs/other.md#bar)\n", `anchor "bar"`},
		{"an a name inside an inline code span is not an anchor", "[x](docs/other.md#incode)\n", `anchor "incode"`},
		{"an a name in an indented code block is not an anchor", "[x](docs/other.md#indented)\n", `anchor "indented"`},
		{"a real a name still counts", "[x](docs/other.md#real)\n", ""},
		{"triple-underscore emphasis is dropped", "[x](docs/other.md#triple-words)\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := tree(t, map[string]string{"README.md": c.readme, "docs/other.md": other})
			p := strings.Join(CheckTree(root), "\n")
			if c.wantErr == "" && p != "" {
				t.Fatalf("expected no problem, got %s", p)
			}
			if c.wantErr != "" && !strings.Contains(p, c.wantErr) {
				t.Fatalf("expected a problem containing %q, got %q", c.wantErr, p)
			}
		})
	}
}

// Third round on PR #31 (CG31-10, CG31-11, CG31-12).
func TestLinks_AnchorsThirdReview(t *testing.T) {
	other := "# Other\n\nText ``<a name=\"fake2\"></a>`` and ````<a id=\"fake4\"></a>```` in code.\n\n" +
		"<!-- <a id=\"ghost\"></a> -->\n\n" +
		"> ## Quoted heading\n\n" +
		"- ## List heading\n\n" +
		"> > ## Deep heading\n\n" +
		"1. ## Numbered heading\n\n" +
		"Text with a real <a name=\"real2\"></a> anchor.\n"
	cases := []struct {
		name    string
		readme  string
		wantErr string
	}{
		{"an a name in a double-backtick span is not an anchor", "[x](docs/other.md#fake2)\n", `anchor "fake2"`},
		{"an a id in a four-backtick span is not an anchor", "[x](docs/other.md#fake4)\n", `anchor "fake4"`},
		{"an anchor inside an HTML comment is not an anchor", "[x](docs/other.md#ghost)\n", `anchor "ghost"`},
		{"a heading in a blockquote", "[x](docs/other.md#quoted-heading)\n", ""},
		{"a heading in a list item", "[x](docs/other.md#list-heading)\n", ""},
		{"a heading in a nested blockquote", "[x](docs/other.md#deep-heading)\n", ""},
		{"a heading in a numbered list item", "[x](docs/other.md#numbered-heading)\n", ""},
		{"a real anchor beside the fakes still counts", "[x](docs/other.md#real2)\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := tree(t, map[string]string{"README.md": c.readme, "docs/other.md": other})
			p := strings.Join(CheckTree(root), "\n")
			if c.wantErr == "" && p != "" {
				t.Fatalf("expected no problem, got %s", p)
			}
			if c.wantErr != "" && !strings.Contains(p, c.wantErr) {
				t.Fatalf("expected a problem containing %q, got %q", c.wantErr, p)
			}
		})
	}
}

// Fourth round on PR #31 (CG31-13): four spaces of indent make a code block,
// not a heading, with or without a container prefix.
func TestLinks_IndentedCodeIsNotAHeading(t *testing.T) {
	other := "# Other\n\n    ## Not a real heading\n\n>     ## Quoted code\n\n- item\n\n      ## List code\n\n   ## Three spaces is a heading\n\n> ## Quoted heading\n"
	cases := []struct {
		name    string
		readme  string
		wantErr string
	}{
		{"a four-space indented heading-looking line", "[x](docs/other.md#not-a-real-heading)\n", `anchor "not-a-real-heading"`},
		{"indented code inside a block quote", "[x](docs/other.md#quoted-code)\n", `anchor "quoted-code"`},
		{"indented code inside a list item", "[x](docs/other.md#list-code)\n", `anchor "list-code"`},
		{"three spaces of indent is still a heading", "[x](docs/other.md#three-spaces-is-a-heading)\n", ""},
		{"a block quote heading still counts", "[x](docs/other.md#quoted-heading)\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := tree(t, map[string]string{"README.md": c.readme, "docs/other.md": other})
			p := strings.Join(CheckTree(root), "\n")
			if c.wantErr == "" && p != "" {
				t.Fatalf("expected no problem, got %s", p)
			}
			if c.wantErr != "" && !strings.Contains(p, c.wantErr) {
				t.Fatalf("expected a problem containing %q, got %q", c.wantErr, p)
			}
		})
	}
}
