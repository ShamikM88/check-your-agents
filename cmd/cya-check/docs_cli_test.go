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
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	docsLedgerPage          = "../../docs/check-your-ledger.md"
	docsLedgerFixture       = "../../testdata/ledger-check"
	docsLedgerBrokenFixture = "../../testdata/ledger-check/broken.json"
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

// fencedCommandLines returns every cya-check subcommand the page shows inside a
// fenced code block. Prose is not read: only what a reader would copy.
func fencedCommandLines(t *testing.T, text string) []string {
	t.Helper()
	var subs []string
	inFence := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if !inFence {
			continue
		}
		if sub, ok := commandSubcommand(trimmed); ok {
			subs = append(subs, sub)
		}
	}
	return subs
}

// commandSubcommand reads the subcommand out of a copied command line, for
// either the `go run ./cmd/cya-check sub ...` form the page uses or a bare
// `cya-check sub ...`.
func commandSubcommand(line string) (string, bool) {
	const tool = "cmd/cya-check"
	i := strings.Index(line, tool)
	if i < 0 {
		if rest := strings.Fields(line); len(rest) > 0 && rest[0] == "cya-check" {
			if len(rest) > 1 {
				return rest[1], true
			}
		}
		return "", false
	}
	rest := strings.Fields(line[i+len(tool):])
	if len(rest) == 0 {
		return "", false
	}
	return rest[0], true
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

// TestDocsLedgerPageCommandsExist reads every command line out of the page's
// fenced blocks, not just the four this test knows about, so a fifth command
// with a subcommand the binary does not have fails here even if nobody adds it
// to documentedCommands (#97, CL117-4).
func TestDocsLedgerPageCommandsExist(t *testing.T) {
	page, err := os.ReadFile(docsLedgerPage)
	if err != nil {
		t.Fatalf("read %s: %v", docsLedgerPage, err)
	}
	subs := fencedCommandLines(t, string(page))
	if len(subs) == 0 {
		t.Fatalf("no cya-check command found in the fenced blocks of %s: either the page changed shape or this parser missed it", docsLedgerPage)
	}
	bin := buildDocsChecker(t)
	usage, _ := exec.Command(bin).CombinedOutput()
	for _, sub := range subs {
		if !strings.Contains(string(usage), "\n  "+sub+" ") {
			t.Errorf("the page shows `cya-check %s`, which the binary does not have; its usage lists:\n%s", sub, usage)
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

// TestDocsLedgerBrokenEntryExitsOne holds the page's exit-code claim to a run:
// it says a command exits 1 on a problem, and the broken synthetic entry in
// broken.json is that problem (#97, CL117-5).
func TestDocsLedgerBrokenEntryExitsOne(t *testing.T) {
	bin := buildDocsChecker(t)
	cmd := exec.Command(bin, "entries",
		"--comments", docsLedgerBrokenFixture, "--issue", "20", "--protocol", "0.2")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("entries on the broken fixture exited 0, but the page says a problem exits 1:\n%s", out)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run entries on the broken fixture: %v\n%s", err, out)
	}
	if code := exitErr.ExitCode(); code != 1 {
		t.Fatalf("entries on the broken fixture: want exit 1, got %d; 2 would mean the fixture is not a usable ledger:\n%s", code, out)
	}
	if !strings.Contains(string(out), "FAILED") {
		t.Errorf("entries on the broken fixture exited 1 but did not say FAILED:\n%s", out)
	}
}

// docsLedgerExitCodePhrases is the page's own exit-code sentence, held piece by
// piece: a page that says a problem exits 2, or stops saying what 2 means,
// fails here even though the binary is unchanged (CG117-1).
var docsLedgerExitCodePhrases = []string{
	"`0` on a pass",
	"`1` on a problem",
	"`2` on a usage error",
}

// TestDocsLedgerPageStatesTheExitCodes holds the page's sentence rather than
// only the binary's behaviour.
func TestDocsLedgerPageStatesTheExitCodes(t *testing.T) {
	page, err := os.ReadFile(docsLedgerPage)
	if err != nil {
		t.Fatalf("read %s: %v", docsLedgerPage, err)
	}
	text := string(page)
	for _, phrase := range docsLedgerExitCodePhrases {
		if !strings.Contains(text, phrase) {
			t.Errorf("docs/check-your-ledger.md no longer says %q: the page tells a reader which exit code means what", phrase)
		}
	}
}

// TestDocsLedgerUsageErrorExitsTwo runs the usage-error case the page names, so
// the third exit code is checked rather than only described (CG117-1).
func TestDocsLedgerUsageErrorExitsTwo(t *testing.T) {
	bin := buildDocsChecker(t)
	for _, args := range [][]string{{"entries"}, {"no-such-subcommand"}} {
		out, err := exec.Command(bin, args...).CombinedOutput()
		if err == nil {
			t.Fatalf("cya-check %v exited 0, but the page says a usage error exits 2", args)
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run cya-check %v: %v\n%s", args, err, out)
		}
		if code := exitErr.ExitCode(); code != 2 {
			t.Fatalf("cya-check %v: want exit 2 on a usage error, got %d:\n%s", args, code, out)
		}
	}
}
