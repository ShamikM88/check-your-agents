package frozen

import (
	"strings"
	"testing"
)

// pinnedWith runs the pinned check on the repository's PRD with extra
// appended.
func pinnedWith(t *testing.T, extra string) []string {
	t.Helper()
	proto, prd := repoFiles(t)
	problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", prd+"\n\n"+extra), Protocol01SHA256)
	if err != nil {
		t.Fatal(err)
	}
	return problems
}

// Review round 5: text a reader does not see as an Appendix A heading is not
// a second one.
func TestFrozen_Pinned_NotADecoy_R5(t *testing.T) {
	for name, extra := range map[string]string{
		// PX43-21: a top-level fence holding a quoted fence line is one
		// block; the quoted line does not close it.
		"quoted fence line in a top-level fence": "```md\n> ```\n#### Appendix A: example\n```\n",
		// PX43-22: a code span's text is literal; `Appendix_ A` is not
		// Appendix A.
		"underscore inside a code span": "## `Appendix_ A`: code\n",
		// CG43-5: a lone underscore is a character, not emphasis.
		"literal underscore": "## Appen_dix A: note\n",
		// CG43-6: a heading inside an HTML comment is hidden. (A line
		// starting `## Appendix A` still fails, comment or not: each
		// heading must start exactly one line, because ExtractSection
		// reads the first such line.)
		"heading inside a comment":            "<!--\n### Appendix A: hidden decoy\n-->\n",
		"heading after text inside a comment": "Text <!-- open\n### Appendix A: hidden decoy\n-->\n",
	} {
		if problems := pinnedWith(t, extra); len(problems) != 0 {
			t.Errorf("%s: expected no problem, got %v", name, problems)
		}
	}
}

// The controls: emphasis that pairs, and a heading after a closed comment,
// are still read.
func TestFrozen_Pinned_StillADecoy_R5(t *testing.T) {
	for name, extra := range map[string]string{
		"paired underscores":       "## __Appendix A__: alternate\n",
		"after a one-line comment": "<!-- note -->\n## Appendix A: alternate\n",
		"after a closed comment":   "<!--\nnote\n-->\n## Appendix A: alternate\n",
		"quoted fence closes":      "> ```\n> ## not a heading\n> ```\n> ## Appendix A: alternate\n",
		"line start in a comment":  "<!--\n## Appendix A: hidden decoy\n-->\n",
	} {
		if !strings.Contains(strings.Join(pinnedWith(t, extra), "\n"), "Appendix A") {
			t.Errorf("%s: expected a second Appendix A heading to be reported", name)
		}
	}
}
