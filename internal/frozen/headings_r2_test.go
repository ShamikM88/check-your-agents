package frozen

import (
	"strings"
	"testing"
)

// PX43-9: GitHub renders more than one way of writing a heading. A second
// Appendix A in any of them, holding an edited copy, must be reported.
func TestFrozen_Pinned_DecoyHeadingForms(t *testing.T) {
	proto, prd := repoFiles(t)
	block, ok := ExtractSection(prd, "## Appendix A", "## Appendix B")
	if !ok {
		t.Fatal("docs/prd-0.2.md has no Appendix A")
	}
	edited := strings.Replace(block, "CLAIM", "CLAIMED", 1)
	for _, heading := range []string{
		" ## Appendix A: protocol",      // indented one space
		"   ## Appendix A: protocol",    // indented three spaces
		"##  Appendix A: protocol",      // two spaces after the hashes
		"### Appendix A: protocol",      // another level
		"Appendix A: protocol\n---",     // setext, level 2
		"Appendix A: protocol\n=======", // setext, level 1
	} {
		doc := prd + "\n\n" + heading + "\n\n" + edited + "\n"
		problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", doc), Protocol02SHA256)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(problems, "\n"), "Appendix A") {
			t.Errorf("%q: expected a second Appendix A heading to be reported, got %v", heading, problems)
		}
	}
}

// A heading inside a fenced code block is not a heading.
func TestFrozen_Pinned_FencedHeadingIsNotADecoy(t *testing.T) {
	proto, prd := repoFiles(t)
	doc := prd + "\n\n```\nAppendix A: protocol\n---\n### Appendix A: an example\n```\n"
	problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", doc), Protocol02SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Errorf("a heading quoted in a fence must not count, got %v", problems)
	}
}

// PX43-14: the Appendix A heading line is part of the frozen text.
func TestFrozen_Pinned_HeadingText(t *testing.T) {
	proto, prd := repoFiles(t)
	doc := strings.Replace(prd, "## Appendix A: protocol", "## Appendix A: protocol (draft)", 1)
	if doc == prd {
		t.Fatal("test setup: heading not found")
	}
	problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", doc), Protocol02SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(problems, "\n"), "heading") {
		t.Errorf("expected the changed heading to be reported, got %v", problems)
	}
}

// PX43-16, CG43-4: a heading in a block quote or a list item is rendered
// too, so it counts as a second Appendix A.
func TestFrozen_Pinned_DecoyHeadingInAContainer(t *testing.T) {
	proto, prd := repoFiles(t)
	block, _ := ExtractSection(prd, "## Appendix A", "## Appendix B")
	edited := strings.Replace(block, "CLAIM", "CLAIMED", 1)
	for _, heading := range []string{
		"> ## Appendix A: protocol",
		"- ## Appendix A: protocol",
		"> Appendix A: protocol\n> ---",
	} {
		doc := prd + "\n\n" + heading + "\n\n" + edited + "\n"
		problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", doc), Protocol02SHA256)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(problems, "\n"), "Appendix A") {
			t.Errorf("%q: expected a second Appendix A heading to be reported, got %v", heading, problems)
		}
	}
}
