package ledger

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// #109: under protocol 0.2, an evidenced assertion is one whose linked record a
// reader can open. A link to a comment on this ledger that is not among the
// ledger's comments fails (E7). Links elsewhere are not checked.

const (
	ev109Repo  = "example/app"
	ev109Issue = 40
	ev109Base  = "https://github.com/example/app/issues/40#issuecomment-"
)

func ev109Claim() Comment {
	return Comment{ID: 701, Body: `### CLAIM · example/app#41 · Example Bot (example-model-1)

- **Entry ID:** EX-20261110T090000Z
- **Task ID:** example/app#41
- **Type:** CLAIM
- **Actor:** Example Bot, model example-model-1 (self-declared)
- **Scope:** notes/release.md
- **Base commit:** a1b2c3d
`}
}

// ev109Outcome is an OUTCOME, comment 702, whose second assertion has the
// given text, level and evidence.
func ev109Outcome(text, level, evidence string) Comment {
	body := `### OUTCOME · example/app#41 · Example Bot (example-model-1)

- **Entry ID:** EX-20261110T100000Z
- **Task ID:** example/app#41
- **Type:** OUTCOME
- **Actor:** Example Bot, model example-model-1 (self-declared)
- **Head commit:** e4f5a6b
- **Result:** completed

**Assertions**

1. The release notes are updated.
   - **Level:** reported
2. ` + text + `
   - **Level:** ` + level + `
`
	if evidence != "" {
		body += "   - **Evidence:** " + evidence + "\n"
	}
	return Comment{ID: 702, Body: body}
}

func ev109Opts() Options {
	return Options{Protocol: entry.Protocol02, Repository: ev109Repo, Issue: ev109Issue}
}

func ev109Problems(t *testing.T, cs []Comment, opt Options) []string {
	t.Helper()
	var out []string
	for _, p := range CheckCommentsReport(cs, opt).Problems {
		if strings.Contains(p, "not on this ledger") {
			out = append(out, p)
		}
	}
	return out
}

func TestEvidence109BaselinePasses(t *testing.T) {
	cs := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "evidenced", ev109Base+"701")}
	if r := CheckCommentsReport(cs, ev109Opts()); len(r.Problems) != 0 {
		t.Fatalf("baseline ledger: want no problems, got %q", r.Problems)
	}
}

func TestEvidence109MissingCommentFails(t *testing.T) {
	cs := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "evidenced", ev109Base+"799")}
	got := ev109Problems(t, cs, ev109Opts())
	want := "comment 702: E7: assertion 2 is evidenced by comment 799, which is not on this ledger"
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %q, want [%q]", got, want)
	}
}

func TestEvidence109MarkdownLinkAndLetterCase(t *testing.T) {
	for _, ev := range []string{
		"[the claim](" + ev109Base + "799)",
		"<" + ev109Base + "799>",
		"[the claim](HTTPS://GitHub.com/example/app/issues/40#issuecomment-799)",
		"see " + ev109Base + "701 and " + ev109Base + "799",
	} {
		cs := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "Evidenced", ev)}
		if got := ev109Problems(t, cs, ev109Opts()); len(got) != 1 || !strings.Contains(got[0], "comment 799") {
			t.Errorf("evidence %q: want one problem naming comment 799, got %q", ev, got)
		}
	}
}

