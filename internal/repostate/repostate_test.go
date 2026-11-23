package repostate

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "repostate")

func mustDiff(t *testing.T, a, b *Snapshot, allow int) *DiffReport {
	t.Helper()
	d, err := Diff(a, b, allow)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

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
	report := mustDiff(t, a, b, 0)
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
	report := mustDiff(t, a, b, 1)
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
	if report := mustDiff(t, a, a, 0); !report.Empty() {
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

func TestRepostate_Diff_CommentBodyChanged(t *testing.T) {
	a := &Snapshot{Comments: []Comment{
		{Issue: 1, ID: 10, BodySHA256: "aaa"},
		{Issue: 1, ID: 11, BodySHA256: "bbb"},
	}}
	b := &Snapshot{Comments: []Comment{
		{Issue: 1, ID: 10, BodySHA256: "ccc"},
		{Issue: 1, ID: 11, BodySHA256: "bbb"},
	}}
	lines := mustDiff(t, a, b, 0).Lines()
	found := false
	for _, l := range lines {
		if strings.Contains(l, "comment changed") && strings.Contains(l, "10") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a changed comment body to be reported, got %v", lines)
	}
}

func TestRepostate_Diff_DeterministicOrder(t *testing.T) {
	a := &Snapshot{}
	b := &Snapshot{}
	for i := 1; i <= 5; i++ {
		a.Issues = append(a.Issues, Issue{Number: i, State: "open", Title: fmt.Sprintf("synthetic issue %d", i)})
		b.Issues = append(b.Issues, Issue{Number: i, State: "closed", Title: fmt.Sprintf("synthetic issue %d", i)})
		a.Branches = append(a.Branches, Branch{Name: fmt.Sprintf("feat/%d", i), Head: "aaaaaaa"})
		b.Branches = append(b.Branches, Branch{Name: fmt.Sprintf("feat/%d", i), Head: "bbbbbbb"})
		a.Pulls = append(a.Pulls, Pull{Number: i, State: "open", Head: "aaaaaaa"})
		b.Pulls = append(b.Pulls, Pull{Number: i, State: "closed", Head: "bbbbbbb"})
	}
	want := strings.Join(mustDiff(t, a, b, 0).Lines(), "\n")
	for i := 0; i < 20; i++ {
		if got := strings.Join(mustDiff(t, a, b, 0).Lines(), "\n"); got != want {
			t.Fatalf("diff output differs across runs:\nfirst:\n%s\nlater:\n%s", want, got)
		}
	}
	d := mustDiff(t, a, b, 0)
	if !sort.StringsAreSorted(d.IssuesChanged) ||
		!sort.StringsAreSorted(d.BranchesChanged) ||
		!sort.StringsAreSorted(d.PullsChanged) {
		t.Fatal("expected the changed collections to be sorted")
	}
}
