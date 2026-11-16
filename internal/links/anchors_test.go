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