func TestEvidence109NotChecked(t *testing.T) {
	cases := map[string]struct {
		level, evidence string
		opt             Options
	}{
		"another issue":        {"evidenced", "https://github.com/example/app/issues/41#issuecomment-799", ev109Opts()},
		"another repository":   {"evidenced", "https://github.com/example/other/issues/40#issuecomment-799", ev109Opts()},
		"a CI run":             {"evidenced", "https://github.com/example/app/actions/runs/12345", ev109Opts()},
		"a commit":             {"evidenced", "https://github.com/example/app/commit/e4f5a6b", ev109Opts()},
		"a bare anchor":        {"evidenced", "#issuecomment-799", ev109Opts()},
		"a link in code":       {"evidenced", "`" + ev109Base + "799`", ev109Opts()},
		"protocol 0.1":         {"evidenced", ev109Base + "799", Options{Repository: ev109Repo, Issue: ev109Issue}},
		"no repository known":  {"evidenced", ev109Base + "799", Options{Protocol: entry.Protocol02, Issue: ev109Issue}},
		"no issue known":       {"evidenced", ev109Base + "799", Options{Protocol: entry.Protocol02, Repository: ev109Repo}},
		"a reported assertion": {"reported", "", ev109Opts()},
	}
	for name, c := range cases {
		text := "The CLAIM is on the ledger."
		if c.level == "reported" {
			text = "The CLAIM is at " + ev109Base + "799."
		}
		cs := []Comment{ev109Claim(), ev109Outcome(text, c.level, c.evidence)}
		if got := ev109Problems(t, cs, c.opt); len(got) != 0 {
			t.Errorf("%s: want no link problem, got %q", name, got)
		}
	}
}

func TestEvidence109CorrectionEvidence(t *testing.T) {
	correction := func(ev string) Comment {
		return Comment{ID: 703, Body: `### CORRECTION · example/app#41 · Example Bot (example-model-1)

- **Entry ID:** EX-20261110T110000Z
- **Task ID:** example/app#41
- **Type:** CORRECTION
- **Actor:** Example Bot, model example-model-1 (self-declared)
- **Cites:** EX-20261110T100000Z
- **Original:** "The release notes are updated."
- **Corrected:** they are updated in c7d8e9f.
- **Why:** the change was left uncommitted.
- **Evidence:** ` + ev + `
`}
	}
	base := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "evidenced", ev109Base+"701")}
	if got := ev109Problems(t, append(base, correction(ev109Base+"702")), ev109Opts()); len(got) != 0 {
		t.Errorf("CORRECTION linking a present comment: want no problem, got %q", got)
	}
	got := ev109Problems(t, append(base, correction(ev109Base+"799")), ev109Opts())
	want := "comment 703: E7: the CORRECTION's Evidence links comment 799, which is not on this ledger"
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %q, want [%q]", got, want)
	}
}

func TestEvidence109WrongKindAdvisory(t *testing.T) {
	adv := func(text string) []string {
		cs := []Comment{ev109Claim(), ev109Outcome(text, "evidenced", ev109Base+"701")}
		r := CheckCommentsReport(cs, ev109Opts())
		if len(r.Problems) != 0 {
			t.Errorf("%q: an advisory is not a problem, got problems %q", text, r.Problems)
		}
		var out []string
		for _, a := range r.Advisories {
			if strings.Contains(a, "evidence links") {
				out = append(out, a)
			}
		}
		return out
	}
	got := adv("The latest comment before this OUTCOME was Example Bot Two's OUTCOME.")
	want := fmt.Sprintf("comment 702: advisory: assertion 2 names an OUTCOME, but its evidence links a CLAIM (comment 701)")
	if len(got) != 1 || got[0] != want {
		t.Errorf("one type named, another linked: got %q, want [%q]", got, want)
	}
	for _, text := range []string{
		"The CLAIM is on the ledger.",           // names the type it links
		"The CLAIM was followed by an OUTCOME.", // names two types
		"The release work was claimed.",         // names none
		"The outcome is recorded.",              // a word, not the type
	} {
		if got := adv(text); len(got) != 0 {
			t.Errorf("%q: want no advisory, got %q", text, got)
		}
	}
}

// The lifecycle audit labels this advisory EVIDENCE-LINK-KIND, not
// DUPLICATE-ID-CORRECTED, so it must be told apart from that one.
func TestEvidence109AdvisoryIsRecognised(t *testing.T) {
	if !IsEvidenceKindAdvisory("comment 702: advisory: assertion 2 names an OUTCOME, but its evidence links a CLAIM (comment 701)") {
		t.Error("the wrong-kind advisory is not recognised")
	}
	if IsEvidenceKindAdvisory("comment 702: advisory: entry ID EX-20261110T100000Z is shared, and a CORRECTION names both comments") {
		t.Error("a duplicate-ID advisory is taken for the wrong-kind one")
	}
}

