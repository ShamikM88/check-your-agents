package skilldocs

import (
	"reflect"
	"testing"
)

// PX45-13, CG45-6: a tab before a fence line makes it indented content, so
// it does not close the fence; a list shown only before the real closer is
// hidden.
func TestSkillDocs_TabIndentedCloserIsContent(t *testing.T) {
	for name, docs := range map[string]string{
		"tab":            r5Shown + "\n~~~\n\t~~~\nThe example uses `Read`.\n~~~\n",
		"space then tab": r5Shown + "\n```text\n \t```\nThe example uses `Read`.\n```\n",
	} {
		got := Compare(r5Skill, docs, "demo")
		if want := []string{"demo: the docs page does not show the allowed-tools list; SKILL.md says `Read`"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	// The control: spaces or tabs after a closing fence are allowed, as in
	// CommonMark.
	if got := Compare(r5Skill, r5Shown+"\n~~~\nexample\n~~~\t \nThe skill pre-approves `Read`.\n", "demo"); len(got) != 0 {
		t.Errorf("white space after a closing fence still closes it, got %q", got)
	}
}
