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
