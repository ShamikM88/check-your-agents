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
// "Yes, add python"). Only the fragments below are pinned: changing one fails
// here until the test is updated with a new approval. The rest of SKILL.md is
// held by the skilldocs checks, not by this test.
var approved95 = []string{
	`   5. **Guardrails:** run ` + bt + `python3 scripts/assemble.py --set PRODUCT=… --set PREFIX=… …` + bt + ` (or ` + bt + `python scripts/assemble.py …` + bt + ` where ` + bt + `python3` + bt + ` is not found) from this skill's folder (add ` + bt + `--review` + bt + ` for a review or an audit) and paste its output into the prompt unchanged. It prints [` + bt + `guardrails.md` + bt + `](guardrails.md) and, with ` + bt + `--review` + bt + `, [` + bt + `review-block.md` + bt + `](review-block.md) in full with every placeholder filled, and refuses if one is missing. Never retype or reword its output. Remove a line only when it cannot apply to the task type, such as the push rules in a design prompt, and say in the prompt which line was removed and why. If you cannot run Python, copy the two files by hand, character for character, and say so under Not verified.`,
	`   6. **Task-type block:** For a review or an audit, the review block comes from the same script run with ` + bt + `--review` + bt + `.`,
	`| ` + bt + `python3 scripts/assemble.py --set NAME=VALUE … [--review]` + bt + ` (or ` + bt + `python …` + bt + `) | Print the guardrails, and the review block, with the placeholders filled; writes nothing |`,
	`Bash(python3 scripts/assemble.py:*), Bash(python scripts/assemble.py:*)`,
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
// LF, as approved on #95 on 2026-12-06. Any change to the file fails here: a
// change needs the maintainer's word-for-word approval, and then this value is
// updated in the same pull request.
const approvedSkillSHA256 = "13307a40c2c8cbeba165a9774f088614454acc2dc3465d6333f4f2cf8475c74b"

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
