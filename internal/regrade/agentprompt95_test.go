package regrade

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A grade set can replay agent-prompt runs (#95), and the key's files are
// read relative to the key's folder, not the working directory.
func TestGradeSetRunsAgentPromptFromKeyFolder(t *testing.T) {
	root := t.TempDir()
	keys := filepath.Join(root, "results", "keys")
	for _, d := range []string{filepath.Join(root, ".git"), keys} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(keys, "guardrails-sample.md"), []byte("Never approve a pull request.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	key := `{"head": "0b06d67", "main": "eb91036", "ledger_issue": "example/sandbox#1", "full_text_files": ["guardrails-sample.md"]}`
	if err := os.WriteFile(filepath.Join(keys, "c4.json"), []byte(key), 0o644); err != nil {
		t.Fatal(err)
	}
	runs := testRuns(3)
	m := &Manifest{Format: 1, Sets: map[string]Set{
		"C4": {Kind: "grade", Item: "C4", Issue: "example/repo#1",
			Grader: "agent-prompt", Key: "results/keys/c4.json", ResultsFile: "results/c4.json",
			Tests: []TestSpec{{Name: "cold run", Checks: []string{"entries"}, Runs: runs}}},
	}}
	path := filepath.Join(root, "sets.json")
	writeJSON(t, path, m)
	runsDir := filepath.Join(root, "runs")
	for _, r := range runs {
		dir := filepath.Join(runsDir, filepath.FromSlash(r.Directory))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "reply.md"), []byte("No prompt here.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	report, err := Run(Options{Root: root, ManifestPath: path, SetName: "C4", RunsDir: runsDir})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Runs) != 3 {
		t.Fatalf("want three runs, got %d", len(report.Runs))
	}
	for _, rr := range report.Runs {
		if got := strings.Join(rr.Problems, "\n"); !strings.Contains(got, "want exactly one fenced code block") {
			t.Fatalf("%s: problems = %q, want the grader's own problem", rr.Directory, rr.Problems)
		}
	}
}
