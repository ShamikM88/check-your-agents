package lifecycle

import (
	"slices"
	"testing"
)

// Review round 5 of PR #60 (findings ledger PX60-41, CG60-12).

// PX60-41: when the outgoing claim is a generic model's, the fallback closes
// only the claims that match both that holder and the OUTCOME's author, so a
// different concrete model's claim stays open.
func TestRound5PX41FallbackMatchesHolderAndAuthor(t *testing.T) {
	const (
		genericID = "AA-20261120T080000Z"
		solID     = "AB-20261120T081000Z"
		proID     = "AC-20261120T082000Z"
		bID       = "BA-20261120T083000Z"
		outID     = "AD-20261120T090000Z"
	)
	generic := reviewClaim(genericID, "2026-11-20T08:00:00Z", round2Task, "ChatGPT", "GPT-6.2", "", 101)
	sol := reviewClaim(solID, "2026-11-20T08:10:00Z", round2Task, "ChatGPT", "GPT-6.2 Sol", "", 102)
	pro := reviewClaim(proID, "2026-11-20T08:20:00Z", round2Task, "ChatGPT", "GPT-6.2 Pro", "", 103)
	b := reviewClaim(bID, "2026-11-20T08:30:00Z", round2Task, "Agent B", "Model 2", "", 104)
	out := reviewOutcome(outID, "2026-11-20T09:00:00Z", round2Task, "ChatGPT", "GPT-6.2 Sol", bID, "handed off", 105)
	r := reviewRun(t, reviewSnapshot(generic, sol, pro, b, out), AuditOptions{})
	if !slices.Equal(r.ClosedClaims, []string{genericID, solID}) || !slices.Equal(r.OpenClaims, []string{proID, bID}) {
		t.Errorf("the generic and Sol claims close; Pro's and B's stay open:\n%s", r.Text())
	}
	if !reviewHas(r, "SAME-TASK-CONFLICT", proID) {
		t.Errorf("Pro's open claim beside the next holder's is a same-task conflict:\n%s", r.Text())
	}
}
