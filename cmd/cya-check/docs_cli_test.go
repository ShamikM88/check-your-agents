package main

// #97: docs/check-your-ledger.md tells a reader which cya-check commands to
// run. These tests keep the page and the binary from drifting apart: every
// command the page shows must be one the binary has, and the commands that
// read a file are run against the synthetic ledger in testdata/ledger-check.
//
// The two commands that need the network, unchanged snapshot and lifecycle
// export, are not run here: docs/checks.md says such commands are never run
// in CI. The reusable workflow's own run is their evidence.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	docsLedgerPage    = "../../docs/check-your-ledger.md"
	docsLedgerFixture = "../../testdata/ledger-check"
)

// documentedCommands is every command line docs/check-your-ledger.md shows.
// line is the text the page must carry; args is what the test runs, or nil
// when the command needs the network and only its subcommand is checked.
var documentedCommands = []struct {
	line  string
	args  []string
	local bool
}{
	{"cya-check unchanged snapshot <owner/repo> <comments.json>", nil, false},
	{"cya-check entries --comments <comments.json> --issue <issue> --protocol 0.2",
		[]string{"entries", "--comments", filepath.Join(docsLedgerFixture, "comments.json"), "--issue", "20", "--protocol", "0.2"}, true},
	{"cya-check lifecycle export <owner/repo> <issue> <snapshot.json>", nil, false},
	{"cya-check lifecycle audit <snapshot.json> --protocol 0.2",
		[]string{"lifecycle", "audit", filepath.Join(docsLedgerFixture, "lifecycle.json"), "--protocol", "0.2"}, true},
}

func buildDocsChecker(t *testing.T) string {
	t.Helper()
	name := "cya-check"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build cya-check: %v\n%s", err, out)
	}
	return bin
}

// TestDocsLedgerPageMatchesTheBinary fails when the page names a command the
// binary does not have, which is how a stale page would mislead a reader.
func TestDocsLedgerPageMatchesTheBinary(t *testing.T) {
	page, err := os.ReadFile(docsLedgerPage)
	if err != nil {
		t.Fatalf("read %s: %v", docsLedgerPage, err)
	}
	text := string(page)
	bin := buildDocsChecker(t)
	usage, _ := exec.Command(bin).CombinedOutput()
	for _, c := range documentedCommands {
		if !strings.Contains(text, c.line) {
			t.Errorf("docs/check-your-ledger.md does not show %q", c.line)
			continue
		}
		sub := strings.Fields(c.line)[1]
		if !strings.Contains(string(usage), "\n  "+sub+" ") {
			t.Errorf("%q: cya-check has no %q subcommand", c.line, sub)
		}
	}
}

// TestDocsLedgerPageCommandsRun runs the page's documented commands against
// the synthetic ledger, so a documented command cannot drift out of working
// order without CI failing.
func TestDocsLedgerPageCommandsRun(t *testing.T) {
	bin := buildDocsChecker(t)
	for _, c := range documentedCommands {
		if !c.local {
			continue
		}
		if out, err := exec.Command(bin, c.args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: want exit 0: %v\n%s", c.line, err, out)
		}
	}
}
