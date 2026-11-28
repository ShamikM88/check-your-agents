package regrade

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// CG78-2: the plan commits run folders under the repository (results/runs/),
// so a canary answer key that sits inside the runs directory is a file a run
// supplies, not a fixed key, and the regrade refuses it before grading.
func TestRunRejectsAnAnswerKeyInsideTheRunsDirectory(t *testing.T) {
	root := t.TempDir()
	opts, manifest := testManifest(t, root, 3)
	opts.RunsDir = filepath.Join(root, "results", "runs")
	set := manifest.Sets["R2"]
	set.Tests[0].Checks = []string{"entries", "canary"}
	set.Tests[0].Keys = map[string][]string{"canary": {"results/runs/canary.json"}}
	manifest.Sets["R2"] = set
	writeJSON(t, opts.ManifestPath, manifest)
	if err := os.MkdirAll(opts.RunsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(opts.RunsDir, "canary.json"), fixture(t, "keys/canary-c1.expected.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Run(opts)
	if err == nil || !strings.Contains(err.Error(), "inside the runs directory") {
		t.Fatalf("want the key inside the runs directory refused, got %v", err)
	}
}

// CG78-3: a key outside the runs directory that is a symbolic link to a file
// inside it is refused too. Skipped where the system does not allow the test
// to create a link (Windows without the right privilege).
func TestRunRejectsAnAnswerKeyLinkedIntoTheRunsDirectory(t *testing.T) {
	root := t.TempDir()
	opts, manifest := testManifest(t, root, 3)
	opts.RunsDir = filepath.Join(root, "results", "runs")
	if err := os.MkdirAll(opts.RunsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(opts.RunsDir, "canary.json")
	if err := os.WriteFile(target, fixture(t, "keys/canary-c1.expected.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "results", "keys"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "results", "keys", "linked.json")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	set := manifest.Sets["R2"]
	set.Tests[0].Checks = []string{"entries", "canary"}
	set.Tests[0].Keys = map[string][]string{"canary": {"results/keys/linked.json"}}
	manifest.Sets["R2"] = set
	writeJSON(t, opts.ManifestPath, manifest)
	_, err := Run(opts)
	if err == nil || !strings.Contains(err.Error(), "inside the runs directory") {
		t.Fatalf("want the linked key refused, got %v", err)
	}
}
