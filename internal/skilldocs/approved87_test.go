package skilldocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The agent-ledger skill's Windows wording and its compatibility line are
// the text the maintainer approved word for word on #87 on 2026-12-05 (V4b
// and C1). A prompt file changes only with that approval, so any other
// wording fails here until the test is updated with a new approval.
const (
	approvedWindows87 = `**On Windows.** If your shell is Git Bash, run the commands as they are. If it is Windows PowerShell, use the PowerShell forms. Get the time with ` + "`" + `[DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')` + "`" + ` and type it into the entry. Write the entry in a single-quoted here-string, with ` + "`" + `@'` + "`" + ` at the end of the line before it and ` + "`" + `'@` + "`" + ` at the start of the line after it: a double-quoted one reads each backtick as an escape, so ` + "`" + `` + "`" + ` ` + "`" + `n ` + "`" + `` + "`" + ` becomes a line break. In the same command that pipes the entry to ` + "`" + `gh` + "`" + `, first set ` + "`" + `$OutputEncoding = New-Object System.Text.UTF8Encoding $false` + "`" + `. The default turns every ` + "`" + `·` + "`" + ` into ` + "`" + `?` + "`" + `, and ` + "`" + `[System.Text.Encoding]::UTF8` + "`" + ` adds a byte-order mark. Don't pass an entry from PowerShell into Git Bash, because PowerShell reads the text first.`
	approvedCompat87  = `compatibility: Requires the GitHub CLI (gh) signed in with read and comment access to the ledger issue, the git CLI, and a POSIX date command or, on Windows, PowerShell. No other tools, no network access beyond gh, no file writes.`
)

func TestAgentLedgerWindowsWordingIsApproved(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "skills", "agent-ledger", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	skill := strings.ReplaceAll(string(b), "\r\n", "\n")
	lines := strings.Split(skill, "\n")
	var windows, compat []string
	for _, l := range lines {
		if strings.HasPrefix(l, "**On Windows.**") {
			windows = append(windows, l)
		}
		if strings.HasPrefix(l, "compatibility: ") {
			compat = append(compat, l)
		}
	}
	if len(windows) != 1 || windows[0] != approvedWindows87 {
		t.Errorf("the On Windows paragraph is not the approved V4b text:\n got %q\nwant %q", windows, approvedWindows87)
	}
	if len(compat) != 1 || compat[0] != approvedCompat87 {
		t.Errorf("the compatibility line is not the approved C1 text:\n got %q\nwant %q", compat, approvedCompat87)
	}
}

// approvedLink87 is the evidence-link sentence the maintainer approved word
// for word on #87 on 2026-12-06 (decision 1A), after three of four Codex runs
// linked a comment ID that does not exist.
const approvedLink87 = "Copy a comment link from what GitHub shows you, such as the URL `gh issue comment` prints; never write a comment ID from memory. If you cannot read the comment's link, link the ledger issue itself, or mark the assertion reported."

func TestAgentLedgerEvidenceLinkSentenceIsApproved(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "skills", "agent-ledger", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	skill := strings.ReplaceAll(string(b), "\r\n", "\n")
	if n := strings.Count(skill, approvedLink87); n != 1 {
		t.Errorf("the approved evidence-link sentence appears %d times in the skill, want 1", n)
	}
	// It belongs to the OUTCOME step, where evidenced assertions are written.
	for _, l := range strings.Split(skill, "\n") {
		if strings.Contains(l, approvedLink87) && !strings.HasPrefix(l, "4. **OUTCOME.**") {
			t.Errorf("the evidence-link sentence is not in the OUTCOME step: %q", l)
		}
	}
}
