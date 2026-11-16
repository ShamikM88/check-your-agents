package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	definition = "**Check Your Agents is an open-source accountability protocol for multi-agent work.** It is a record."
	tagline    = "> Your agent says it's done. Here's how to check."
)

func repoLicence(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// tree builds a small repository that passes the check, with the given
// files replacing the defaults.
func tree(t *testing.T, over map[string]string) string {
	t.Helper()
	files := map[string]string{
		"README.md":           "# Check Your Agents\n\n" + definition + "\n\n" + tagline + "\n\nSee [security](docs/security.md) and [x](https://example.com/a).\n",
		"docs/security.md":    "# Security\n",
		"LICENSE":             repoLicence(t),
		"docs/link-report.md": "# Outside-link report\n\nDate: 2026-11-20\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 200 | https://example.com/a |\n",
	}
	for k, v := range over {
		files[k] = v
	}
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

func mustFail(t *testing.T, root, want string) {
	t.Helper()
	p := strings.Join(Check(root), "\n")
	if !strings.Contains(p, want) {
		t.Fatalf("expected a problem containing %q, got %q", want, p)
	}
}

func TestRelease_Passes(t *testing.T) {
	if p := Check(tree(t, nil)); len(p) != 0 {
		t.Fatalf("expected no problem, got %v", p)
	}
}

func TestRelease_ReadmeOpening(t *testing.T) {
	mustFail(t, tree(t, map[string]string{"README.md": "# T\n\nSomething else.\n\n" + tagline + "\n\n[s](docs/security.md)\n"}), "first paragraph")
	mustFail(t, tree(t, map[string]string{"README.md": "# T\n\n" + definition + "\n\n> A different tagline.\n\n[s](docs/security.md)\n"}), "tagline")
	mustFail(t, tree(t, map[string]string{"README.md": "# T\n\n" + definition + "\n\n" + tagline + "\n"}), "docs/security.md")
}

func TestRelease_LicenceMatchesScaffold(t *testing.T) {
	mustFail(t, tree(t, map[string]string{"LICENSE": repoLicence(t) + "extra\n"}), "LICENSE")
	// A Windows checkout may have CRLF line endings; the content is the same.
	if p := Check(tree(t, map[string]string{"LICENSE": strings.ReplaceAll(repoLicence(t), "\n", "\r\n")})); len(p) != 0 {
		t.Fatalf("CRLF line endings must not fail, got %v", p)
	}
}

func TestRelease_LinkReport(t *testing.T) {
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": ""}), "link-report")
	rep := "# Outside-link report\n\n%s\n\n| URL | Status | Final URL |\n|---|---|---|\n%s"
	row := "| https://example.com/a | 200 | https://example.com/a |\n"
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": strings.Replace(rep, "%s", "No date here", 1)[:0] + "# R\n\n| URL | Status | Final URL |\n|---|---|---|\n" + row}), "dated")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-11-20\n\n| URL | Status | Final URL |\n|---|---|---|\n"}), "https://example.com/a")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-11-20\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 404 | https://example.com/a |\n"}), "dead")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-11-20\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | error: no such host | |\n"}), "dead")
}

func TestRelease_NewOutsideLinkNeedsAReportRow(t *testing.T) {
	root := tree(t, map[string]string{"docs/extra.md": "[y](https://example.org/new)\n"})
	mustFail(t, root, "https://example.org/new")
}
