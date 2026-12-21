package skillfmt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func skillWithTools(t *testing.T, tools string) []string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	text := "---\nname: demo\ndescription: A synthetic skill.\nallowed-tools: " + tools + "\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return CheckDir(dir)
}

// #137: no skill may pre-approve gh api. The pattern matches on the command's
// prefix, so it cannot keep the write methods out.
func TestSkill_C1_NoPreapprovedGhAPI(t *testing.T) {
	for _, tools := range []string{
		"Bash(gh api:*)",
		"Bash(gh pr view:*), Bash(gh api:*), Bash(git fetch)",
		"Bash(gh pr view:*) Bash(gh api:*)",
		"Bash(gh api repos/example/app/pulls/1/comments)",
		"Bash(gh api *)",
		"Bash(gh  api:*)",
		"Bash(GH api:*)",
		"Bash(gh:*)",
		"Bash(gh *)",
		"Bash(gh a*)",
		"Bash(g*)",
		"Bash(*)",
		"Bash(:*)",
		"Bash()",
		"Bash",
		"Read, Bash",
		"Bash(/usr/bin/gh api:*)",
		"Bash(/usr/bin/gh:*)",
		"Bash(/usr/bin/*)",
		"Bash(gh.exe api:*)",
		`Bash("C:/Program Files/GitHub CLI/gh.exe" api:*)`,
		"Bash(env gh api:*)",
		"Bash(GH_HOST=example.com gh api:*)",
		"Bash(command gh:*)",
		"Bash(env:*)",
		"Bash(bash -c:*)",
		"Bash(sudo *)",
	} {
		if p := skillWithTools(t, tools); len(p) != 1 || !strings.Contains(p[0], "C1") {
			t.Errorf("allowed-tools %q: problems = %q, want one C1 problem", tools, p)
		}
	}
	for _, tools := range []string{
		"Bash(gh pr view:*), Bash(gh issue view:*), Bash(git fetch origin)",
		"Bash(gh pr diff:*)",
		"Bash(git log:*)",
		"Bash(python3 .claude/skills/demo/scripts/run.py:*)",
		"Read Grep",
		"BashOutput",
		"Bash(gh api)", // the exact command alone, which calls nothing
		"Bash(git log --grep=high:*)",
		"Bash(/usr/bin/git log:*)",
		"Bash([DateTime]::UtcNow.ToString:*)",
	} {
		if p := skillWithTools(t, tools); len(p) != 0 {
			t.Errorf("allowed-tools %q: problems = %q, want none", tools, p)
		}
	}
}

// The repository's own skills keep to it.
func TestRepositorySkillsDoNotPreapproveGhAPI(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "skills", "*", "SKILL.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no skills found: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "Bash(gh api") {
			t.Errorf("%s pre-approves gh api", f)
		}
	}
}
