package skilldocs

import (
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "skilldocs")

func TestSkillDocs_Fixtures(t *testing.T) {
	cases := []struct {
		fixture string
		want    string // "" means pass
	}{
		{"ok", ""},
		{"missing-command", "date -u"},
		{"extra-command", "git push"},
		{"permission-differs", "Permission"},
		{"no-docs", "docs/skills/demo.md"},
		{"orphan-docs", "docs/skills/old.md"},
		{"fenced-fake", "date -u"},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			p, err := CheckRepo(filepath.Join(dir, c.fixture))
			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if len(p) != 0 {
					t.Fatalf("expected a pass, got %v", p)
				}
				return
			}
			if len(p) == 0 || !strings.Contains(strings.Join(p, "\n"), c.want) {
				t.Fatalf("expected a problem mentioning %q, got %v", c.want, p)
			}
		})
	}
}

func TestSkillDocs_NoSkillsDirectory(t *testing.T) {
	p, err := CheckRepo(filepath.Join(dir, "does-not-exist"))
	if err != nil || p != nil {
		t.Fatalf("expected nil, nil for a repository with no skills/, got %v, %v", p, err)
	}
}

func TestSkillDocs_ProseCodeIsNotACommand(t *testing.T) {
	// Only a table row whose first cell is a code span lists a command;
	// inline code in prose does not.
	skill := "| Command | Use |\n|---|---|\n| `date -u` | Time |\n\nRun `git status` sometimes.\n"
	docs := "| Command | Use |\n|---|---|\n| `date -u` | Time |\n"
	if p := Compare(skill, docs, "demo"); len(p) != 0 {
		t.Fatalf("expected prose code to be ignored, got %v", p)
	}
}

func TestSkillDocs_FencedCodeIsIgnored(t *testing.T) {
	// A command row or Permission line inside a fenced example is not the
	// page's own, in either file and with either fence character.
	skill := "| `date -u` | Time |\n\nPermission: none.\n"
	docs := "```\n| `date -u` | Time |\nPermission: none.\n```\n\n~~~~\n| `date -u` | Time |\n~~~~\n"
	p := Compare(skill, docs, "demo")
	if len(p) != 2 {
		t.Fatalf("expected the missing command and Permission to be reported, got %v", p)
	}
}

func TestSkillDocs_MissingPermissionOnDocsPage(t *testing.T) {
	skill := "| `date -u` | Time |\n\nPermission: none.\n"
	docs := "| `date -u` | Time |\n"
	p := Compare(skill, docs, "demo")
	if len(p) != 1 || !strings.Contains(p[0], "Permission") {
		t.Fatalf("expected one Permission problem, got %v", p)
	}
}

func TestSkillDocs_Deterministic(t *testing.T) {
	skill := "| `a` | x |\n| `b` | x |\n| `c` | x |\n"
	docs := "| `d` | x |\n| `e` | x |\n"
	first := strings.Join(Compare(skill, docs, "demo"), "\n")
	for i := 0; i < 20; i++ {
		if got := strings.Join(Compare(skill, docs, "demo"), "\n"); got != first {
			t.Fatalf("output differs between runs:\n%s\n---\n%s", first, got)
		}
	}
}
