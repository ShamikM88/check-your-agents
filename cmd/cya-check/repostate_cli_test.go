package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Review round 2 on PR #59: the repostate command line. Synthetic data only.

const (
	testRole     = "CYA_CHECK_TEST_ROLE"
	ghStallFor   = 20 * time.Second
	roleMain     = "main"
	roleGhStalls = "gh-stalls"
)

// TestMain lets this test binary stand in for cya-check itself (so a test
// sees the real exit code, output and files) or for a gh that stalls.
func TestMain(m *testing.M) {
	switch os.Getenv(testRole) {
	case roleMain:
		main()
		os.Exit(0)
	case roleGhStalls:
		time.Sleep(ghStallFor)
		os.Exit(3)
	}
	os.Exit(m.Run())
}

func runCLI(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), testRole+"="+roleMain)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), out.String(), errOut.String()
	} else if err != nil {
		t.Fatal(err)
	}
	return 0, out.String(), errOut.String()
}

const cliIssue = `{"number":%d,"state":"open","title":"Ledger","labels":[],"body_sha256":"aa","assignee_ids":[],"milestone_number":null}`

func cliSnapshot(t *testing.T, name string, issues []int, comments string) string {
	t.Helper()
	var rows []string
	for _, n := range issues {
		rows = append(rows, fmt.Sprintf(cliIssue, n))
	}
	body := `{"format_version":2,"issues":[` + strings.Join(rows, ",") + `],"comments":[` + comments + `],` +
		`"labels":[],"branches":[],"pulls":[{"number":57,"state":"open","head":"abc","base_ref":"main","draft":true,` +
		`"body_sha256":"bb","title":"Change","labels":[],"requested_reviewers":[],"auto_merge":false,` +
		`"assignee_ids":[],"milestone_number":null}],"reviews":[],"review_comments":[],"review_threads":[],"reactions":[]}`
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// PX59-9 at the command line, with and without --json.
func TestRepostateCLI_AllowanceForRemovedIssue(t *testing.T) {
	before := cliSnapshot(t, "before.json", []int{1, 8}, ``)
	after := cliSnapshot(t, "after.json", []int{1}, `{"issue":8,"id":23,"body_sha256":"cc"}`)

	for _, withJSON := range []bool{false, true} {
		name := "text"
		if withJSON {
			name = "json"
		}
		t.Run("removed issue/"+name, func(t *testing.T) {
			args := []string{"repostate", "diff", before, after, "--allow-comments-on", "8"}
			out := filepath.Join(t.TempDir(), "diff.json")
			if withJSON {
				args = append(args, "--json", out)
			}
			code, stdout, stderr := runCLI(t, args...)
			if code != 1 || !strings.Contains(stdout, "issue removed: #8 Ledger (open)") ||
				!strings.Contains(stdout, "comment added on issue 8 (id 23)") {
				t.Fatalf("want exit 1 with the full diff; got %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			if withJSON {
				data, err := os.ReadFile(out)
				if err != nil || !strings.Contains(string(data), `"#8 Ledger (open)"`) || !strings.Contains(string(data), `"id": 23`) {
					t.Fatalf("want the full diff in the JSON file; got %s, %v", data, err)
				}
			}
		})
		for _, allow := range []string{"57", "99"} {
			t.Run("usage error "+allow+"/"+name, func(t *testing.T) {
				args := []string{"repostate", "diff", before, after, "--allow-comments-on", allow}
				out := filepath.Join(t.TempDir(), "diff.json")
				if withJSON {
					args = append(args, "--json", out)
				}
				code, stdout, stderr := runCLI(t, args...)
				if code != 2 || !strings.Contains(stderr, "--allow-comments-on "+allow+": not an issue") {
					t.Fatalf("want a usage error (exit 2); got %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
				}
				if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("a usage error must write no JSON file: %v", err)
				}
			})
		}
	}
}

// PX59-11: --allow-comments-on given more than once is a usage error, in
// either order and with the same value twice.
func TestRepostateCLI_AllowanceGivenTwice(t *testing.T) {
	before := cliSnapshot(t, "before.json", []int{8}, ``)
	after := cliSnapshot(t, "after.json", []int{8}, `{"issue":8,"id":23,"body_sha256":"cc"}`)
	for _, pair := range [][2]string{{"57", "8"}, {"8", "57"}, {"8", "8"}} {
		t.Run(pair[0]+" then "+pair[1], func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "repostate", "diff", before, after,
				"--allow-comments-on", pair[0], "--allow-comments-on", pair[1])
			if code != 2 || !strings.Contains(stderr, "--allow-comments-on given more than once") {
				t.Fatalf("want a usage error (exit 2); got %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
		})
	}
	// Once is still fine.
	if code, stdout, stderr := runCLI(t, "repostate", "diff", before, after, "--allow-comments-on", "8"); code != 0 {
		t.Fatalf("want exit 0 with the one allowance; got %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
}

// PX59-6, the deadline part: on timeout the snapshot fails with an error and
// writes no file.
func TestRepostateCLI_SnapshotDeadline(t *testing.T) {
	tmp := t.TempDir()
	name := "gh"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := os.OpenFile(filepath.Join(tmp, name), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	_, copyErr := io.Copy(dst, src)
	src.Close()
	if err := dst.Close(); copyErr != nil || err != nil {
		t.Fatalf("copy synthetic gh: %v, %v", copyErr, err)
	}
	t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(testRole, roleGhStalls)

	old := repostateSnapshotLimit
	repostateSnapshotLimit = 500 * time.Millisecond
	t.Cleanup(func() { repostateSnapshotLimit = old })

	out := filepath.Join(tmp, "snapshot.json")
	start := time.Now()
	_, err = runRepostate([]string{"snapshot", "example/app", out})
	if took := time.Since(start); !errors.Is(err, context.DeadlineExceeded) || took > ghStallFor/2 {
		t.Fatalf("want a deadline error well before the stall ends; got %v after %s", err, took)
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a timed-out snapshot must write no file: %v", err)
	}
}
