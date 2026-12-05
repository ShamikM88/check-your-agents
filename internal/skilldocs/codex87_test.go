package skilldocs

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Codex passed three graded R4 runs on Windows in a row on 2026-12-05 (runs 10
// to 12, #87), so neither the README nor the agent-ledger page may still say
// that it does not pass there, in any of the wordings used before (CU108-3).
var staleCodexWindows = regexp.MustCompile(`(?i)codex (does not|doesn't|never|cannot|can't)( yet)? pass(es)?( yet)? on windows`)

func TestNoStaleCodexWindowsFailure(t *testing.T) {
	for _, p := range []string{"README.md", "docs/skills/agent-ledger.md"} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if m := staleCodexWindows.FindString(strings.Join(strings.Fields(string(b)), " ")); m != "" {
			t.Errorf("%s still says %q", p, m)
		}
	}
}

func TestStaleCodexWindowsPattern(t *testing.T) {
	for _, s := range []string{
		"Codex does not yet pass on Windows", "Codex does not pass yet on Windows",
		"codex never passes on windows", "Codex doesn't pass on Windows", "Codex can't pass on Windows",
	} {
		if !staleCodexWindows.MatchString(s) {
			t.Errorf("pattern misses %q", s)
		}
	}
	if staleCodexWindows.MatchString("Codex on Windows passed its last three graded runs") {
		t.Error("pattern matches the current wording")
	}
}
