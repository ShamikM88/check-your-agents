package frozen

import (
	"strings"
	"testing"
)

// PX43-23: the pinned copy must be the visible one. A raw Appendix A/B pair
// hidden in a comment, with a visible pair of another level, is not a pass.
func TestFrozen_Pinned_HiddenRawCopy(t *testing.T) {
	proto, prd := repoFiles(t)
	prd = strings.ReplaceAll(prd, "\r\n", "\n")
	iA := strings.Index(prd, "\n## Appendix A")
	iB := strings.Index(prd, "\n## Appendix B")
	if iA < 0 || iB < 0 {
		t.Fatal("test setup: no Appendix A/B headings")
	}
	endB := iB + 1 + strings.Index(prd[iB+1:], "\n")
	doc := prd[:iA+1] + "<!--\n" + prd[iA+1:endB+1] + "-->\n\n### Appendix A: visible\n\nchanged text\n\n### Appendix B: visible\n" + prd[endB+1:]
	problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", doc), Protocol01SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) == 0 {
		t.Error("a pinned copy hidden in a comment, with a different visible Appendix A, must fail")
	}
}

// PX43-24, PX43-25, CG43-7: more spellings of a second, visible Appendix A.
func TestFrozen_Pinned_StillADecoy_R6(t *testing.T) {
	for name, extra := range map[string]string{
		"emphasis around a code span":       "### **`Appendix A`**: alternate\n",
		"comment inside the heading":        "## <!-- hidden note --> Appendix A: duplicate\n",
		"after a comment opener in code":    "Text.\n\n    <!--\n\n### Appendix A: alternate\n",
		"after a backtick inside a comment": "<!-- ` --> `\n\n### Appendix A: alternate\n",
	} {
		if !strings.Contains(strings.Join(pinnedWith(t, extra), "\n"), "Appendix A") {
			t.Errorf("%s: expected a second Appendix A heading to be reported", name)
		}
	}
}
