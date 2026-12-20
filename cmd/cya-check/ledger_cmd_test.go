package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/lifecycle"
	"github.com/ShamikM88/check-your-agents/internal/unchanged"
)

// Issue #120: one `ledger` command that runs the four steps a user chains by
// hand (comments snapshot, entries check, ledger export, lifecycle audit) and
// gives one result. Exit codes are main's: 0 when both checks pass, 1 on any
// problem, 2 on a usage or I/O error. runLedger returns problems for exit 1
// and an error for exit 2, so these tests pin the same contract the switch in
// main does.
//
// Every test here runs on synthetic data and replaces both network seams, so
// no test reads a real ledger or touches the network.

// A synthetic ledger, as an entry body set: a CLAIM and a STATUS that cites
// it, on a task of the example repository. It passes the entries check and
// audits with no blockers.
const (
	ledgerClaimBody = "### CLAIM · example/app#40 · PX (example-model-4)\n\n" +
		"- **Entry ID:** PX-20261112T090000Z\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** CLAIM\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Scope:** add a changelog template\n" +
		"- **Base commit:** a1b2c3d"

	ledgerStatusBody = "### STATUS · example/app#40 · PX (example-model-4)\n\n" +
		"- **Entry ID:** PX-20261112T090500Z\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** STATUS\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** PX-20261112T090000Z\n" +
		"- **Note:** in progress."

	// A task ID the entries check refuses (E3), so the entries check fails
	// while the audit still has a ledger to read.
	ledgerBadTaskBody = "### STATUS · example/app#forty · PX (example-model-4)\n\n" +
		"- **Entry ID:** PX-20261112T091000Z\n" +
		"- **Task ID:** example/app#forty\n" +
		"- **Type:** STATUS\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** PX-20261112T090000Z\n" +
		"- **Note:** in progress."

	// A second live CLAIM on the same task by another actor: the entries
	// check passes, and the audit reports a blocker.
	ledgerSecondClaimBody = "### CLAIM · example/app#40 · CG (example-model-5)\n\n" +
		"- **Entry ID:** CG-20261112T090200Z\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** CLAIM\n" +
		"- **Actor:** CG, model example-model-5 (self-declared)\n" +
		"- **Scope:** the same changelog template\n" +
		"- **Base commit:** a1b2c3d"

	// A STATUS citing an entry this ledger does not hold, which E9 reports
	// unless the citation may be external.
	ledgerOutsideCiteBody = "### STATUS · example/app#41 · PX (example-model-4)\n\n" +
		"- **Entry ID:** PX-20261112T090700Z\n" +
		"- **Task ID:** example/app#41\n" +
		"- **Type:** STATUS\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** PX-20260101T000000Z\n" +
		"- **Note:** cites an entry from another ledger."
)

// ledgerIssue is the synthetic issue the fixture stands for.
const ledgerIssue = 9

// ledgerFixture builds both snapshots from one body set, so the entries check
// and the audit read the same synthetic ledger. The seams are what the tests
// swap in: one returns the comments snapshot, one writes the exported ledger.
func ledgerFixture(bodies ...string) (*unchanged.Snapshot, lifecycle.LiveSnapshot) {
	snap := &unchanged.Snapshot{}
	live := lifecycle.LiveSnapshot{
		Repository: "example/app",
		Issue:      ledgerIssue,
		IssueBody:  strPtr("# Example ledger\n\nA synthetic ledger for the tests.\n"),
		CapturedAt: "2026-11-12T10:00:00Z",
	}
	for i, body := range bodies {
		id := int64(501 + i)
		snap.Comments = append(snap.Comments, unchanged.Comment{
			Issue: ledgerIssue, ID: id, Body: body,
			CreatedAt: "2026-11-12T09:00:00Z", UpdatedAt: "2026-11-12T09:00:00Z",
		})
		live.Comments = append(live.Comments, lifecycle.LiveComment{
			ID:        id,
			HTMLURL:   "https://github.com/example/app/issues/9#issuecomment-" + itoa(id),
			Body:      body,
			CreatedAt: "2026-11-12T09:00:00Z",
			UpdatedAt: "2026-11-12T09:00:00Z",
		})
	}
	live.CommentCount = len(live.Comments)
	return snap, live
}

