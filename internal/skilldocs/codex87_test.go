package skilldocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Codex passed three graded R4 runs on Windows in a row on 2026-12-05 (runs 10
// to 12, #87), so neither the README nor the agent-ledger page may still say
// that it does not pass there.
func TestNoStaleCodexWindowsFailure(t *testing.T) {
	stale := []string{"Codex does not yet pass on Windows", "Codex does not pass yet on Windows"}
	for _, p := range []string{"README.md", "docs/skills/agent-ledger.md"} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(string(b)), " ")
		for _, s := range stale {
			if strings.Contains(text, s) {
				t.Errorf("%s still says %q", p, s)
			}
		}
	}
}
