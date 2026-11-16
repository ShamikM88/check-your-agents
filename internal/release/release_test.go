package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testDefinition = "**Check Your Agents is an open-source accountability protocol for multi-agent work.**"
	testTagline    = "> Your agent says it's done. Here's how to check."
)

func repoLicence(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// tree builds a small repository that passes the check, with the given
// files replacing the defaults.
func tree(t *testing.T, over map[string]string) string {
	t.Helper()
	files := map[string]string{
		"README.md":           "# Check Your Agents\n\n" + testDefinition + "\n\n" + testTagline + "\n\nSee [security](docs/security.md) and [x](https://example.com/a).\n",
		"docs/security.md":    "# Security\n",
		"LICENSE":             repoLicence(t),
		"docs/link-report.md": "# Outside-link report\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 200 | https://example.com/a |\n",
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
	mustFail(t, tree(t, map[string]string{"README.md": "# T\n\nSomething else.\n\n" + testTagline + "\n\n[s](docs/security.md)\n"}), "first paragraph")
	mustFail(t, tree(t, map[string]string{"README.md": "# T\n\n" + testDefinition + "\n\n> A different testTagline.\n\n[s](docs/security.md)\n"}), "tagline")
	mustFail(t, tree(t, map[string]string{"README.md": "# T\n\n" + testDefinition + "\n\n" + testTagline + "\n"}), "docs/security.md")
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
	row := "| https://example.com/a | 200 | https://example.com/a |\n"
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\n| URL | Status | Final URL |\n|---|---|---|\n" + row}), "dated")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n"}), "https://example.com/a")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 404 | https://example.com/a |\n"}), "dead")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | error: no such host | |\n"}), "dead")
}

func TestRelease_NewOutsideLinkNeedsAReportRow(t *testing.T) {
	root := tree(t, map[string]string{"docs/extra.md": "[y](https://example.org/new)\n"})
	mustFail(t, root, "https://example.org/new")
}

// Review of PR #32 (CG32-1, CG32-2, CG32-5, PX32-1).

func TestRelease_FirstParagraphIsExactlyTheDefinition(t *testing.T) {
	longer := "# T\n\n" + testDefinition + " It is a lightweight record.\n\n" + testTagline + "\n\n[s](docs/security.md)\n"
	mustFail(t, tree(t, map[string]string{"README.md": longer}), "first paragraph")
	// The definition may be wrapped over lines, as long as the text is the same.
	wrapped := "# T\n\n**Check Your Agents is an open-source accountability\nprotocol for multi-agent work.**\n\n" + testTagline + "\n\n[s](docs/security.md)\n"
	if p := Check(tree(t, map[string]string{"README.md": wrapped})); len(p) != 0 {
		t.Fatalf("a wrapped definition must pass, got %v", p)
	}
}

func TestRelease_SecurityLinkMustBeRendered(t *testing.T) {
	fenced := "# T\n\n" + testDefinition + "\n\n" + testTagline + "\n\n```markdown\n[Security](docs/security.md)\n```\n"
	mustFail(t, tree(t, map[string]string{"README.md": fenced}), "docs/security.md")
	// A longer fence is closed only by an equal or longer one of the same character.
	mixed := "# T\n\n" + testDefinition + "\n\n" + testTagline + "\n\n~~~\n```\n[Security](docs/security.md)\n~~~\n"
	mustFail(t, tree(t, map[string]string{"README.md": mixed}), "docs/security.md")
}

func TestRelease_EveryReportRowCounts(t *testing.T) {
	head := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n"
	live := "| https://example.com/a | 200 | https://example.com/a |\n"
	dead := "| https://example.com/a | 404 | https://example.com/a |\n"
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": head + dead + live}), "twice")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": head + live + "| https://example.com/old | 404 | |\n"}), "dead")
}

func TestRelease_BlockedToAutomationAllowList(t *testing.T) {
	const blocked = "https://www.perplexity.ai/help-center/en/articles/2026102602-what-is-a-skill"
	head := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 200 | https://example.com/a |\n"
	page := map[string]string{"docs/extra.md": "[h](" + blocked + ")\n"}
	// The listed URL may read 403, because the site refuses automated fetches.
	ok := map[string]string{"docs/extra.md": page["docs/extra.md"], "docs/link-report.md": head + "| " + blocked + " | 403 | " + blocked + " |\n"}
	if p := Check(tree(t, ok)); len(p) != 0 {
		t.Fatalf("the listed URL at 403 must pass, got %v", p)
	}
	// It is not a general pass for 403, and it does not excuse a real 404.
	other := map[string]string{"docs/extra.md": "[h](https://example.net/x)\n", "docs/link-report.md": head + "| https://example.net/x | 403 | |\n"}
	mustFail(t, tree(t, other), "dead")
	gone := map[string]string{"docs/extra.md": page["docs/extra.md"], "docs/link-report.md": head + "| " + blocked + " | 404 | |\n"}
	mustFail(t, tree(t, gone), "dead")
}

// Second review of PR #32 (CG32-7, CG32-8).

