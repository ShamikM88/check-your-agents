package lifecycle

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

type auditFixtureSuite struct {
	Cases []auditFixtureCase `json:"cases"`
}

type auditFixtureCase struct {
	Name       string          `json:"name"`
	Rows       []string        `json:"rows,omitempty"`
	Snapshot   json.RawMessage `json:"snapshot"`
	Export     *auditExportRun `json:"export,omitempty"`
	Args       []string        `json:"args,omitempty"`
	ExitCode   int             `json:"exit_code"`
	Contains   []string        `json:"contains,omitempty"`
	NotContain []string        `json:"not_contains,omitempty"`
}

// auditExportRun runs `lifecycle export` against a fake gh that prints
// GHIssue for the issue request and GHPages for the comments request.
type auditExportRun struct {
	GHIssue       string   `json:"gh_issue"`
	GHPages       string   `json:"gh_pages"`
	GHStderr      string   `json:"gh_stderr,omitempty"`
	ExistingMode  int      `json:"existing_mode,omitempty"`
	WantMode      int      `json:"want_mode,omitempty"`
	WantFile      bool     `json:"want_file"`
	AuditContains []string `json:"audit_contains,omitempty"`
}

// buildAuditChecker builds cya-check, or uses CYA_AUDIT_BIN when it is set,
// so the same fixtures can be run against an earlier build.
func buildAuditChecker(t *testing.T) string {
	t.Helper()
	if bin := os.Getenv("CYA_AUDIT_BIN"); bin != "" {
		return bin
	}
	name := "cya-check"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/cya-check")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build cya-check for CLI audit fixtures: %v\n%s", err, out)
	}
	return bin
}

func TestLifecycleLiveAuditSyntheticMatrix(t *testing.T) {
	runAuditFixtures(t, "matrix.json")
}

// TestLifecycleAuditReviewRound1 holds at least one case for every row of
// PR #60's review round 1 findings ledger; each case names its rows.
func TestLifecycleAuditReviewRound1(t *testing.T) {
	runAuditFixtures(t, "review-round-1.json")
}

func runAuditFixtures(t *testing.T, name string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle-audit", name))
	if err != nil {
		t.Fatalf("read synthetic audit fixtures: %v", err)
	}
	var suite auditFixtureSuite
	if err := json.Unmarshal(data, &suite); err != nil {
		t.Fatalf("decode synthetic audit fixtures: %v", err)
	}
	if len(suite.Cases) == 0 {
		t.Fatal("synthetic audit fixtures are empty")
	}
	bin := buildAuditChecker(t)
	for _, tc := range suite.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			if len(tc.Rows) > 0 {
				t.Logf("ledger rows: %s", strings.Join(tc.Rows, ", "))
			}
			if tc.Export != nil {
				runExportFixture(t, bin, tc)
				return
			}
			if len(tc.Snapshot) == 0 {
				t.Fatal("fixture has no snapshot")
			}
			path := filepath.Join(t.TempDir(), "snapshot.json")
			if err := os.WriteFile(path, tc.Snapshot, 0600); err != nil {
				t.Fatalf("write fixture snapshot: %v", err)
			}
			args := append([]string{"lifecycle", "audit", path}, tc.Args...)
			checkAuditRun(t, bin, args, tc.ExitCode, tc.Contains, tc.NotContain)
		})
	}
}

func checkAuditRun(t *testing.T, bin string, args []string, wantExit int, contains, notContain []string) {
	t.Helper()
	out, runErr := exec.Command(bin, args...).CombinedOutput()
	exitCode := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			t.Fatalf("run %v: %v\n%s", args, runErr, out)
		}
		exitCode = exitErr.ExitCode()
	}
	if exitCode != wantExit {
		t.Errorf("exit code = %d, want %d; output:\n%s", exitCode, wantExit, out)
	}
	output := strings.ReplaceAll(string(out), "\r\n", "\n")
	for _, want := range contains {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q:\n%s", want, output)
		}
	}
	for _, unwanted := range notContain {
		if strings.Contains(output, unwanted) {
			t.Errorf("output unexpectedly contains %q:\n%s", unwanted, output)
		}
	}
}

func runExportFixture(t *testing.T, bin string, tc auditFixtureCase) {
	t.Helper()
	ex := tc.Export
	if (ex.ExistingMode != 0 || ex.WantMode != 0) && runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are unavailable on Windows")
	}
	_, dir := buildReviewFakeGH(t)
	configureReviewFakeGH(t, dir, ex.GHIssue, ex.GHPages, ex.GHStderr != "", ex.GHStderr)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if ex.ExistingMode != 0 {
		if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, os.FileMode(ex.ExistingMode)); err != nil {
			t.Fatal(err)
		}
	}
	checkAuditRun(t, bin, []string{"lifecycle", "export", "example/app", "20", path}, tc.ExitCode, tc.Contains, tc.NotContain)
	info, err := os.Stat(path)
	switch {
	case !ex.WantFile && ex.ExistingMode == 0 && err == nil:
		t.Errorf("export wrote %s although it failed", path)
	case ex.WantFile && err != nil:
		t.Fatalf("export did not write the snapshot: %v", err)
	}
	if ex.WantMode != 0 && err == nil && info.Mode().Perm() != os.FileMode(ex.WantMode) {
		t.Errorf("snapshot mode = %04o, want %04o", info.Mode().Perm(), ex.WantMode)
	}
	if len(ex.AuditContains) > 0 {
		checkAuditRun(t, bin, []string{"lifecycle", "audit", path, "--as-of", "2026-11-20T12:00:00Z"}, 0, ex.AuditContains, nil)
	}
}

func TestLifecycleAuditExportedEntriesRequireSourceAndTime(t *testing.T) {
	body := "### CLAIM · example/app#20 · Agent A (Model 1)\n" +
		"- **Entry ID:** AA-20261120T080000Z\n" +
		"- **Task ID:** example/app#20\n" +
		"- **Type:** CLAIM\n" +
		"- **Actor:** Agent A, model Model 1 (self-declared)\n" +
		"- **Scope:** src/main.go\n" +
		"- **Base commit:** abcdef1\n"
	problems := entry.Check(body, entry.Options{Exported: true})
	joined := strings.Join(problems, "\n")
	if !strings.Contains(joined, "E8: an exported entry requires Source URI") ||
		!strings.Contains(joined, "E8: an exported entry requires Time") {
		t.Fatalf("expected the existing E8 checks to require Source URI and Time, got:\n%s", joined)
	}
}
