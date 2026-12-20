package ledger

import (
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

func correctionOfMalformed(id, cites, link string) string {
	return "### CORRECTION " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
		"- **Entry ID:** " + id + "\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** CORRECTION\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** " + cites + "\n" +
		"- **Original:** the entry in " + link + " gave its Entry ID without seconds.\n" +
		"- **Corrected:** it is posted again as PX-20261112T090000Z.\n" +
		"- **Why:** the ID was written without its seconds.\n" +
		"- **Evidence:** the two comments above.\n"
}

// #124 (protocol 0.3): an entry whose own Entry ID is malformed stays as it
// is once its author posts it again under a well-formed ID and a CORRECTION
// cites the new entry and names the malformed comment by link; the malformed
// comment is then an advisory, not a failure.
func TestV03MalformedIDNamedByACorrectionIsAnAdvisory(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	comments := []Comment{
		{ID: 801, Body: claim("PX-20261112T0900Z")},
		{ID: 802, Body: claim("PX-20261112T090000Z")},
		{ID: 803, Body: correctionOfMalformed("PX-20261112T091000Z", "PX-20261112T090000Z", link+"801")},
	}
	r := CheckCommentsReport(comments, Options{Protocol: entry.Protocol03})
	if has(r.Problems, "E2") {
		t.Errorf("0.3: want the corrected malformed ID out of the problems, got %v", r.Problems)
	}
	if !has(r.Advisories, "comment 801", "PX-20261112T0900Z", "comment 803") {
		t.Errorf("0.3: want an advisory naming the malformed comment and the CORRECTION, got %v", r.Advisories)
	}

	// The same comments under 0.2: the malformed ID fails, as before.
	if p := CheckCommentsReport(comments, Options{Protocol: entry.Protocol02}).Problems; !has(p, "comment 801", "E2") {
		t.Errorf("0.2: want the malformed ID reported as a problem, got %v", p)
	}

	// Under 0.3, without the CORRECTION the malformed ID still fails.
	r = CheckCommentsReport(comments[:2], Options{Protocol: entry.Protocol03})
	if !has(r.Problems, "comment 801", "E2") || len(r.Advisories) != 0 {
		t.Errorf("0.3, no CORRECTION: want the malformed ID a problem and no advisory, got %v / %v", r.Problems, r.Advisories)
	}

	// Under 0.3, a CORRECTION that names another comment does not repair it.
	comments[2].Body = correctionOfMalformed("PX-20261112T091000Z", "PX-20261112T090000Z", link+"802")
	r = CheckCommentsReport(comments, Options{Protocol: entry.Protocol03})
	if !has(r.Problems, "comment 801", "E2") {
		t.Errorf("0.3, wrong comment named: want the malformed ID still a problem, got %v", r.Problems)
	}
}

// #124: the CORRECTION has to cite the new entry, posted after the malformed
// one; citing an earlier entry is not the repost the rule asks for.
func TestV03MalformedIDNeedsALaterRepost(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	comments := []Comment{
		{ID: 800, Body: claim("PX-20261112T085900Z")},
		{ID: 801, Body: claim("PX-20261112T0900Z")},
		{ID: 803, Body: correctionOfMalformed("PX-20261112T091000Z", "PX-20261112T085900Z", link+"801")},
	}
	r := CheckCommentsReport(comments, Options{Protocol: entry.Protocol03})
	if !has(r.Problems, "comment 801", "E2") {
		t.Errorf("0.3, no repost: want the malformed ID still a problem, got %v", r.Problems)
	}
}

// #124: under 0.3 the 0.2 rules still hold, so a Cites value that is not a
// well-formed Entry ID fails E9.
func TestV03CitesMustStillBeWellFormed(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	comments := []Comment{
		{ID: 801, Body: claim("PX-20261112T0900Z")},
		{ID: 803, Body: correctionOfMalformed("PX-20261112T091000Z", "PX-20261112T0900Z", link+"801")},
	}
	if p := CheckCommentsReport(comments, Options{Protocol: entry.Protocol03}).Problems; !has(p, "comment 803", "E9") {
		t.Errorf("0.3: want the malformed Cites value to fail E9, got %v", p)
	}
}

// CG133-1: the CORRECTION has to cite the same entry posted again, so a
// later entry that differs in anything but its Entry ID is not the repost
// (decision D3 A, 2026-12-20). Spacing does not count as a difference.
func TestV03RepostMustBeTheSameEntry(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	malformed := claim("PX-20261112T0900Z")
	for _, tc := range []struct {
		name, repost string
		repaired     bool
	}{
		{"the same entry", claim("PX-20261112T090000Z"), true},
		{"the same entry with other spacing", strings.Replace(claim("PX-20261112T090000Z"), "add a changelog", "add  a changelog ", 1), true},
		{"an unrelated STATUS", status("PX-20261112T090000Z", "PX-20261112T085900Z"), false},
		{"a CLAIM with another scope", strings.Replace(claim("PX-20261112T090000Z"), "add a changelog template", "add a release note", 1), false},
	} {
		comments := []Comment{
			{ID: 800, Body: claim("PX-20261112T085900Z")},
			{ID: 801, Body: malformed},
			{ID: 802, Body: tc.repost},
			{ID: 803, Body: correctionOfMalformed("PX-20261112T091000Z", "PX-20261112T090000Z", link+"801")},
		}
		r := CheckCommentsReport(comments, Options{Protocol: entry.Protocol03})
		if got := !has(r.Problems, "comment 801", "E2"); got != tc.repaired {
			t.Errorf("%s: repaired = %v, want %v: %v / %v", tc.name, got, tc.repaired, r.Problems, r.Advisories)
		}
	}
}

// CG133-4 (round 2 of CG133-1): only the entry's own Entry ID field is left
// out of the comparison. A line that looks like the field but sits inside a
// fence is quoted text, so two entries that differ there are not one entry.
func TestV03RepostFencedEntryIDLineCounts(t *testing.T) {
	const link = "https://github.com/example/app/issues/40#issuecomment-"
	fenced := func(id, quoted string) string {
		return claim(id) + "\n```\n- **Entry ID:** " + quoted + "\n```\n"
	}
	for _, tc := range []struct {
		name     string
		repost   string
		repaired bool
	}{
		{"same quoted line", fenced("PX-20261112T090000Z", "quoted-A"), true},
		{"different quoted line", fenced("PX-20261112T090000Z", "quoted-B"), false},
	} {
		comments := []Comment{
			{ID: 801, Body: fenced("PX-20261112T0900Z", "quoted-A")},
			{ID: 802, Body: tc.repost},
			{ID: 803, Body: correctionOfMalformed("PX-20261112T091000Z", "PX-20261112T090000Z", link+"801")},
		}
		r := CheckCommentsReport(comments, Options{Protocol: entry.Protocol03})
		if got := !has(r.Problems, "comment 801", "E2"); got != tc.repaired {
			t.Errorf("%s: repaired = %v, want %v: %v / %v", tc.name, got, tc.repaired, r.Problems, r.Advisories)
		}
	}
}
