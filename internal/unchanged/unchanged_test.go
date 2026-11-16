package unchanged

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

func loadLedger(t *testing.T) []entry.Entry {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "unchanged", "ledger-ok.md"))
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	entries := entry.Parse(string(b))
	if len(entries) == 0 {
		t.Fatal("no entries parsed from the fixture ledger")
	}
	return entries
}

func loadSnapshot(t *testing.T, name string) *Snapshot {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "unchanged", name))
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	var snap Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}
	return &snap
}

func TestUnchanged_Check(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		// Every entry still equals its live comment, and no comment was
		// edited after it was posted.
		if problems := Check(loadLedger(t), loadSnapshot(t, "comments-ok.json")); len(problems) != 0 {
			t.Fatalf("expected the fixture ledger to match the snapshot, got:\n%s", strings.Join(problems, "\n"))
		}
	})
	t.Run("fail on an edited comment", func(t *testing.T) {
		// Comment 302 was edited after posting: its body no longer
		// matches the exported text and its updated_at moved.
		problems := Check(loadLedger(t), loadSnapshot(t, "comments-edited.json"))
		joined := strings.Join(problems, "\n")
		if len(problems) == 0 {
			t.Fatal("expected a problem when a comment was edited after posting")
		}
		if !strings.Contains(joined, "PX-20261112T090500Z") {
			t.Errorf("expected the problem to name the entry whose comment was edited, got %v", problems)
		}
		if !strings.Contains(joined, "edited") {
			t.Errorf("expected the problem to say the comment was edited, got %v", problems)
		}
	})
	t.Run("fail on a comment missing from the snapshot", func(t *testing.T) {
		snap := loadSnapshot(t, "comments-ok.json")
		snap.Comments = snap.Comments[:1] // comments 302 and 303 gone
		problems := Check(loadLedger(t), snap)
		if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "302") {
			t.Fatalf("expected a problem naming comment 302, got %v", problems)
		}
	})
}

func TestUnchanged_CheckFile(t *testing.T) {
	problems, err := CheckFile(
		filepath.Join("..", "..", "testdata", "unchanged", "ledger-ok.md"),
		filepath.Join("..", "..", "testdata", "unchanged", "comments-ok.json"))
	if err != nil {
		t.Fatalf("CheckFile: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("expected the fixture files to match, got:\n%s", strings.Join(problems, "\n"))
	}
}
