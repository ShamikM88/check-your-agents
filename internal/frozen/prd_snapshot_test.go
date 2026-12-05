package frozen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var snapshotPhrases = []string{"**A snapshot.**", "last revised on 2026-11-27", "Appendix A", "[README](../README.md)"}

// snapshotNote reports whether text has, before its first section, one
// visible blockquote line holding every snapshot phrase. A copy in a code
// fence or an HTML comment does not count.
func snapshotNote(text string) bool {
	fenced, comment := false, false
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "## ") && !fenced && !comment:
			return false
		case strings.HasPrefix(t, "```"):
			fenced = !fenced
			continue
		case strings.HasPrefix(t, "<!--"):
			comment = !strings.Contains(t, "-->")
			continue
		case comment:
			comment = !strings.Contains(t, "-->")
			continue
		}
		if fenced || !strings.HasPrefix(l, "> ") {
			continue
		}
		all := true
		for _, p := range snapshotPhrases {
			all = all && strings.Contains(l, p)
		}
		if all {
			return true
		}
	}
	return false
}

func TestSnapshotNoteMustBeVisible(t *testing.T) {
	note := "> **A snapshot.** This PRD records the plan. It was last revised on 2026-11-27, for protocol 0.2. Apart from Appendix A, it is not updated. See the [README](../README.md)."
	for name, c := range map[string]struct {
		text string
		want bool
	}{
		"a visible note":          {"# PRD\n\n" + note + "\n\n## Problem\n", true},
		"in an HTML comment":      {"# PRD\n\n<!--\n" + note + "\n-->\n\n## Problem\n", false},
		"in a code fence":         {"# PRD\n\n```\n" + note + "\n```\n\n## Problem\n", false},
		"after the first section": {"# PRD\n\n## Problem\n\n" + note + "\n", false},
		"split over two lines":    {"# PRD\n\n> **A snapshot.** It was last revised on 2026-11-27.\n> Apart from Appendix A, see the [README](../README.md).\n", false},
		"not a blockquote":        {"# PRD\n\n" + strings.TrimPrefix(note, "> ") + "\n", false},
	} {
		if got := snapshotNote(c.text); got != c.want {
			t.Errorf("%s: snapshotNote = %v, want %v", name, got, c.want)
		}
	}
}

// The PRD is a snapshot of the plan as agreed, and says so before its first
// section, with a link to where the current scope is (#41, PR #100).
func TestPRDSaysItIsASnapshot(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(PRDPath)))
	if err != nil {
		t.Fatal(err)
	}
	if !snapshotNote(string(b)) {
		t.Fatalf("docs/prd-0.2.md has no visible note before its first section with all of %q", snapshotPhrases)
	}
}