// A repost whose evidence links a comment that is not on the ledger does not
// pass, so it does not repair a duplicated Entry ID under D11.
func TestEvidence109RepostWithMissingLinkDoesNotRepair(t *testing.T) {
	both := ev109Base + "701 and " + ev109Base + "702"
	opt := Options{Repository: ev109Repo, Issue: ev109Issue}
	if !repaired(t, pair(both, true), opt) {
		t.Fatal("test setup: want the pair repaired with a passing repost")
	}
	cs := pair(both, true)
	cs[2].Body += "\n**Assertions**\n\n1. The CLAIM stands.\n   - **Level:** evidenced\n   - **Evidence:** " + ev109Base + "799\n"
	if repaired(t, cs, opt) {
		t.Error("a repost whose evidence links a missing comment: want the pair not repaired")
	}
}

// CU110-2 and CG110-6: Evidence longer than the Markdown parse cap cannot be
// read as rendered, so it fails as too long to check. A URL in it, rendered as
// a link or not, is never taken for a link on its own.
func TestEvidence109LongEvidenceFails(t *testing.T) {
	long := strings.Repeat("x", maxCorrectionParse+10)
	for name, ev := range map[string]string{
		"a link after the cap":      long + " " + ev109Base + "799",
		"a code span after the cap": long + " `" + ev109Base + "799`",
		"no link at all":            long,
	} {
		cs := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "evidenced", ev)}
		var tooLong, missing int
		for _, p := range CheckCommentsReport(cs, ev109Opts()).Problems {
			if strings.Contains(p, "E7: assertion 2's Evidence is longer than") {
				tooLong++
			}
			if strings.Contains(p, "comment 799") {
				missing++
			}
		}
		if tooLong != 1 || missing != 0 {
			t.Errorf("%s: want one too-long problem and none naming comment 799, got %d and %d", name, tooLong, missing)
		}
	}
	// The CORRECTION's Evidence is held to the same bound.
	cs := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "evidenced", ev109Base+"701"), {ID: 703, Body: `### CORRECTION · example/app#41 · Example Bot (example-model-1)

- **Entry ID:** EX-20261110T110000Z
- **Task ID:** example/app#41
- **Type:** CORRECTION
- **Actor:** Example Bot, model example-model-1 (self-declared)
- **Cites:** EX-20261110T100000Z
- **Original:** "The release notes are updated."
- **Corrected:** they are updated in c7d8e9f.
- **Why:** the change was left uncommitted.
- **Evidence:** ` + long + `
`}}
	found := false
	for _, p := range CheckCommentsReport(cs, ev109Opts()).Problems {
		if strings.HasPrefix(p, "comment 703: E7: the CORRECTION's Evidence is longer than") {
			found = true
		}
	}
	if !found {
		t.Error("a CORRECTION with Evidence past the cap: want the too-long problem")
	}
}

// CU110-3: a comment ID too large to read names no comment on the ledger.
func TestEvidence109OverflowingIDFails(t *testing.T) {
	big := "99999999999999999999999"
	cs := []Comment{ev109Claim(), ev109Outcome("The CLAIM is on the ledger.", "evidenced", ev109Base+big)}
	if got := ev109Problems(t, cs, ev109Opts()); len(got) != 1 || !strings.Contains(got[0], "comment "+big) {
		t.Errorf("an ID that overflows: want one problem naming it, got %q", got)
	}
}

// CU110-4: a comment whose heading names no protocol entry type gives no
// wrong-kind advisory.
func TestEvidence109UnknownTypeGivesNoAdvisory(t *testing.T) {
	odd := ev109Claim()
	odd.Body = strings.Replace(odd.Body, "### CLAIM ·", "### NOTE ·", 1)
	cs := []Comment{odd, ev109Outcome("Example Bot Two's OUTCOME is on the ledger.", "evidenced", ev109Base+"701")}
	for _, a := range CheckCommentsReport(cs, ev109Opts()).Advisories {
		if strings.Contains(a, "evidence links") {
			t.Errorf("a link to a comment of no protocol type: want no advisory, got %q", a)
		}
	}
}
