package frozen

import (
	"strings"
	"testing"
)

// PX43-19: inline markup does not change what a heading says. A bold or
// code-span "Appendix A" is a second Appendix A heading.
func TestFrozen_Pinned_DecoyHeadingWithMarkup(t *testing.T) {
	proto, prd := repoFiles(t)
	for _, heading := range []string{"## **Appendix A**: alternate", "## _Appendix A_: alternate", "## `Appendix A`: alternate"} {
		problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", prd+"\n\n"+heading+"\n"), Protocol01SHA256)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(problems, "\n"), "Appendix A") {
			t.Errorf("%q: expected a second Appendix A heading to be reported, got %v", heading, problems)
		}
	}
}

// PX43-20: a fenced block inside a block quote is code; a heading-like
// line in it is not a heading.
func TestFrozen_Pinned_FenceInsideAQuoteIsNotADecoy(t *testing.T) {
	proto, prd := repoFiles(t)
	doc := prd + "\n\n> ```\n> ## Appendix A: in a quote of code\n> ```\n"
	problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", doc), Protocol01SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Errorf("a heading quoted in a fence inside a block quote must not count, got %v", problems)
	}
}
