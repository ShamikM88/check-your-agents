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
	// CU111-7: one passage, with the condition, what happens and the way
	// round it, so the check fails if the statement is split or cut.
	const want = "Known limit: a line of the entry that starts with `'@`, whatever follows it, ends the here-string there, " +
		"so the rest of the entry is cut off and PowerShell reads it as commands. Entries rarely hold such a line. " +
		"If one must, post it from Git Bash."
	if !strings.Contains(text, want) {
		t.Errorf("docs/skills/agent-ledger.md does not hold the known-limit passage %q", want)
	}
}
