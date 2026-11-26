package ledger

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// PX71-3: a CORRECTION repairs a duplicate only when it was posted after
// both comments and its own comment passes.
func TestV02CorrectionMustComeAfterAndPass(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	good := correction("PX-20261112T091000Z", "PX-20261112T090000Z, PX-20261112T090000Z-2", link+"701 and "+link+"702")
	for _, tc := range []struct {
		name     string
		comments []Comment
	}{
		{"posted before the pair", []Comment{
			{ID: 700, Body: good},
			{ID: 701, Body: claim("PX-20261112T090000Z")},
			{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
			{ID: 703, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
		}},
		{"a CORRECTION that fails the entry rules", []Comment{
			{ID: 701, Body: claim("PX-20261112T090000Z")},
			{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
			{ID: 703, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
			// Both links kept; only the Why field is missing (PX71-8).
			{ID: 704, Body: strings.Replace(correction("PX-20261112T091000Z", "PX-20261112T090000Z, PX-20261112T090000Z-2", link+"701 and "+link+"702"), "- **Why:** both were posted in the same second.\n", "", 1)},
		}},
	} {
		r := CheckCommentsReport(tc.comments, Options{Protocol: entry.Protocol02})
		if !has(r.Problems, "comment 702", "E2", "more than one entry") || len(r.Advisories) != 0 {
			t.Errorf("%s: want the duplicate still a problem, got %v / %v", tc.name, r.Problems, r.Advisories)
		}
	}
}

// CG71-1: a comment ID in prose or code is not a link, so it repairs
// nothing.
func TestV02CorrectionNeedsRealLinks(t *testing.T) {
	plain := correction("PX-20261112T091000Z", "PX-20261112T090000Z, PX-20261112T090000Z-2", "`#issuecomment-701` and #issuecomment-702")
	r := CheckCommentsReport([]Comment{
		{ID: 701, Body: claim("PX-20261112T090000Z")},
		{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
		{ID: 703, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
		{ID: 704, Body: plain},
	}, Options{Protocol: entry.Protocol02})
	if !has(r.Problems, "comment 702", "E2", "more than one entry") || len(r.Advisories) != 0 {
		t.Errorf("want the duplicate still a problem, got %v / %v", r.Problems, r.Advisories)
	}
}
