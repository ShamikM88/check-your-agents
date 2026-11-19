package skilldocs

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const r5Skill = "---\nname: demo\ndescription: A synthetic skill.\nallowed-tools: Read\n---\n\n# Demo\n\n| Command | Use |\n|---|---|\n| `gh issue view <n>` | Read |\n\nPermission: read access to one issue.\n"

const r5Shown = "| Command | Use |\n|---|---|\n| `gh issue view <n>` | Read the issue |\n\nPermission: read access to one issue.\n"

// PX45-10: the commands and the Permission line are read with the same
// visibility as the code spans, so a fence line inside a comment hides
// nothing after the comment. The fixture reports its one real problem only.
func TestSkillDocs_FenceInCommentHidesNothing(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(dir, "tools-fence-in-comment", filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	got := Compare(read("skills/demo/SKILL.md"), read("docs/skills/demo.md"), "demo")
	want := []string{"demo: allowed-tools differs: SKILL.md says `Read`, the docs page also shows `Bash`"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// PX45-10: a command row or a Permission line inside a comment is hidden.
func TestSkillDocs_CommandsInACommentAreHidden(t *testing.T) {
	got := strings.Join(Compare(r5Skill, "The skill pre-approves `Read`.\n\n<!--\n"+r5Shown+"-->\n", "demo"), "\n")
	for _, want := range []string{"does not list the command `gh issue view <n>`", "has no Permission line"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q, got %q", want, got)
		}
	}
}

// PX45-12, CG45-5: a line of backticks indented four spaces does not close
// a fence, so a list shown only before the real closing fence is hidden.
// CG45-3: a comment that never closes hides the rest of the page.
func TestSkillDocs_HiddenToolLists_R5(t *testing.T) {
	for name, docs := range map[string]string{
		"indented closing fence": r5Shown + "\n```text\n    ```\nThe example uses `Read`.\n```\n",
		"unclosed comment":       r5Shown + "\n<!--\nThe skill pre-approves `Read`.\n",
	} {
		got := Compare(r5Skill, docs, "demo")
		if want := []string{"demo: the docs page does not show the allowed-tools list; SKILL.md says `Read`"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	// The control: a closing fence indented up to three spaces closes.
	if got := Compare(r5Skill, r5Shown+"\n```text\nexample\n   ```\nThe skill pre-approves `Read`.\n", "demo"); len(got) != 0 {
		t.Errorf("a closing fence indented three spaces closes the fence, got %q", got)
	}
}
