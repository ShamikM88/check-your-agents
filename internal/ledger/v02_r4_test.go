package ledger

import (
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 4 of the review of #71: links are what a Markdown parser renders
// (the maintainer's decision of 2026-11-26), and the repost rule.

func TestV02CorrectionLinksAsRendered(t *testing.T) {
	const a = "https://github.com/example/app/issues/40#issuecomment-701"
	const b = "https://github.com/example/app/issues/40#issuecomment-702"
	for _, tc := range []struct {
		name  string
		links string
		want  bool
	}{
		{"bare URLs", a + " and " + b, true},
		{"Markdown links", "[the first](" + a + ") and [the second](" + b + ")", true},
		{"autolinks", "<" + a + "> and <" + b + ">", true},
		{"links next to a code span that holds a comment marker", "`<!--` " + a + " and " + b + " `-->`", true},
		{"a double-backtick code span (CG71-5)", "``" + a + " and " + b + "``", false},
		{"a code span across a line break", "`" + a + "\nand " + b + "`", false},
		// The links sit in the CORRECTION's list item, so code there is
		// indented past the item's own two spaces; four spaces is a paragraph.
		{"an indented code block", "\n\n      " + a + "\n      " + b + "\n", false},
		{"four spaces inside the list item, a paragraph", "\n\n    " + a + "\n    " + b + "\n", true},
		{"a fence in a block quote", "\n\n> ```\n> " + a + " and " + b + "\n> ```\n", false},
		{"an unclosed HTML comment", "\n\n<!--\n" + a + " and " + b + "\n", false},
	} {
		if got := repaired(t, pair(tc.links, true), Options{}); got != tc.want {
			t.Errorf("%s: repaired = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// PX71-17: a duplicate of a suffixed ID is repaired by the next suffix of its
// base. PX71-18: the CORRECTION itself, or an earlier suffixed entry, is not
// the repost.
func TestV02RepostRule(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	corr := func(id, links string) string {
		return correction(id, "PX-20261112T090000Z", links)
	}
	run := func(cs []Comment) Report {
		return CheckCommentsReport(cs, Options{Protocol: entry.Protocol02})
	}
	r := run([]Comment{
		{ID: 700, Body: claim("PX-20261112T090000Z")},
		{ID: 701, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
		{ID: 702, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
		{ID: 703, Body: status("PX-20261112T090000Z-3", "PX-20261112T090000Z")},
		{ID: 704, Body: corr("PX-20261112T091000Z", l+"701 and "+l+"702")},
	})
	if has(r.Problems, "comment 702", "E2", "more than one entry") || len(r.Advisories) != 1 {
		t.Errorf("a suffixed duplicate with its repost: want repaired, got %v / %v", r.Problems, r.Advisories)
	}
	for name, cs := range map[string][]Comment{
		"the CORRECTION as the repost": {
			{ID: 701, Body: claim("PX-20261112T090000Z")},
			{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
			{ID: 704, Body: corr("PX-20261112T090000Z-2", l+"701 and "+l+"702")},
		},
		"an earlier suffixed entry as the repost": {
			{ID: 700, Body: claim("PX-20261112T090000Z")},
			{ID: 701, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")},
			{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
			{ID: 704, Body: corr("PX-20261112T091000Z", l+"700 and "+l+"702")},
		},
	} {
		if r := run(cs); len(r.Advisories) != 0 {
			t.Errorf("%s: want no repair, got advisories %v", name, r.Advisories)
		}
	}
}
