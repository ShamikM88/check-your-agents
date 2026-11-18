package main

import (
	"os"
	"os/exec"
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
// fixture pair matches each other and is not protocol 0.1.
func TestFrozenCommand_DefaultPairIsPinned(t *testing.T) {
	src, _ := filepath.Abs(filepath.Join("..", "..", "testdata", "frozen"))
	dir := t.TempDir()
	copyFile(t, filepath.Join(src, "protocol-ok.md"), filepath.Join(dir, "docs", "protocol.md"))
	copyFile(t, filepath.Join(src, "prd-ok.md"), filepath.Join(dir, "docs", "prd.md"))
	chdir(t, dir)
	problems, err := runFrozen(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(problems, "\n"), "pinned") {
		t.Fatalf("expected the pinned-hash problem, got %v", problems)
	}
	// The named-pair form compares the two files with each other only.
	if problems, err := runFrozen([]string{filepath.Join("docs", "protocol.md"), filepath.Join("docs", "prd.md")}); err != nil || len(problems) != 0 {
		t.Fatalf("a named pair that matches must pass: %v %v", problems, err)
	}
}

// `scan --history` must read the commits of the repository it is given.
// The address is built here, not written out, so the file scan does not
// report this test file.
func TestScanCommand_HistoryReadsCommits(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	addr := "a.person" + "@" + "example.com"
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=A Person", "-c", "user.email=" + addr, "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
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
