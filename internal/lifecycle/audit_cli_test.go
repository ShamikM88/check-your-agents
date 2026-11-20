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
	Snapshot   json.RawMessage `json:"snapshot"`
	Args       []string        `json:"args,omitempty"`
	ExitCode   int             `json:"exit_code"`
	Contains   []string        `json:"contains,omitempty"`
	NotContain []string        `json:"not_contains,omitempty"`
}

func buildAuditChecker(t *testing.T) string {
	t.Helper()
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
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lifecycle-audit", "matrix.json"))
	if err != nil {
		t.Fatalf("read synthetic audit matrix: %v", err)
	}
	var suite auditFixtureSuite
	if err := json.Unmarshal(data, &suite); err != nil {
		t.Fatalf("decode synthetic audit matrix: %v", err)
	}
	if len(suite.Cases) == 0 {
		t.Fatal("synthetic audit matrix is empty")
	}
	bin := buildAuditChecker(t)
	for _, tc := range suite.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			if len(tc.Snapshot) == 0 {
				t.Fatal("fixture has no snapshot")
			}
			path := filepath.Join(t.TempDir(), "snapshot.json")
			if err := os.WriteFile(path, tc.Snapshot, 0600); err != nil {
				t.Fatalf("write fixture snapshot: %v", err)
			}
			args := []string{"lifecycle", "audit", path}
			args = append(args, tc.Args...)
			out, runErr := exec.Command(bin, args...).CombinedOutput()
			exitCode := 0
			if runErr != nil {
				var exitErr *exec.ExitError
				if !errors.As(runErr, &exitErr) {
					t.Fatalf("run lifecycle audit: %v\n%s", runErr, out)
				}
				exitCode = exitErr.ExitCode()
			}
			if exitCode != tc.ExitCode {
				t.Errorf("exit code = %d, want %d; output:\n%s", exitCode, tc.ExitCode, out)
			}
			output := string(out)
			for _, want := range tc.Contains {
				if !strings.Contains(output, want) {
					t.Errorf("output does not contain %q:\n%s", want, output)
				}
			}
			for _, unwanted := range tc.NotContain {
				if strings.Contains(output, unwanted) {
					t.Errorf("output unexpectedly contains %q:\n%s", unwanted, output)
				}
			}
		})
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
