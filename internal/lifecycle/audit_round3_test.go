package lifecycle

import (
	"slices"
	"strings"
	"testing"
)

// Review round 3 of PR #60 (findings ledger PX60-30 to PX60-35).

// PX60-30: the author's own open claim is the outgoing one, even when it
// cites only its successor, and a successor is judged against the outgoing
// holder, not the OUTCOME's own model.
func TestRound3PX30OutgoingIsTheAuthorsOwnClaim(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent A", "Model 2", "", 102)
	out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 1", round2NextID, "handed off", 103)
	r := reviewRun(t, reviewSnapshot(a, b, out), AuditOptions{})
	if r.Blockers != 0 || !slices.Equal(r.ClosedClaims, []string{round2FirstID}) || !slices.Equal(r.OpenClaims, []string{round2NextID}) {
		t.Errorf("Model 1's own claim is outgoing and Model 2's is the successor:\n%s", r.Text())
	}

	// GPT-6.2 holds the claim; GPT-6.2 Sol hands off naming a later GPT-6.2
	// Pro claim. Pro is the same holder as the outgoing claim under #51, so
	// it is not a next holder.
	o := reviewClaim(round2FirstID, round2FirstAt, round2Task, "ChatGPT", "GPT-6.2", "", 101)
	hand := reviewOutcome(round2NextID, round2NextAt, round2Task, "ChatGPT", "GPT-6.2 Sol", round2FirstID+", "+round2OutID, "handed off", 102)
	pro := reviewClaim(round2OutID, round2OutAt, round2Task, "ChatGPT", "GPT-6.2 Pro", "", 103)
	r = reviewRun(t, reviewSnapshot(o, hand, pro), AuditOptions{})
	if !reviewHas(r, "HANDOVER-MISSING-CLAIM", round2NextID) {
		t.Errorf("a successor that is the outgoing holder is not a next holder:\n%s", r.Text())
	}
}

// PX60-31: a comment whose first line is not its heading is a boundary
// failure, even when that line opens a fenced preamble.
func TestRound3PX31FencedPreambleIsABoundaryFailure(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	a.Body = "~~~text\nquoted preamble\n~~~\n\n" + a.Body
	r := reviewRun(t, reviewSnapshot(a), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") || len(r.OpenClaims) != 0 {
		t.Errorf("a fenced preamble before the heading must fail the boundary check:\n%s", r.Text())
	}
}

// PX60-32: a backtick line with a backtick in its info string is not a fence,
// so it cannot hide a second posted entry.
func TestRound3PX32InvalidBacktickOpenerIsNotAFence(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent B", "Model 2", "", 102)
	a.Body += "\n```not`a-fence\n" + b.Body
	r := reviewRun(t, reviewSnapshot(a), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") || len(r.OpenClaims) != 0 {
		t.Errorf("both entries must be seen, so the comment fails the boundary check:\n%s", r.Text())
	}
}

// PX60-33: a thematic break is not a list item, and a fence opened inside a
// list item ends with that item.
func TestRound3PX33IntervalBlockContext(t *testing.T) {
	for _, tc := range []struct{ name, opening string }{
		{"thematic break", "- - -\n  - **Stale interval:** 1 hour."},
		{"list-local fence", "- Examples:\n  ~~~md\n  examples\n- **Stale interval:** 1 hour."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := reviewSnapshot(reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101))
			s.IssueBody = &tc.opening
			r := reviewRun(t, s, AuditOptions{})
			if r.StaleInterval != "1h" || r.IntervalSource != "issue body" {
				t.Errorf("got %s (%s), want 1h (issue body)", r.StaleInterval, r.IntervalSource)
			}
		})
	}
}

// PX60-34: a handover naming a skipped CLAIM adds no handover finding, even
// from an author with no open claim (decision on #20).
func TestRound3PX34SkippedSuccessorAddsNoHandoverFinding(t *testing.T) {
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent B", "Model 2", "", 101)
	b.Body = strings.Replace(b.Body, "Agent B (Model 2)", "Agent B (Model 9)", 1)
	out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 1", round2NextID, "handed off", 102)
	r := reviewRun(t, reviewSnapshot(b, out), AuditOptions{})
	if !reviewHas(r, "E4", round2NextID) || reviewHas(r, "HANDOVER-MISSING-CLAIM", round2OutID) {
		t.Errorf("only the skipped CLAIM's own failure is reported:\n%s", r.Text())
	}
}
