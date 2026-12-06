package main

// #97: docs/check-your-ledger.md tells a reader which cya-check command to
// run. These tests keep the page, the reusable workflow and the binary from
// drifting apart: every command the page shows must be one the binary has.
//
// The page and the workflow use one command, cya-check ledger (#120). It needs
// the network, so it is not run against GitHub here: docs/checks.md says such
// commands are never run in CI. ledger_cmd_test.go runs it on synthetic files
// through its two network seams; the tests below hold the page and the
// workflow to it and check offline that bad input stops before the network.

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
	docsLedgerWorkflow      = "../../.github/workflows/check-ledger.yml"
	docsLedgerBrokenFixture = "../../testdata/ledger-check/broken.json"
)

// documentedCommands is every command line docs/check-your-ledger.md shows.
// Each needs the network, so only its subcommand is checked against the binary.
var documentedCommands = []struct {
	line string
}{
	{"cya-check ledger <owner/repo> <issue>"},
}

// docsLedgerOldSteps are the four subcommands the page and the workflow chained
// before cya-check ledger existed. Neither goes back to them (#120).
var docsLedgerOldSteps = []string{
	"unchanged snapshot",
	"entries --comments",
	"lifecycle export",
	"lifecycle audit",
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

// TestDocsLedgerUsesTheLedgerCommand holds #120's last box: the page's fenced
// commands and the workflow's steps use cya-check ledger, and neither chains
// the four separate commands any more.
func TestDocsLedgerUsesTheLedgerCommand(t *testing.T) {
	page, err := os.ReadFile(docsLedgerPage)
	if err != nil {
		t.Fatal(err)
	}
	subs := fencedCommandLines(t, string(page))
	if len(subs) == 0 {
		t.Errorf("docs/check-your-ledger.md shows no cya-check command in a fenced block")
	}
	for _, sub := range subs {
		if sub != "ledger" {
			t.Errorf("docs/check-your-ledger.md still shows `cya-check %s`; the check by hand is the one ledger command", sub)
		}
	}
	wf, err := os.ReadFile(docsLedgerWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	text := string(wf)
	if n := strings.Count(text, "./cmd/cya-check ledger "); n != 1 {
		t.Errorf("the workflow runs ./cmd/cya-check ledger %d times, want exactly 1", n)
	}
	for _, step := range docsLedgerOldSteps {
		if strings.Contains(text, "./cmd/cya-check "+step) {
			t.Errorf("the workflow still runs `cya-check %s`; it runs the one ledger command", step)
		}
	}
}

// TestDocsLedgerCommandStopsOnBadInput runs the documented command offline
// with input that must stop before the network: a bad repository name, a bad
// issue number and a bad protocol each exit 2.
func TestDocsLedgerCommandStopsOnBadInput(t *testing.T) {
	bin := buildDocsChecker(t)
	for _, args := range [][]string{
		{"ledger", "not-a-repo", "1"},
		{"ledger", "owner/repo", "0"},
		{"ledger", "owner/repo", "1", "--protocol", "9.9"},
	} {
		out, err := exec.Command(bin, args...).CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
			t.Errorf("cya-check %v: want exit 2, got %v:\n%s", args, err, out)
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
	for _, args := range [][]string{{"entries"}, {"ledger"}, {"no-such-subcommand"}} {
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
