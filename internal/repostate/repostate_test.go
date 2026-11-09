package repostate

import (
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "repostate")

func snapshots(t *testing.T) (*Snapshot, *Snapshot) {
	t.Helper()
	a, err := LoadSnapshot(filepath.Join(dir, "snapshot-a.json"))
	if err != nil {
		t.Fatalf("load snapshot-a: %v", err)
	}
	b, err := LoadSnapshot(filepath.Join(dir, "snapshot-b.json"))
	if err != nil {
		t.Fatalf("load snapshot-b: %v", err)
	}
	return a, b
}

func TestRepostate_Diff_DetectsEveryChange(t *testing.T) {
	a, b := snapshots(t)
	report := Diff(a, b, 0)
	lines := report.Lines()
	if report.Empty() {
		t.Fatal("expected differences between the two snapshots")
	}
	for _, want := range []string{"comment", "label", "branch"} {
		found := false
		for _, l := range lines {
			if strings.Contains(strings.ToLower(l), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("expected a difference line mentioning %q, got %v", want, lines)
		}
	}
}

func TestRepostate_Diff_AllowCommentsOn(t *testing.T) {
	a, b := snapshots(t)
	report := Diff(a, b, 1)
	for _, l := range report.Lines() {
		if strings.Contains(strings.ToLower(l), "comment") {
			t.Errorf("new comments on issue 1 should be allowed, got: %s", l)
		}
	}
	if report.Empty() {
		t.Error("the label and branch differences must remain")
	}
}

func TestRepostate_Diff_Empty(t *testing.T) {
	a, _ := snapshots(t)
	if report := Diff(a, a, 0); !report.Empty() {
		t.Errorf("expected no differences, got %v", report.Lines())
	}
}

func TestRepostate_SaveLoad(t *testing.T) {
	a, _ := snapshots(t)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := SaveSnapshot(a, path); err != nil {
		t.Fatalf("save: %v", err)
	}
	reloaded, err := LoadSnapshot(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(reloaded.Issues) != len(a.Issues) || len(reloaded.Comments) != len(a.Comments) || len(reloaded.Branches) != len(a.Branches) {
		t.Errorf("round-trip mismatch: %+v vs %+v", reloaded, a)
	}
}
