package main

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// gitRepo makes a repository in a temporary folder and returns it with a
// function that runs git there. The environment is cleaned of every
// GIT_AUTHOR_*, GIT_COMMITTER_* and GIT_CONFIG_* variable, so the address
// set here is the one recorded whatever the machine running the test has
// set (PX43-11).
func gitRepo(t *testing.T, email string) (string, func(args ...string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	var env []string
	for _, kv := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(kv, "=", 2)[0])
		if strings.HasPrefix(k, "GIT_AUTHOR_") || strings.HasPrefix(k, "GIT_COMMITTER_") || strings.HasPrefix(k, "GIT_CONFIG") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=A Person", "-c", "user.email=" + email, "-c", "commit.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	return dir, run
}

// stdout runs f and returns what it printed.
func stdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = old
	b, _ := io.ReadAll(r)
	return string(b)
}

const noreply = "builder@users.noreply.github.com"

// PX43-12: the history scan prints how many commits it read and whether the
// deny-list was set.
func TestScanCommand_HistoryPrintsCountAndDenylist(t *testing.T) {
	dir, git := gitRepo(t, noreply)
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("commit", "-q", "--allow-empty", "-m", "second")
	t.Setenv("CYA_DENYLIST", "")
	var problems []string
	out := stdout(t, func() { problems, _ = runScan([]string{"--history", dir}) })
	if len(problems) != 0 {
		t.Fatalf("expected no problem, got %v", problems)
	}
	if !strings.Contains(out, "2 commits read") || !strings.Contains(out, "CYA_DENYLIST is not set") {
		t.Errorf("expected the count and the deny-list status, got %q", out)
	}
	t.Setenv("CYA_DENYLIST", "synthetic-term")
	out = stdout(t, func() { _, _ = runScan([]string{"--history", dir}) })
	if !strings.Contains(out, "with the deny-list") {
		t.Errorf("expected the deny-list to be reported as set, got %q", out)
	}
}

// PX43-13: a git note is not a commit of the project. The notes ref is left
// out of the history, so the count is the project's commits only.
func TestScanCommand_HistoryLeavesOutNotes(t *testing.T) {
	dir, git := gitRepo(t, noreply)
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("notes", "add", "-m", "a note")
	out := stdout(t, func() { _, _ = runScan([]string{"--history", dir}) })
	if !strings.Contains(out, "1 commits read") {
		t.Errorf("expected the notes commit to be left out of the count, got %q", out)
	}
}

// CU43-5: a commit message cannot forge a second record. The record
// separator inside a message makes the log hold more records than the
// repository has commits, and the forged record's first line is not a
// commit ID, so the scan reports it instead of skipping its first line.
func TestScanCommand_HistoryForgedRecord(t *testing.T) {
	dir, git := gitRepo(t, noreply)
	tok := "ghp_" + strings.Repeat("Q", 36)
	git("commit", "-q", "--allow-empty", "-m", "first\x1e"+tok+"\nA Person\n"+noreply+"\nA Person\n"+noreply+"\nforged")
	problems, err := runScan([]string{"--history", dir})
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(problems, "\n")
	if !strings.Contains(all, "GitHub token") {
		t.Errorf("expected the token in the forged record to be reported, got %v", problems)
	}
	if !strings.Contains(all, "1 commits") {
		t.Errorf("expected the record count not to match the repository's 1 commit, got %v", problems)
	}
	if strings.Contains(all, tok) {
		t.Errorf("a problem prints the token: %v", problems)
	}
}

// PX43-10: an address field must be one address. A private address before
// a noreply address in the same field is not an attribution address.
func TestScanCommand_HistoryCompositeAddress(t *testing.T) {
	addr := "a.person" + "@" + "example.com," + noreply
	dir, git := gitRepo(t, addr)
	git("commit", "-q", "--allow-empty", "-m", "first")
	problems, err := runScan([]string{"--history", dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) == 0 {
		t.Fatal("expected the composite address to be reported")
	}
	for _, p := range problems {
		if strings.Contains(p, "@") {
			t.Errorf("a problem prints the address: %q", p)
		}
	}
}
