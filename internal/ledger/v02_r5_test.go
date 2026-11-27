package ledger

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Round 5 of the review of #71, on the maintainer's decisions of 2026-11-27.

// PX71-22, option A: a link counts as goldmark renders it, so escapes and
// entities in its destination are resolved, and the scheme and host match in
// any letter case, `http` included. The known gaps stay unlinked.
func TestV02CorrectionLinksRound5(t *testing.T) {
	const a = "https://github.com/example/app/issues/40#issuecomment-701"
	const b = "https://github.com/example/app/issues/40#issuecomment-702"
	md := func(x, y string) string { return "[the first](" + x + ") and [the second](" + y + ")" }
	both := func(f func(string) string) string { return md(f(a), f(b)) }
	for _, tc := range []struct {
		name  string
		links string
		want  bool
	}{
		{"an escaped #", both(func(s string) string { return strings.Replace(s, "#", `\#`, 1) }), true},
		{"a numeric entity", both(func(s string) string { return strings.Replace(s, "#", "&#35;", 1) }), true},
		{"a named entity", both(func(s string) string { return strings.Replace(s, "#", "&num;", 1) }), true},
		{"an upper-case scheme and host", both(func(s string) string { return strings.Replace(s, "https://github.com", "HTTPS://GitHub.com", 1) }), true},
		{"http", both(func(s string) string { return strings.Replace(s, "https", "http", 1) }), true},
		{"a bare http URL", strings.Replace(a, "https", "http", 1) + " and " + strings.Replace(b, "https", "http", 1), true},
		// Known gaps, on the maintainer's decision: goldmark renders none of
		// these as a link, so they repair nothing.
		{"an HTML anchor", `<a href="` + a + `">x</a> and <a href="` + b + `">y</a>`, false},
		{"bare URLs in quotes", `"` + a + `" and "` + b + `"`, false},
		{"bare URLs followed by a semicolon", a + "; " + b + ";", false},
		// PX71-24: a comment URL inside another URL is not that comment.
		{"a comment URL inside another URL", "https://evil.example/" + a + " and https://evil.example/" + b, false},
	} {
		if got := repaired(t, pair(tc.links, true), Options{}); got != tc.want {
			t.Errorf("%s: repaired = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// PX71-23: a CORRECTION whose own problems quote the duplicate message is
// still failing, so it repairs nothing.
func TestV02FailingCorrectionQuotingTheDuplicateMessage(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	cs := pair(l+"701 and "+l+"702", true)
	cs[3].Body = strings.Replace(cs[3].Body, "- **Task ID:** example/app#40", "- **Task ID:** is used by more than one entry", 1)
	if repaired(t, cs, Options{}) {
		t.Error("a CORRECTION with E3 and E4 problems: want no repair")
	}
}

// PX71-24: a repost whose own comment fails repairs nothing.
func TestV02FailingRepost(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	cs := pair(l+"701 and "+l+"702", true)
	cs[2].Body = strings.Replace(cs[2].Body, "- **Type:** STATUS", "- **Type:** STATUS\n- **Check in by:** banana", 1)
	if repaired(t, cs, Options{}) {
		t.Error("a repost with an E10 problem: want no repair")
	}
}

// PX71-25: the parser reads at most the first 16 KB of a CORRECTION, so a link
// past that does not count, and hostile text past it costs nothing.
func TestV02CorrectionParseCap(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	pad := strings.Repeat("x ", maxCorrectionParse/2)
	if repaired(t, pair(pad+l+"701 and "+l+"702", true), Options{}) {
		t.Error("links past the cap: want no repair")
	}
	if !repaired(t, pair(l+"701 and "+l+"702\n\n"+strings.Repeat("[a](", 16000), true), Options{}) {
		t.Error("links before 64 KB of hostile text: want the pair repaired")
	}
}

// PX71-26: the repost is the lowest unused suffix of the base, and one whose
// own ID is shared by more than one comment does not count.
func TestV02RepostLowestUnusedSuffix(t *testing.T) {
	const l = "https://github.com/example/app/issues/40#issuecomment-"
	const x = "PX-20261112T090000Z"
	run := func(cs []Comment) Report { return CheckCommentsReport(cs, Options{Protocol: entry.Protocol02}) }
	corr := correction("PX-20261112T091000Z", x, l+"701 and "+l+"702")
	for _, tc := range []struct {
		name string
		cs   []Comment
		want int
	}{
		{"a repost with -7 while -2 is unused", []Comment{
			{ID: 701, Body: claim(x)}, {ID: 702, Body: status(x, x)},
			{ID: 703, Body: status(x+"-7", x)}, {ID: 706, Body: corr}}, 0},
		{"a repost with -3 after an earlier -2", []Comment{
			{ID: 700, Body: status(x+"-2", x)},
			{ID: 701, Body: claim(x)}, {ID: 702, Body: status(x, x)},
			{ID: 703, Body: status(x+"-3", x)}, {ID: 706, Body: corr}}, 1},
		{"a repost with -3 while -2 is unused", []Comment{
			{ID: 701, Body: claim(x)}, {ID: 702, Body: status(x, x)},
			{ID: 704, Body: status(x+"-3", x)}, {ID: 706, Body: corr}}, 0},
		{"a repost whose own ID is shared", []Comment{
			{ID: 701, Body: claim(x)}, {ID: 702, Body: status(x, x)},
			{ID: 703, Body: status(x+"-2", x)}, {ID: 705, Body: status(x+"-2", x)}, {ID: 706, Body: corr}}, 0},
	} {
		if got := len(run(tc.cs).Advisories); got != tc.want {
			t.Errorf("%s: advisories %d, want %d", tc.name, got, tc.want)
		}
	}
}
