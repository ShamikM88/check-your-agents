package skillfmt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #137: `gh issue view <N> --comments` prints only the comments, not the
// issue's own text, so a skill that names it must also name the plain command.
// Two graded decision-brief runs read the comments alone and found no decision.
func TestSkillsReadTheIssueTextToo(t *testing.T) {
	for _, glob := range []string{"skills/*/SKILL.md", "docs/skills/*.md"} {
		files, err := filepath.Glob(filepath.Join("..", "..", filepath.FromSlash(glob)))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files match %s: %v", glob, err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for i, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "| `gh issue view ") && strings.Contains(line, "--comments`") && !strings.Contains(line, "`, then ") {
					t.Errorf("%s:%d names --comments without the command that prints the issue's text", f, i+1)
				}
			}
		}
	}
}
