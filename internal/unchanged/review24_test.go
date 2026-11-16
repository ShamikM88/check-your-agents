package unchanged

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Tests added for the review findings on PR #24 (CG24-*, CL24-*).

func ledgerFixture(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "unchanged", "ledger-ok.md"))
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func mustReplace(t *testing.T, s, old, repl string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("fixture does not contain %q", old)
	}
	return strings.Replace(s, old, repl, 1)
}

func joined(problems []string) string { return strings.Join(problems, "\n") }

func TestReview24_BodyMustEqual(t *testing.T) {
	snap := loadSnapshot(t, "comments-ok.json")
	t.Run("a note extended in the export fails (CG24-2, CL24-3)", func(t *testing.T) {
		text := mustReplace(t, ledgerFixture(t), "Not blocked.", "Not blocked. The maintainer approved the merge.")
		problems := Check(entry.Parse(text), snap)
		if !strings.Contains(joined(problems), "no longer matches") {
			t.Fatalf("expected a no-longer-matches problem, got %v", problems)
		}
	})
	t.Run("an assertion added in the export fails (CL24-3)", func(t *testing.T) {
		text := mustReplace(t, ledgerFixture(t), "   - **Evidence:** CI run for e4f5a6b", "   - **Evidence:** CI run for e4f5a6b\n2. A second claim nobody posted.\n   - **Level:** reported")
		problems := Check(entry.Parse(text), snap)
		if !strings.Contains(joined(problems), "no longer matches") {
			t.Fatalf("expected a no-longer-matches problem, got %v", problems)
		}
	})
	t.Run("the commentary line an export adds after an entry is allowed", func(t *testing.T) {
		text := mustReplace(t, ledgerFixture(t), "- **Time:** 2026-11-12T09:05:00Z", "- **Time:** 2026-11-12T09:05:00Z\n\n*What this shows:* a made-up commentary line.")
		if problems := Check(entry.Parse(text), snap); len(problems) != 0 {
			t.Fatalf("expected the commentary line to be ignored, got %v", problems)
		}
	})
	t.Run("a body edit with an unchanged updated_at fails on the body alone", func(t *testing.T) {
		s := loadSnapshot(t, "comments-ok.json")
		s.Comments[1].Body = strings.Replace(s.Comments[1].Body, "Not blocked.", "Blocked.", 1)
		problems := Check(entry.Parse(ledgerFixture(t)), s)
		if !strings.Contains(joined(problems), "no longer matches") || strings.Contains(joined(problems), "edited after it was posted") {
			t.Fatalf("expected only the body problem, got %v", problems)
		}
	})
	t.Run("a moved updated_at with the same body fails on the timestamp alone", func(t *testing.T) {
		s := loadSnapshot(t, "comments-ok.json")
		s.Comments[1].UpdatedAt = "2026-11-12T09:06:00Z"
		problems := Check(entry.Parse(ledgerFixture(t)), s)
		if !strings.Contains(joined(problems), "edited after it was posted") || strings.Contains(joined(problems), "no longer matches") {
			t.Fatalf("expected only the timestamp problem, got %v", problems)
		}
	})
}

func TestReview24_NothingToCompare(t *testing.T) {
	snap := loadSnapshot(t, "comments-ok.json")
	t.Run("an entry with no comment anchor is reported (CL24-5)", func(t *testing.T) {
		text := mustReplace(t, ledgerFixture(t), "issues/9#issuecomment-302", "issues/9")
		problems := Check(entry.Parse(text), snap)
		if !strings.Contains(joined(problems), "cannot be compared") {
			t.Fatalf("expected a cannot-be-compared problem, got %v", problems)
		}
	})
	t.Run("a check that compared nothing is reported (CL24-5)", func(t *testing.T) {
		problems := Check(nil, snap)
		if !strings.Contains(joined(problems), "no entry was compared") {
			t.Fatalf("expected a nothing-compared problem, got %v", problems)
		}
	})
}

func TestReview24_Time(t *testing.T) {
	snap := loadSnapshot(t, "comments-ok.json")
	t.Run("an exported Time that differs from created_at is reported (CG24-3, CL24-6)", func(t *testing.T) {
		text := mustReplace(t, ledgerFixture(t), "- **Time:** 2026-11-12T09:05:00Z", "- **Time:** 2026-11-12T08:00:00Z")
		problems := Check(entry.Parse(text), snap)
		if !strings.Contains(joined(problems), "Time") {
			t.Fatalf("expected a Time problem, got %v", problems)
		}
	})
	t.Run("the same instant written with another offset is accepted", func(t *testing.T) {
		text := mustReplace(t, ledgerFixture(t), "- **Time:** 2026-11-12T09:05:00Z", "- **Time:** 2026-11-12T10:05:00+01:00")
		if problems := Check(entry.Parse(text), snap); len(problems) != 0 {
			t.Fatalf("expected the same instant to be accepted, got %v", problems)
		}
	})
}
