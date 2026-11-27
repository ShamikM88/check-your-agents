package ledger

import (
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

func correction(id, cites, links string) string {
	return "### CORRECTION " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
		"- **Entry ID:** " + id + "\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** CORRECTION\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** " + cites + "\n" +
		"- **Original:** two entries share the ID PX-20261112T090000Z: " + links + "\n" +
		"- **Corrected:** the later one is posted again as PX-20261112T090000Z-2.\n" +
		"- **Why:** both were posted in the same second.\n" +
		"- **Evidence:** the two comments above.\n"
}

// D11 (#67): under 0.2, two comments that share an Entry ID stay as they
// are once the later author reposts with a suffix and a CORRECTION names
// both comments by link; the pair is then an advisory, not a failure.
func TestV02DuplicateNamedByACorrectionIsAnAdvisory(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	comments := []Comment{
		{ID: 701, Body: claim("PX-20261112T090000Z")},
		{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
		{ID: 703, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
		{ID: 704, Body: correction("PX-20261112T091000Z", "PX-20261112T090000Z, PX-20261112T090000Z-2", link+"701 and "+link+"702")},
	}
	r := CheckCommentsReport(comments, Options{Protocol: entry.Protocol02})
	if has(r.Problems, "E2") {
		t.Errorf("0.2: want the corrected pair out of the problems, got %v", r.Problems)
	}
	if !has(r.Advisories, "comment 702", "PX-20261112T090000Z", "comment 704") {
		t.Errorf("0.2: want an advisory naming the pair and the CORRECTION, got %v", r.Advisories)
	}

	// The same comments under 0.1: the duplicate fails, as before (and the
	// suffixed ID fails E2).
	if p := CheckComments(comments, Options{}); !has(p, "comment 702", "E2", "more than one entry") {
		t.Errorf("0.1: want the duplicate reported as a problem, got %v", p)
	}

	// Under 0.2, a CORRECTION that names only one of the two comments does
	// not repair the pair.
	comments[3].Body = correction("PX-20261112T091000Z", "PX-20261112T090000Z, PX-20261112T090000Z-2", link+"702")
	r = CheckCommentsReport(comments, Options{Protocol: entry.Protocol02})
	if !has(r.Problems, "comment 702", "E2", "more than one entry") || len(r.Advisories) != 0 {
		t.Errorf("0.2, one comment named: want the duplicate still a problem and no advisory, got %v / %v", r.Problems, r.Advisories)
	}
}
