package skillfmt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #95: four of six graded agent-prompt runs gave what the prompt asks for and
// what is out of scope in one paragraph. The skill names a label for each of
// its two opening lines and asks for a blank line between them, in the wording
// the maintainer approved on 2026-12-21.
func TestAgentPromptLabelsItsTwoOpeningLines(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "skills", "agent-prompt", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "Before it, put exactly two lines, with a blank line between them. " +
		"The first starts with `Asks for:` and says what the prompt asks for. " +
		"The second starts with `Gated or out of scope:` and says what is gated or out of scope."
	if got := strings.Join(strings.Fields(string(data)), " "); !strings.Contains(got, want) {
		t.Errorf("skills/agent-prompt/SKILL.md does not hold the approved wording for the two opening lines: %q", want)
	}
}
