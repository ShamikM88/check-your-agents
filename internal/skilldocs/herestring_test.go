package skilldocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// CU104-2: in a PowerShell single-quoted here-string, any line that starts
// with '@ ends the string early, so an entry holding such a line is cut short
// (CU111-5: not only a line that is exactly '@). The maintainer chose on 2026-12-06 to record this as a known limit
// on the agent-ledger page rather than change the skill.
func TestHereStringKnownLimitRecorded(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "skills", "agent-ledger.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(b)), " ")
	for _, want := range []string{
		"Known limit:",
		"a line of the entry that starts with `'@`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("docs/skills/agent-ledger.md does not say %q", want)
		}
	}
}