func strPtr(s string) *string { return &s }

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// useLedgerSeams replaces both network seams with readers of the synthetic
// fixture and restores them when the test ends.
func useLedgerSeams(t *testing.T, snap *unchanged.Snapshot, live lifecycle.LiveSnapshot) {
	t.Helper()
	oldSnapshot, oldExport := snapshotComments, exportLedger
	t.Cleanup(func() { snapshotComments, exportLedger = oldSnapshot, oldExport })
	snapshotComments = func(string) (*unchanged.Snapshot, error) { return snap, nil }
	exportLedger = func(_ string, _ int, path string) error {
		data, err := json.MarshalIndent(live, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(path, append(data, '\n'), 0o644)
	}
}

// runLedgerCaptured runs the command and returns what it printed, so a test
// can hold the report to its headings and summary.
func runLedgerCaptured(t *testing.T, args []string) (string, []string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	old := os.Stdout
	os.Stdout = w
	problems, runErr := runLedger(args)
	w.Close()
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	return string(out), problems, runErr
}

// A clean synthetic ledger passes both checks: exit 0, a heading per check and
// one summary line.
func TestLedgerCommand_PassingLedger(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerStatusBody)
	useLedgerSeams(t, snap, live)

	out, problems, err := runLedgerCaptured(t, []string{"example/app", "9"})
	if err != nil {
		t.Fatalf("a passing ledger must not be an I/O error: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("a passing ledger must exit 0, got problems %v", problems)
	}
	for _, want := range []string{
		"== entries ==",
		"== lifecycle audit ==",
		"2 comments read on issue 9",
		"Blockers: 0",
		"cya-check ledger: entries passed, lifecycle audit passed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

// A failing entries check does not stop the audit: the failing case is the one
// a reader needs. Both reports appear, and the command exits 1.
func TestLedgerCommand_AuditRunsWhenEntriesFail(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerBadTaskBody)
	useLedgerSeams(t, snap, live)

	out, problems, err := runLedgerCaptured(t, []string{"example/app", "9"})
	if err != nil {
		t.Fatalf("an entry problem is exit 1, not an I/O error: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("an entry problem must exit 1")
	}
	if !strings.Contains(out, "== entries ==") || !strings.Contains(out, "2 comments read on issue 9") {
		t.Errorf("the entries report is missing its heading or its comment count:\n%s", out)
	}
	// The problems name the check they came from, so the two reports stay
	// apart even though main prints every problem after both sections.
	e3 := false
	for _, p := range problems {
		if strings.HasPrefix(p, "entries: ") && strings.Contains(p, "E3") {
			e3 = true
		}
	}
	if !e3 {
		t.Errorf("want the entries problem prefixed with its check, got %v", problems)
	}
	if !strings.Contains(out, "== lifecycle audit ==") || !strings.Contains(out, "Live ledger: example/app#9") {
		t.Errorf("the audit must still run when the entries check fails:\n%s", out)
	}
}

// Clean entries and a blocked audit exit 1, and the audit is what reports it.
func TestLedgerCommand_AuditBlockersFail(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerSecondClaimBody)
	useLedgerSeams(t, snap, live)

	out, problems, err := runLedgerCaptured(t, []string{"example/app", "9"})
	if err != nil {
		t.Fatalf("an audit blocker is exit 1, not an I/O error: %v", err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "lifecycle audit") {
		t.Fatalf("want one lifecycle audit problem, got %v", problems)
	}
	if !strings.Contains(out, "Blockers: 1") {
		t.Errorf("the audit report does not show its blocker:\n%s", out)
	}
	if strings.Contains(out, "E2:") || strings.Contains(out, "E3:") {
		t.Errorf("the entries check must stay clean in this case:\n%s", out)
	}
}

// A missing or repeated argument is a usage error (exit 2), with the same
// messages as the commands it replaces.
func TestLedgerCommand_UsageErrors(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerStatusBody)
	useLedgerSeams(t, snap, live)

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no arguments", nil, "usage: cya-check ledger"},
		{"one argument", []string{"example/app"}, "usage: cya-check ledger"},
		{"three arguments", []string{"example/app", "9", "extra"}, "usage: cya-check ledger"},
		{"issue is not a number", []string{"example/app", "abc"}, "positive integer"},
		{"issue is zero", []string{"example/app", "0"}, "positive integer"},
		{"issue is negative", []string{"example/app", "-2"}, "positive integer"},
		{"repo is not owner/repo", []string{"example", "9"}, "owner/repo"},
		{"repeated --protocol", []string{"example/app", "9", "--protocol", "0.1", "--protocol", "0.2"}, "only once"},
		{"repeated --keep-snapshot", []string{"example/app", "9", "--keep-snapshot", "a", "--keep-snapshot", "b"}, "only once"},
		{"--protocol without a value", []string{"example/app", "9", "--protocol"}, "needs a value"},
		{"empty --protocol", []string{"example/app", "9", "--protocol", ""}, `""`},
		{"--keep-snapshot without a value", []string{"example/app", "9", "--keep-snapshot"}, "needs a value"},
		{"unknown flag", []string{"example/app", "9", "--nonsense"}, "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, problems, err := runLedgerCaptured(t, tc.args)
			if err == nil {
				t.Fatalf("want a usage error (exit 2), got problems %v", problems)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

// CG123-1 and CG123-2: a repository name GitHub would refuse, and an empty or
// repeated-empty --keep-snapshot, are usage errors found before either network
// call.
func TestLedgerCommand_BadInputStopsBeforeTheNetwork(t *testing.T) {
	oldSnapshot, oldExport := snapshotComments, exportLedger
	t.Cleanup(func() { snapshotComments, exportLedger = oldSnapshot, oldExport })
	calls := 0
	snapshotComments = func(string) (*unchanged.Snapshot, error) {
		calls++
		return nil, os.ErrPermission
	}
	exportLedger = func(string, int, string) error {
		calls++
		return os.ErrPermission
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"repository with a character GitHub refuses", []string{"foo!bar/repo", "9"}, "owner/repo"},
		{"repository with ..", []string{"foo/..", "9"}, "owner/repo"},
		{"empty --keep-snapshot", []string{"example/app", "9", "--keep-snapshot", ""}, "--keep-snapshot"},
		{"repeated empty --keep-snapshot", []string{"example/app", "9", "--keep-snapshot", "", "--keep-snapshot", ""}, "--keep-snapshot"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls = 0
			_, problems, err := runLedgerCaptured(t, tc.args)
			if calls != 0 {
				t.Errorf("a network seam was called %d time(s)", calls)
			}
			if err == nil {
				t.Fatalf("want a usage error (exit 2), got problems %v", problems)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

// A network or file failure is an I/O error (exit 2), not a check failure.
func TestLedgerCommand_IOFailureIsExitTwo(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerStatusBody)
	useLedgerSeams(t, snap, live)

	old := snapshotComments
	t.Cleanup(func() { snapshotComments = old })
	snapshotComments = func(string) (*unchanged.Snapshot, error) {
		return nil, os.ErrPermission
	}
	if _, problems, err := runLedgerCaptured(t, []string{"example/app", "9"}); err == nil {
		t.Fatalf("a failed comments snapshot must be exit 2, got problems %v", problems)
	}

	oldSnapshot, oldExport := snapshotComments, exportLedger
	t.Cleanup(func() { snapshotComments, exportLedger = oldSnapshot, oldExport })
	snapshotComments = func(string) (*unchanged.Snapshot, error) { return snap, nil }
	exportLedger = func(string, int, string) error { return os.ErrPermission }
	if _, problems, err := runLedgerCaptured(t, []string{"example/app", "9"}); err == nil {
		t.Fatalf("a failed ledger export must be exit 2, got problems %v", problems)
	}
	if len(live.Comments) == 0 {
		t.Fatal("fixture lost its comments")
	}
}

// The command writes nothing outside a temporary folder it deletes, unless
// --keep-snapshot names a folder; then both files stay there.
func TestLedgerCommand_SnapshotsAreKeptOnlyWhenAsked(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerStatusBody)
	useLedgerSeams(t, snap, live)

	tmp := t.TempDir()
	// os.TempDir reads TMPDIR on Unix and TMP/TEMP on Windows.
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, tmp)
	}
	if _, problems, err := runLedgerCaptured(t, []string{"example/app", "9"}); err != nil || len(problems) != 0 {
		t.Fatalf("run: %v %v", problems, err)
	}
	left, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Errorf("a run without --keep-snapshot must leave nothing behind, found %d entry/entries", len(left))
	}

	keep := t.TempDir()
	if _, problems, err := runLedgerCaptured(t, []string{"example/app", "9", "--keep-snapshot", keep}); err != nil || len(problems) != 0 {
		t.Fatalf("run with --keep-snapshot: %v %v", problems, err)
	}
	for _, name := range []string{"comments.json", "ledger.json"} {
		info, err := os.Stat(filepath.Join(keep, name))
		if err != nil || info.Size() == 0 {
			t.Errorf("--keep-snapshot must leave %s in the folder: %v", name, err)
		}
	}
}

// --allow-external-cites reaches both checks: an E9 for an outside citation
// becomes a pass, and the audit allows the same citation.
func TestLedgerCommand_AllowExternalCites(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerOutsideCiteBody)
	useLedgerSeams(t, snap, live)

	_, problems, err := runLedgerCaptured(t, []string{"example/app", "9"})
	if err != nil {
		t.Fatalf("an outside citation is a check problem, not an I/O error: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("want an E9 problem for the outside citation without the flag")
	}
	flagged := false
	for _, p := range problems {
		if strings.Contains(p, "E9") {
			flagged = true
		}
	}
	if !flagged {
		t.Errorf("want E9 among %v", problems)
	}

	if _, problems, err := runLedgerCaptured(t, []string{"example/app", "9", "--allow-external-cites"}); err != nil || len(problems) != 0 {
		t.Fatalf("--allow-external-cites must turn the E9 into a pass: %v %v", problems, err)
	}
}

// --protocol reaches both checks: the same synthetic ledger passes read as
// 0.2 and 0.3 as well as 0.1, and a protocol the parser does not know is a usage
// error rather than a check failure.
func TestLedgerCommand_ProtocolIsPassedThrough(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerStatusBody)
	useLedgerSeams(t, snap, live)

	for _, version := range []string{"0.1", "0.2", "0.3"} {
		out, problems, err := runLedgerCaptured(t, []string{"example/app", "9", "--protocol", version})
		if err != nil || len(problems) != 0 {
			t.Fatalf("--protocol %s: %v %v", version, problems, err)
		}
		if !strings.Contains(out, "Protocol: "+version) {
			t.Errorf("--protocol %s did not reach the audit:\n%s", version, out)
		}
	}
	if _, problems, err := runLedgerCaptured(t, []string{"example/app", "9", "--protocol", "0.4"}); err == nil {
		t.Errorf("an unknown protocol must be a usage error, got problems %v", problems)
	}
}

// Without --protocol, both checks read the version the ledger issue's opening
// post declares, so one command never checks one ledger under two versions
// (the maintainer's decision D2 B on PR #123). An Entry ID suffix is
// well-formed under 0.2 and not under 0.1, so the entries check passes only
// if it was given 0.2. --protocol still wins over the opening post.
func TestLedgerCommand_ProtocolFollowsTheOpeningPost(t *testing.T) {
	suffixed := strings.Replace(ledgerStatusBody, "PX-20261112T090500Z", "PX-20261112T090500Z-2", 1)
	snap, live := ledgerFixture(ledgerClaimBody, suffixed)
	live.IssueBody = strPtr("# Example ledger\n\n- **Protocol version:** 0.2\n")
	useLedgerSeams(t, snap, live)

	out, problems, err := runLedgerCaptured(t, []string{"example/app", "9"})
	if err != nil || len(problems) != 0 {
		t.Fatalf("a 0.2 ledger checked without --protocol must pass under 0.2, got %v %v\n%s", problems, err, out)
	}
	if !strings.Contains(out, "Protocol: 0.2") {
		t.Errorf("the audit did not read 0.2:\n%s", out)
	}

	_, problems, err = runLedgerCaptured(t, []string{"example/app", "9", "--protocol", "0.1"})
	if err != nil {
		t.Fatalf("--protocol 0.1: %v", err)
	}
	found := false
	for _, p := range problems {
		if strings.HasPrefix(p, "entries: ") && strings.Contains(p, "E2") {
			found = true
		}
	}
	if !found {
		t.Errorf("--protocol 0.1 must win over the opening post and fail the suffixed ID under E2, got %v", problems)
	}
}

// An opening post with no Protocol version field leaves both checks on 0.1,
// as each command does on its own.
func TestLedgerCommand_NoDeclaredProtocolIsOnePointZeroOne(t *testing.T) {
	snap, live := ledgerFixture(ledgerClaimBody, ledgerStatusBody)
	useLedgerSeams(t, snap, live)
	out, problems, err := runLedgerCaptured(t, []string{"example/app", "9"})
	if err != nil || len(problems) != 0 {
		t.Fatalf("%v %v", problems, err)
	}
	if !strings.Contains(out, "Protocol: 0.1") {
		t.Errorf("want the audit on 0.1:\n%s", out)
	}
}

// The help text lists the new command, which is the row a reader looks for.
func TestUsage_ShowsLedgerCommand(t *testing.T) {
	got := usageText(t)
	want := "ledger <owner/repo> <issue> [--protocol 0.1|0.2|0.3] [--allow-external-cites] [--keep-snapshot <dir>]"
	if !strings.Contains(got, want) {
		t.Errorf("usage does not show %q:\n%s", want, got)
	}
}

// usageText returns what usage() writes to stderr.
func usageText(t *testing.T) string {
	t.Helper()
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
	return string(b)
}

// The command is wired into the switch, not only written: the built binary
// answers `ledger` with its own usage, not with "unknown subcommand". This
// needs no network, since a usage error is refused before any call.
func TestLedgerCommand_IsWiredIntoTheBinary(t *testing.T) {
	name := "cya-check"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build cya-check: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "ledger")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("`cya-check ledger` with no arguments must exit 2")
	}
	var exit *exec.ExitError
	if !asExitError(err, &exit) || exit.ExitCode() != 2 {
		t.Fatalf("want exit 2, got %v", err)
	}
	if !strings.Contains(stderr.String(), "usage: cya-check ledger") {
		t.Errorf("the binary does not know the ledger command:\n%s", stderr.String())
	}
}

func asExitError(err error, target **exec.ExitError) bool {
	e, ok := err.(*exec.ExitError)
	if ok {
		*target = e
	}
	return ok
}
