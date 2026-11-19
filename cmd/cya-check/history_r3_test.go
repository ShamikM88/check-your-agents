package main

import (
	"strings"
	"testing"
)

// PX43-17, CG43-3: git variables that pick a repository (GIT_DIR,
// GIT_WORK_TREE and the like) must not steer the test's git or the scan to
// another repository. Here GIT_DIR points at a decoy repository; the scan
// must still read the temporary repository it is given.
func TestScanCommand_HistoryIgnoresGitDir(t *testing.T) {
	decoy, gitDecoy := gitRepo(t, "decoy"+"@"+"example.com")
	gitDecoy("commit", "-q", "--allow-empty", "-m", "decoy")
	t.Setenv("GIT_DIR", decoy+"/.git")
	t.Setenv("GIT_WORK_TREE", decoy)
	dir, git := gitRepo(t, noreply)
	git("commit", "-q", "--allow-empty", "-m", "first")
	var problems []string
	out := captureHistory(t, func() { problems, _ = runScan([]string{"--history", dir}) })
	if len(problems) != 0 {
		t.Errorf("expected the clean temporary repository to pass, got %v", problems)
	}
	if !strings.Contains(out, "1 commits read") {
		t.Errorf("expected the temporary repository's 1 commit, got %q", out)
	}
}

// captureHistory runs f and returns what it printed.
func captureHistory(t *testing.T, f func()) string {
	t.Helper()
	return stdout(t, f)
}