func TestRelease_SecurityLinkNotInCode(t *testing.T) {
	head := "# T\n\n" + testDefinition + "\n\n" + testTagline + "\n\n"
	inline := head + "Write `[Security](docs/security.md)` to link it.\n"
	mustFail(t, tree(t, map[string]string{"README.md": inline}), "docs/security.md")
	indented := head + "Example:\n\n    [Security](docs/security.md)\n"
	mustFail(t, tree(t, map[string]string{"README.md": indented}), "docs/security.md")
	// A real link next to a code span still counts.
	both := head + "Use `a` and [Security](docs/security.md).\n"
	if p := Check(tree(t, map[string]string{"README.md": both})); len(p) != 0 {
		t.Fatalf("a rendered link beside a code span must pass, got %v", p)
	}
}

func TestRelease_ReportDateMustBeReal(t *testing.T) {
	row := "| https://example.com/a | 200 | https://example.com/a |\n"
	for _, d := range []string{"2026-13-45", "2026-02-30", "0000-00-00"} {
		rep := "# R\n\nDate: " + d + "\n\n| URL | Status | Final URL |\n|---|---|---|\n" + row
		mustFail(t, tree(t, map[string]string{"docs/link-report.md": rep}), "not dated")
	}
}

// Third round on PR #32 (CG32-11, CG32-12).

func TestRelease_ReportRowInAFenceDoesNotCount(t *testing.T) {
	// The live link's only row sits inside a fenced example, not in the table.
	rep := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n\n" +
		"Example:\n\n```\n| https://example.com/a | 200 | https://example.com/a |\n```\n"
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": rep}), "https://example.com/a")
	// A dead row inside a fence is only an example too.
	live := "| https://example.com/a | 200 | https://example.com/a |\n"
	ok := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n" + live +
		"\n```\n| https://example.com/old | 404 | |\n```\n"
	if p := Check(tree(t, map[string]string{"docs/link-report.md": ok})); len(p) != 0 {
		t.Fatalf("a row in a fence must be ignored, got %v", p)
	}
}

func TestRelease_SecurityLinkInMultiBacktickSpan(t *testing.T) {
	head := "# T\n\n" + testDefinition + "\n\n" + testTagline + "\n\n"
	double := head + "Write ``[Security](docs/security.md)`` to link it.\n"
	mustFail(t, tree(t, map[string]string{"README.md": double}), "docs/security.md")
	four := head + "Write ````[Security](docs/security.md)```` to link it.\n"
	mustFail(t, tree(t, map[string]string{"README.md": four}), "docs/security.md")
}

// Fourth round on PR #32 (CG32-14, CG32-15, PX32-22).

func TestRelease_OnlyTheReportTableCounts(t *testing.T) {
	readme := "# Check Your Agents\n\n" + testDefinition + "\n\n" + testTagline + "\n\nSee [security](docs/security.md), [a](https://example.com/a) and [b](https://example.com/b).\n"
	// The table omits /b; a standalone pipe line further down names it.
	rep := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 200 | https://example.com/a |\n\n" +
		"Notes:\n\n| https://example.com/b | 200 | https://example.com/b |\n"
	mustFail(t, tree(t, map[string]string{"README.md": readme, "docs/link-report.md": rep}), "https://example.com/b")
	// A second table does not count either.
	two := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/a | 200 | https://example.com/a |\n\n" +
		"| URL | Status | Final URL |\n|---|---|---|\n| https://example.com/b | 200 | https://example.com/b |\n"
	mustFail(t, tree(t, map[string]string{"README.md": readme, "docs/link-report.md": two}), "https://example.com/b")
	// No table at all.
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-01-02\n\nNo table here.\n"}), "table")
}

func TestRelease_ReportRowsAreParsedAsCells(t *testing.T) {
	head := "# R\n\nDate: 2026-01-02\n\n| URL | Status | Final URL |\n|---|---|---|\n"
	// No spaces around the pipes: still a row, and still dead.
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": head + "|https://example.com/a|404|x|\n"}), "dead")
	// A row with a URL and no status is a problem of its own.
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": head + "| https://example.com/a |\n"}), "status")
	// A row whose first cell is not a URL is a problem.
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": head + "| https://example.com/a | 200 | x |\n| not a url | 200 | x |\n"}), "not a URL")
}

func TestRelease_ReportDateIsNotInTheFutureAndIsUnique(t *testing.T) {
	row := "| https://example.com/a | 200 | https://example.com/a |\n"
	tbl := "| URL | Status | Final URL |\n|---|---|---|\n" + row
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2099-01-01\n\n" + tbl}), "future")
	mustFail(t, tree(t, map[string]string{"docs/link-report.md": "# R\n\nDate: 2026-01-02\nDate: 2026-01-03\n\n" + tbl}), "more than one")
}

func TestRelease_SecurityLinkInAQuotedFence(t *testing.T) {
	head := "# T\n\n" + testDefinition + "\n\n" + testTagline + "\n\n"
	quoted := head + "> ```md\n> [Security](docs/security.md)\n> ```\n"
	mustFail(t, tree(t, map[string]string{"README.md": quoted}), "docs/security.md")
	listed := head + "- ```md\n  [Security](docs/security.md)\n  ```\n"
	mustFail(t, tree(t, map[string]string{"README.md": listed}), "docs/security.md")
	// A quoted rendered link still counts.
	ok := head + "> See [Security](docs/security.md).\n"
	if p := Check(tree(t, map[string]string{"README.md": ok})); len(p) != 0 {
		t.Fatalf("a quoted rendered link must pass, got %v", p)
	}
}
