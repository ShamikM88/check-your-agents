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
		{"indented-fence", "date -u"},
		{"tools-ok", ""},
		{"tools-differ", "allowed-tools"},
		{"tools-missing", "allowed-tools"},
		// Round 2: a quoted YAML value, a span wrapped onto an indented
		// line and a list without parentheses all pass (CU45-3, CU45-4,
		// PX45-6); a page that also shows a wider list fails (PX45-5), and
		// so does an allowed-tools value that is not one line (PX45-7).
		{"tools-quoted", ""},
		{"tools-wrapped", ""},
		{"tools-noparen", ""},
		{"tools-wider", "Bash(rm:*)"},
		{"tools-yaml-list", "allowed-tools"},
		// Round 3: a second list with a bare tool name (PX45-8) or with no
		// parentheses at all (CG45-2) fails; a list shown only inside an
		// HTML comment is not shown (PX45-9); other code spans, such as
		// `CLAIM`, are not tool lists.
		{"tools-unrestricted", "`Bash`"},
		{"tools-wider-noparen", "Read Grep Write"},
		{"tools-in-comment", "does not show"},
		{"tools-other-spans", ""},
		// Round 4: a code span holding `<!--` opens no comment, and a fence
		// line inside a real comment opens no fence (PX45-10); a list with a
		// tool missing from the catalogue is still a list (PX45-11).
		{"tools-codespan-comment", "`Bash`"},
		{"tools-fence-in-comment", "`Bash`"},
		{"tools-unknown-tool", "Skill(foo:*)"},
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

func TestSkillDocs_FenceIndentation(t *testing.T) {
	// Markdown allows a fence to be indented by at most three spaces. A
	// four-space-indented fence line is content: it neither closes an open
	// fence nor opens one.
	skill := "| `date -u` | Time |\n\nPermission: none.\n"
	cases := []struct {
		name, docs string
		want       int
	}{
		{"four-space line inside a fence does not close it",
			"```\n    ```\n| `date -u` | Time |\nPermission: none.\n```\n", 2},
		{"three-space closer closes the fence",
			"```\nfake\n   ```\n| `date -u` | Time |\nPermission: none.\n", 0},
		{"four-space line outside a fence does not open one",
			"    ```\n| `date -u` | Time |\nPermission: none.\n", 0},
		{"a tab-indented line does not open a fence",
			"\t```\n| `date -u` | Time |\nPermission: none.\n", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if p := Compare(skill, c.docs, "demo"); len(p) != c.want {
				t.Fatalf("expected %d problems, got %v", c.want, p)
			}
		})
	}
}

func TestSkillDocs_InlineCodeIsNotAFence(t *testing.T) {
	// A backtick fence's info string may not contain a backtick, so a line
	// such as "``` `x` ```" is inline code, not a fence: the table after it
	// is the page's own. A tilde fence's info string may contain backticks.
	skill := "| `date -u` | Time |\n\nPermission: none.\n"
	if p := Compare(skill, "``` `x` ```\n| `date -u` | Time |\n\nPermission: none.\n", "demo"); len(p) != 0 {
		t.Fatalf("expected inline code not to open a fence, got %v", p)
	}
	if p := Compare(skill, "~~~ `x`\n| `date -u` | Time |\nPermission: none.\n~~~\n", "demo"); len(p) != 2 {
		t.Fatalf("expected a tilde fence with backticks in its info string to hide its rows, got %v", p)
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
