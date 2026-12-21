package agentprompt

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bt stands for a backtick, which a Go raw string cannot hold.
const bt = "`"

// The agent-prompt skill's assembler wording is the text the maintainer
// approved word for word on #95 on 2026-12-06 ("Approve, V1 wording", then
// "Yes, add python"), with step 5 and allowed-tools as amended by "Approve V1"
// on #95 later that day (comment 7459425335), and the commands-table row,
// allowed-tools and step 5's last sentence as amended after the reviews of
// #122 (comment 7461047808). Changing a fragment below fails
// here until the test is updated with a new approval; the whole file is pinned
// by approvedSkillSHA256.
var approved95 = []string{
	`   5. **Guardrails:** from the repository root, run ` + bt + `python3 .claude/skills/agent-prompt/scripts/assemble.py --set PRODUCT=… --set PREFIX=… …` + bt + ` (use the folder where this skill is installed if it is elsewhere, and ` + bt + `python` + bt + ` where ` + bt + `python3` + bt + ` is not found; add ` + bt + `--review` + bt + ` for a review or an audit) and paste its output into the prompt unchanged. It prints [` + bt + `guardrails.md` + bt + `](guardrails.md) and, with ` + bt + `--review` + bt + `, [` + bt + `review-block.md` + bt + `](review-block.md) in full with every placeholder filled, and refuses if one is missing. Never retype or reword its output. Remove a line only when it cannot apply to the task type, such as the push rules in a design prompt, and say in the prompt which line was removed and why. If you cannot run Python, or the host refuses the command, copy the two files by hand, character for character, fill every placeholder, and say so under Not verified.`,
	`   6. **Task-type block:** For a review or an audit, the review block comes from the same script run with ` + bt + `--review` + bt + `.`,
	`| ` + bt + `python3 .claude/skills/agent-prompt/scripts/assemble.py --set NAME=VALUE … [--review]` + bt + ` (or ` + bt + `python …` + bt + `, or the folder where this skill is installed) | Print the guardrails, and the review block, with the placeholders filled; writes nothing |`,
	`Bash(git log:*), Bash(python3 .claude/skills/agent-prompt/scripts/assemble.py:*), Bash(python .claude/skills/agent-prompt/scripts/assemble.py:*), Bash(python3 .agents/skills/agent-prompt/scripts/assemble.py:*), Bash(python .agents/skills/agent-prompt/scripts/assemble.py:*)`,
	`Python 3 for ` + bt + `scripts/assemble.py` + bt + `.`,
}

func TestAgentPromptAssemblerWordingIsApproved(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(assembleSkillDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	skill := strings.ReplaceAll(string(b), "\r\n", "\n")
	for _, want := range approved95 {
		if strings.Count(skill, want) != 1 {
			t.Errorf("SKILL.md does not hold this approved text exactly once:\n%s", want)
		}
	}
}

// approvedSkillSHA256 is the SHA-256 of SKILL.md, line endings normalised to
// LF, as approved on #95 on 2026-12-06 (last in comment 7461047808) and
// amended on #137 on 2026-12-21 (comments 7904132195 and 7904516501: gh api is not
// pre-approved, and an issue's text is read too) and on #95 the same day
// (comment 7912708648: a label for each opening line). Any change to the file fails here: a change needs the
// maintainer's word-for-word approval, and then this value is updated in the
// same pull request.
const approvedSkillSHA256 = "e5bd6281e40d16d0e634967435432b08931cdeb0a42cba10a61c133bfb40ffba"

func TestAgentPromptSkillIsTheApprovedFile(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(assembleSkillDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ReplaceAll(string(b), "\r\n", "\n"))))
	if got != approvedSkillSHA256 {
		t.Fatalf("SKILL.md differs from the approved file (sha256 %s, want %s); a change needs the maintainer's approval", got, approvedSkillSHA256)
	}
}
