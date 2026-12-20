package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// chdir runs the rest of the test in dir and changes back afterwards.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// `frozen` with no arguments, which `all` runs too, must compare the
// repository's pair with the pinned hash, not only with each other. The
// fixture pair, copied in as the kept 0.2 pair, matches each other and is
// not the 0.2 protocol; docs/protocol.md and the kept 0.1 text are the
// repository's own, so they pass their pins (#65, #124).
func TestFrozenCommand_DefaultPairIsPinned(t *testing.T) {
	src, _ := filepath.Abs(filepath.Join("..", "..", "testdata", "frozen"))
	dir := t.TempDir()
	copyFile(t, filepath.Join(src, "protocol-ok.md"), filepath.Join(dir, "docs", "protocol-0.2.md"))
	current, _ := filepath.Abs(filepath.Join("..", "..", "docs", "protocol.md"))
	copyFile(t, current, filepath.Join(dir, "docs", "protocol.md"))
	copyFile(t, filepath.Join(src, "prd-ok.md"), filepath.Join(dir, "docs", "prd-0.2.md"))
	kept, _ := filepath.Abs(filepath.Join("..", "..", "docs", "protocol-0.1.md"))
	copyFile(t, kept, filepath.Join(dir, "docs", "protocol-0.1.md"))
	chdir(t, dir)
	problems, err := runFrozen(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(problems, "\n"), "pinned") {
		t.Fatalf("expected the pinned-hash problem, got %v", problems)
	}
	// The named-pair form compares the two files with each other only.
	if problems, err := runFrozen([]string{filepath.Join("docs", "protocol-0.2.md"), filepath.Join("docs", "prd-0.2.md")}); err != nil || len(problems) != 0 {
		t.Fatalf("a named pair that matches must pass: %v %v", problems, err)
	}
}

// `scan --history` must read the commits of the repository it is given.
// The address is built here, not written out, so the file scan does not
// report this test file.
func TestScanCommand_HistoryReadsCommits(t *testing.T) {
	// PX43-17: the shared helper, which cleans the git environment.
	dir, git := gitRepo(t, "a.person"+"@"+"example.com")
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("commit", "-q", "--allow-empty", "-m", "second")
	problems, err := runScan([]string{"--history", dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 4 {
		t.Fatalf("expected an author and a committer problem for each of 2 commits, got %v", problems)
	}
	for _, p := range problems {
		if strings.Contains(p, "@") {
			t.Errorf("a problem prints the address: %q", p)
		}
	}
}
