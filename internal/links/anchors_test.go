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
