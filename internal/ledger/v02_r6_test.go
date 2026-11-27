package ledger

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 6 of the review of #71.

// PX71-27: the 16 KB cut ends at a blank line, so an inline construct that
// opens before the cut and closes after it is never left unclosed, and no URL
// is cut short.
func TestV02CorrectionParseCapAtBlankLine(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	span := "`" + l + "701 and " + l + "702 " + strings.Repeat("x", 17000) + "`"
	if repaired(t, pair(span, true), Options{}) {
		t.Error("comment URLs in a code span that crosses the cut: want no repair")
	}
	// A URL that crosses the cut is not read as a shorter one: the cut falls
	// just before the last digit of `…-7021`.
	lead := l + "701 "
	body := lead + strings.Repeat("z", maxCorrectionParse-len(lead)-len(l)-4) + " " + l + "7021"
	if len(body) != maxCorrectionParse+1 {
		t.Fatalf("test setup: body is %d bytes", len(body))
	}
	for _, got := range renderedLinks(body) {
		if strings.HasSuffix(got, "-702") {
			t.Errorf("a URL cut at the limit is read as %q", got)
		}
	}
	// Links in an earlier paragraph still count.
	if !repaired(t, pair(l+"701 and "+l+"702\n\n"+span, true), Options{}) {
		t.Error("links in a paragraph before the cut: want the pair repaired")
	}
}

// PX71-28: a problem that merely contains the duplicate message's words is
// not the duplicate message, so it stays a problem.
func TestV02ProblemQuotingTheDuplicateWordsStays(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	cs := pair(l+"701 and "+l+"702", true)
	cs[1].Body = strings.Replace(cs[1].Body, "- **Task ID:** example/app#40", "- **Task ID:** is used by more than one entry", 1)
	r := CheckCommentsReport(cs, Options{Protocol: entry.Protocol02})
	for _, code := range []string{": E3:", ": E4:"} {
		found := false
		for _, p := range r.Problems {
			if strings.HasPrefix(p, "comment 702,") && strings.Contains(p, code) {
				found = true
			}
		}
		if !found {
			t.Errorf("want comment 702's%s problem kept, got problems %q advisories %q", strings.TrimSuffix(code, ":"), r.Problems, r.Advisories)
		}
	}
}
