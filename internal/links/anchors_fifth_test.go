package links

import (
	"strings"
	"testing"
)

// Fifth round on PR #31 (CG31-20, CG31-21, PX31-20 to PX31-29): fences and
// list padding inside containers, setext paragraphs, code spans, inline HTML
// and entities in headings, repeated headings, combining marks, and links in
// code spans.
func TestLinks_AnchorsFifthRound(t *testing.T) {
	cases := []struct {
		name    string
		other   string // docs/other.md
		readme  string
		wantErr string // empty: the tree must pass
	}{
		{"a block quote fence hides its comment line", "> ```sh\n> # install deps\n> ```\n", "[x](docs/other.md#install-deps)\n", `anchor "install-deps"`},
		{"a list item fence hides its comment line", "- ```sh\n  # in list fence\n  ```\n", "[x](docs/other.md#in-list-fence)\n", `anchor "in-list-fence"`},
		{"a heading after a block quote fence still counts", "> ```\n> # inside\n> ```\n\n## After\n", "[x](docs/other.md#after)\n", ""},
		{"a heading inside a quoted ordinary block counts", "> ## Quoted heading\n", "[x](docs/other.md#quoted-heading)\n", ""},
		{"a link inside a block quote fence is not checked", "# T\n", "> ```md\n> [x](gone.md)\n> ```\n", ""},
		{"five spaces after a list marker is code", "-     # Five\n", "[x](docs/other.md#five)\n", `anchor "five"`},
		{"four spaces after a list marker is a heading", "-    # Four\n", "[x](docs/other.md#four)\n", ""},
		{"indented code before --- is not a setext heading", "Text\n\n    make test\n---\n", "[x](docs/other.md#make-test)\n", `anchor "make-test"`},
		{"a list item before --- is not a setext heading", "- item one\n---\n", "[x](docs/other.md#--item-one)\n", `anchor "--item-one"`},
		{"a block quote line before --- is not a setext heading", "> Quoted\n---\n", "[x](docs/other.md#-quoted)\n", `anchor "-quoted"`},
		{"an indented paragraph line is part of the setext heading", "Text\n    more\n---\n", "[x](docs/other.md#text-more)\n", ""},
		{"underscores inside a code span stay", "## The `__init__` method\n", "[x](docs/other.md#the-__init__-method)\n", ""},
		{"underscores inside a code span are not removed", "## The `__init__` method\n", "[x](docs/other.md#the-init-method)\n", `anchor "the-init-method"`},
		{"emphasis outside a code span is still removed", "## _Hello_ `a_b` world\n", "[x](docs/other.md#hello-a_b-world)\n", ""},
		{"a longer attribute name is not an anchor", "<a data-id=\"fake\">x</a>\n", "[x](docs/other.md#fake)\n", `anchor "fake"`},
		{"an id after another attribute is an anchor", "<a href=\"https://example.org/\" id=\"real\">x</a>\n", "[x](docs/other.md#real)\n", ""},
		{"an entity in a heading is decoded", "## A &amp; B\n", "[x](docs/other.md#a--b)\n", ""},
		{"inline HTML in a heading is removed", "## Use <code>go</code> now\n", "[x](docs/other.md#use-go-now)\n", ""},
		{"a heading that collides with a numbered slug", "## Foo\n\n## Foo\n\n## Foo 1\n", "[x](docs/other.md#foo-1-1)\n", ""},
		{"the second repeated heading is still foo-1", "## Foo\n\n## Foo\n\n## Foo 1\n", "[x](docs/other.md#foo-1)\n", ""},
		{"combining marks are kept", "## नमस्ते\n", "[x](docs/other.md#नमस्ते)\n", ""},
		{"a percent-encoded fragment is decoded", "## Café\n", "[x](docs/other.md#caf%C3%A9)\n", ""},
		{"a link in a code span is not checked", "# T\n", "Use `[x](#nowhere)` to link.\n", ""},
		{"a link in an HTML comment is not checked", "# T\n", "<!-- [x](#todo) -->\n", ""},
		{"a link beside a code span is checked", "# T\n", "Use `code` and [x](#nowhere).\n", `anchor "nowhere"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := tree(t, map[string]string{"README.md": c.readme, "docs/other.md": c.other})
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
