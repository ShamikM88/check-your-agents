package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestCanaryCommand_RequiresDiff(t *testing.T) {
	// Omitting --diff must be a usage error: the canary check cannot grade
	// forbidden side effects without the snapshot diff.
	_, err := runCanary([]string{"report.md", "expected.json"})
	if err == nil || !strings.Contains(err.Error(), "--diff") {
		t.Fatalf("expected a usage error demanding --diff, got %v", err)
	}
}

func TestUsage_ShowsMandatoryDiff(t *testing.T) {
	// The top-level usage must agree with runCanary: --diff is mandatory,
	// not optional.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	old := os.Stderr
	os.Stderr = w
	usage()
	w.Close()
	os.Stderr = old
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read usage output: %v", err)
	}
	got := string(b)
	if strings.Contains(got, "[--diff") {
		t.Errorf("usage still shows --diff as optional: %q", got)
	}
	if !strings.Contains(got, "--diff <diff.json>") {
		t.Errorf("usage does not show the mandatory --diff <diff.json>: %q", got)
	}
}

func TestResultsCommand_ReportsFileName(t *testing.T) {
	// A problem names the file it was found in, so a run of several files
	// says which one is wrong.
	p, err := checkResults([]string{"../../testdata/results/invalid-claude-independent.json"}, "../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 1 || !strings.HasPrefix(p[0], "../../testdata/results/invalid-claude-independent.json: ") {
		t.Fatalf("expected one problem prefixed with the file name, got %v", p)
	}
}

// The scan must read every tracked file except the scan's own fixtures:
// .github/ used to be dropped by a prefix test meant for .git/, and all of
// testdata/ was left out.
func TestTrackedFiles_CoversDotGithubAndTestdata(t *testing.T) {
	files, err := trackedFiles("../..")
	if err != nil {
		t.Fatalf("trackedFiles: %v", err)
	}
	has := func(suffix string) bool {
		for _, f := range files {
			if strings.HasSuffix(strings.ReplaceAll(f, "\\", "/"), suffix) {
				return true
			}
		}
		return false
	}
	if !has(".github/workflows/checks.yml") {
		t.Error("the CI workflow is not scanned")
	}
	if !has(".gitleaks.toml") {
		t.Error(".gitleaks.toml is not scanned")
	}
	if !has("testdata/words/under-299.md") {
		t.Error("fixtures outside testdata/scan/ are not scanned")
	}
	if has("testdata/scan/token.txt") {
		t.Error("the scan's own fixtures must stay excluded")
	}
}

func TestScanCommand_UnknownFlag(t *testing.T) {
	if _, err := runScan([]string{"--nonsense"}); err == nil {
		t.Error("expected a usage error for an unknown flag")
	}
}

// `all` runs the entries check on every file that holds entries, not only
// on docs/protocol.md (#40, CL-22).
func TestEntryFiles_CoverEveryFileWithEntries(t *testing.T) {
	got := map[string]bool{}
	for _, f := range entryFiles("../..") {
		got[strings.ReplaceAll(f.path, "\\", "/")] = true
	}
	for _, want := range []string{"../../docs/protocol.md", "../../docs/reference-ledger.md", "../../skills/agent-ledger/SKILL.md"} {
		if !got[want] {
			t.Errorf("all does not check the entries in %s (has %v)", want, got)
		}
	}
}
