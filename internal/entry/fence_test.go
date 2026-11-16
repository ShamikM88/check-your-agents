package entry

import "testing"

// Issue #23: a heading inside a fenced code block that belongs to an entry
// must not end the entry. The entry ends at the next heading outside any
// fence.

func TestEntry_HeadingInsideFenceDoesNotEndEntry(t *testing.T) {
	t.Run("an OUTCOME quoting a heading in a fence, before and after its assertions, passes", func(t *testing.T) {
		problems := problemsFor(t, []string{"valid", "fenced-heading.md"}, Options{})
		if len(problems) != 0 {
			t.Fatalf("expected the fenced heading to be part of the entry, got %v", problems)
		}
	})
	t.Run("the whole entry is one entry with both assertions", func(t *testing.T) {
		entries := Parse(fixture(t, "valid", "fenced-heading.md"))
		if len(entries) != 1 {
			t.Fatalf("expected 1 entry, got %d", len(entries))
		}
		if got := len(entries[0].Assertions); got != 2 {
			t.Fatalf("expected 2 assertions, got %d", got)
		}
	})
	t.Run("a genuinely missing Assertions list still fails", func(t *testing.T) {
		problems := problemsFor(t, []string{"invalid", "e6-outcome-fenced-heading-no-assertions.md"}, Options{})
		if !hasRule(problems, "E6") {
			t.Fatalf("expected E6 for an OUTCOME with no assertions, got %v", problems)
		}
	})
}

// Review of PR #26 (CG26-1, PX26-1): the fence tracking must follow the
// Markdown rules: the closing fence uses the same character as the opening
// one and is at least as long, a fence may be indented up to three spaces,
// and a fence that is never closed must not swallow the entries after it.

const fenceHead = "### OUTCOME · example/app#12 · CL (example-model-1)\n\n" +
	"- **Entry ID:** CL-20261110T150000Z\n" +
	"- **Task ID:** example/app#12\n" +
	"- **Type:** OUTCOME\n" +
	"- **Actor:** CL, model example-model-1 (self-declared)\n" +
	"- **Head commit:** e4f5a6b\n" +
	"- **Result:** completed\n\n"

const fenceAssertions = "\n**Assertions**\n\n1. A statement.\n   - **Level:** reported\n"

func TestEntry_FenceTrackingFollowsMarkdown(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"a tilde line inside a backtick fence does not close it",
			"```markdown\n~~~\n## Quoted\n```\n"},
		{"a shorter fence line inside a longer one does not close it",
			"````markdown\n```\n## Quoted\n````\n"},
		{"a fence indented up to three spaces is a fence",
			"   ```markdown\n## Quoted\n   ```\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			md := fenceHead + c.body + fenceAssertions
			entries := Parse(md)
			if len(entries) != 1 || len(entries[0].Assertions) != 1 {
				t.Fatalf("expected one entry with its assertion, got %d entries", len(entries))
			}
			if p := Check(md, Options{}); len(p) != 0 {
				t.Fatalf("expected no problem, got %v", p)
			}
		})
	}

	t.Run("a four-space indented fence line is not a fence", func(t *testing.T) {
		md := fenceHead + "    ```\n## Heading\n" + fenceAssertions
		entries := Parse(md)
		if !hasRule(Check(md, Options{}), "E6") || len(entries) != 1 {
			t.Fatalf("expected the heading to end the entry (E6 for no assertions), got %v", Check(md, Options{}))
		}
	})

	t.Run("a fence that is never closed does not swallow later entries", func(t *testing.T) {
		later := "### OUTCOME · example/app#12 · CL (example-model-1)\n\n" +
			"- **Entry ID:** CL-20261110T160000Z\n- **Task ID:** example/app#12\n- **Type:** OUTCOME\n" +
			"- **Actor:** CL, model example-model-1 (self-declared)\n- **Head commit:** e4f5a6b\n"
		md := fenceHead + "```markdown\nnever closed\n" + fenceAssertions + "\n" + later
		if got := len(Parse(md)); got != 2 {
			t.Fatalf("expected 2 entries, got %d", got)
		}
		if !hasRule(Check(md, Options{}), "E6") {
			t.Fatalf("expected the later invalid entry to be checked, got %v", Check(md, Options{}))
		}
	})
}
