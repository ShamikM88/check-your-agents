package lifecycle

import (
	"slices"
	"strings"
	"testing"
)

// Review round 4 of PR #60 (findings ledger CG60-11 and PX60-36 to PX60-39).

// CG60-11, PX60-37: a thematic break inside a list item ends only the lists
// it is outside of, so a field nested in that item is still not the
// declaration. A break at the top level still ends every list.
func TestRound4CG11NestedThematicBreakKeepsTheList(t *testing.T) {
	for _, tc := range []struct{ name, opening, interval, source string }{
		{"nested dash break", "- **Examples:**\n  - - -\n  - **Stale interval:** 1 hour.", "24h", "protocol default"},
		{"nested star break", "- Examples:\n  * * *\n  - **Stale interval:** 1 hour.", "24h", "protocol default"},
		{"top-level field after a nested break", "- Examples:\n  * * *\n- **Stale interval:** 1 hour.", "1h", "issue body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := reviewSnapshot(reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101))
			s.IssueBody = &tc.opening
			r := reviewRun(t, s, AuditOptions{})
			if r.StaleInterval != tc.interval || r.IntervalSource != tc.source {
				t.Errorf("got %s (%s), want %s (%s)", r.StaleInterval, r.IntervalSource, tc.interval, tc.source)
			}
		})
	}
}

// PX60-36: when the author's own open claim is the outgoing one and it cites
// only its successor, the OUTCOME closes the outgoing holder's claim, not
// every claim its own model name matches.
func TestRound4PX36FallbackClosesOnlyTheOutgoingHolder(t *testing.T) {
	pro := reviewClaim(round2FirstID, round2FirstAt, round2Task, "ChatGPT", "GPT-6.2 Pro", "", 101)
	sol := reviewClaim(round2NextID, round2NextAt, round2Task, "ChatGPT", "GPT-6.2 Sol", "", 102)
	out := reviewOutcome(round2OutID, round2OutAt, round2Task, "ChatGPT", "GPT-6.2", round2NextID, "handed off", 103)
	r := reviewRun(t, reviewSnapshot(pro, sol, out), AuditOptions{})
	if r.Blockers != 0 || !slices.Equal(r.ClosedClaims, []string{round2FirstID}) || !slices.Equal(r.OpenClaims, []string{round2NextID}) {
		t.Errorf("Pro's claim closes and Sol's, the successor, stays open:\n%s", r.Text())
	}
}

// PX60-38: a holder's handover naming a skipped CLAIM adds no handover
// finding, whatever task the skipped CLAIM is on (decision 2 of 2026-11-22
// on #20). The skipped CLAIM's own blocker stays.
func TestRound4PX38HolderNamingSkippedClaimAddsNoHandoverFinding(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, "example/app#21", "Agent B", "Model 2", "", 102)
	b.Body = strings.Replace(b.Body, "Agent B (Model 2)", "Agent B (Model 9)", 1)
	out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 1", round2NextID, "handed off", 103)
	r := reviewRun(t, reviewSnapshot(a, b, out), AuditOptions{})
	if !reviewHas(r, "E4", round2NextID) || reviewHas(r, "HANDOVER-MISSING-CLAIM", round2OutID) ||
		!slices.Equal(r.ClosedClaims, []string{round2FirstID}) {
		t.Errorf("only the skipped CLAIM's own failure is reported, and A's claim closes:\n%s", r.Text())
	}
}

// PX60-39: a comment with a fenced preamble and two entries gets one
// boundary finding, with its task and entry IDs.
func TestRound4PX39OneBoundaryFindingPerComment(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent A", "Model 1", "", 102)
	a.Body = "~~~text\nnote\n~~~\n" + a.Body + "\n" + b.Body
	r := reviewRun(t, reviewSnapshot(a), AuditOptions{})
	n := 0
	for _, f := range r.Findings {
		if f.Rule == "COMMENT-BOUNDARY" {
			n++
			// CG60-12: the finding names the task and both entries exactly.
			if f.TaskID != round2Task || !slices.Equal(f.EntryIDs, []string{round2FirstID, round2NextID}) {
				t.Errorf("want the boundary finding to name %s and both entries: %+v", round2Task, f)
			}
		}
	}
	if n != 1 {
		t.Errorf("got %d COMMENT-BOUNDARY findings, want 1:\n%s", n, r.Text())
	}

	// A fenced preamble before one entry still names its task and entry.
	c := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	c.Body = "~~~text\nnote\n~~~\n" + c.Body
	r = reviewRun(t, reviewSnapshot(c), AuditOptions{})
	if f, ok := reviewFinding(r, "COMMENT-BOUNDARY"); !ok || f.TaskID != round2Task || !slices.Equal(f.EntryIDs, []string{round2FirstID}) {
		t.Errorf("want one boundary finding naming %s and %s:\n%s", round2Task, round2FirstID, r.Text())
	}
}
