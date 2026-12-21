package skillfmt

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// issueCommentsRe matches a gh issue view command that asks for comments.
var issueCommentsRe = regexp.MustCompile("`gh issue view ([^`]*?) ?--comments[^`]*`|the same with `--comments`")

// issuePlainRe matches one that prints the issue's own text.
var issuePlainRe = regexp.MustCompile("`gh issue view [^`]*`")

// readsCommentsOnly reports whether a table row names the comments command
// without the plain one before it.
func readsCommentsOnly(line string) bool {
	at := issueCommentsRe.FindStringIndex(line)
	if !strings.HasPrefix(strings.TrimSpace(line), "|") || at == nil {
		return false
	}
	for _, cmd := range issuePlainRe.FindAllString(line[:at[0]], -1) {
		if !strings.Contains(cmd, " --") || strings.HasSuffix(cmd, " --repo <owner/repo>`") {
			return false
		}
	}
	return true
}

func TestReadsCommentsOnly(t *testing.T) {
	for line, want := range map[string]bool{
		"| `gh issue view <N> --comments` | Read an issue |":                                                   true,
		"| `gh pr view <N>`, then `gh issue view <N> --comments` | Read |":                                     true,
		"| `gh issue view <N> --json title`, then `gh issue view <N> --comments` | Read |":                     true,
		"| `gh issue view <N> --comments`, then `gh issue view <N>` | Read |":                                  true,
		"| `gh issue view <N> --web`, then `gh issue view <N> --comments` | Read |":                            true,
		"| `gh issue view <N> --web --repo <owner/repo>`, then `gh issue view <N> --comments` | Read |":        true,
		"| `gh issue view <N> --json title --repo <owner/repo>`, then `gh issue view <N> --comments` | Read |": true,
		"| `gh issue view <N> --repo <owner/repo>`, then the same with `--comments` | Read |":                  false,
		"| `gh issue view <N>`, then `gh issue view <N> --comments` | Read |":                                  false,
		"| `gh issue view <N>`, then the same with `--comments` | Read |":                                      false,
		"| `gh issue view <N>` | Read |":                                                                       false,
	} {
		if got := readsCommentsOnly(line); got != want {
			t.Errorf("readsCommentsOnly(%q) = %v, want %v", line, got, want)
		}
	}
}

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
				if readsCommentsOnly(line) {
					t.Errorf("%s:%d names --comments without the command that prints the issue's text", f, i+1)
				}
			}
		}
	}
}
