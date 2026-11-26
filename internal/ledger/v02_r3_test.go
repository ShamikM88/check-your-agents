package ledger

import (
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 3 of the review of #71 (Perplexity).

func pair(corr string, withRepost bool) []Comment {
	cs := []Comment{
		{ID: 701, Body: claim("PX-20261112T090000Z")},
		{ID: 702, Body: status("PX-20261112T090000Z", "PX-20261112T090000Z")},
	}
	if withRepost {
		cs = append(cs, Comment{ID: 703, Body: status("PX-20261112T090000Z-2", "PX-20261112T090000Z")})
	}
	return append(cs, Comment{ID: 704, Body: correction("PX-20261112T091000Z", "PX-20261112T090000Z, PX-20261112T090000Z-2", corr)})
}

func repaired(t *testing.T, cs []Comment, opt Options) bool {
	t.Helper()
	opt.Protocol = entry.Protocol02
	r := CheckCommentsReport(cs, opt)
	return !has(r.Problems, "comment 702", "E2", "more than one entry") && len(r.Advisories) == 1
}

func TestV02CorrectionLinksRound3(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	both := l + "701 and " + l + "702"
	if !repaired(t, pair(both, true), Options{}) {
		t.Fatal("real links with a repost: want the pair repaired")
	}
	if !repaired(t, pair(both, true), Options{Repository: "example/app", Issue: 40}) {
		t.Error("links to this ledger: want the pair repaired")
	}
	for _, tc := range []struct {
		name string
		cs   []Comment
		opt  Options
	}{
		{"no repost with a suffix (PX71-13)", pair(both, false), Options{}},
		{"links in an HTML comment (PX71-11)", pair("<!-- "+both+" -->", true), Options{}},
		{"links in a code span (PX71-11)", pair("`"+l+"701` and `"+l+"702`", true), Options{}},
		{"links in a fenced block (PX71-11)", pair("\n\n```\n"+both+"\n```\n", true), Options{}},
		{"an ID that runs on (the trailing boundary)", pair(l+"7010 and "+l+"7020", true), Options{}},
		{"links to another issue (PX71-12)", pair("https://github.com/example/app/issues/9#issuecomment-701 and https://github.com/example/app/issues/9#issuecomment-702", true), Options{Issue: 40}},
		{"links to another repository (PX71-12)", pair("https://github.com/other/repo/issues/40#issuecomment-701 and https://github.com/other/repo/issues/40#issuecomment-702", true), Options{Repository: "example/app", Issue: 40}},
	} {
		if repaired(t, tc.cs, tc.opt) {
			t.Errorf("%s: want the duplicate still a problem", tc.name)
		}
	}
}
