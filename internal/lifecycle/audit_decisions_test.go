package lifecycle

import "testing"

// Maintainer decision 1 of 2026-11-22 (#20): a handover OUTCOME passes when
// the next holder's CLAIM it names is in the snapshot, on the same task, by
// a different holder, whether that CLAIM was posted before or after the
// OUTCOME. Once the handover closes the outgoing claim there is no
// same-task conflict.
func TestDecisionHandoverNextHolderClaimPostedFirst(t *testing.T) {
	const task = "example/app#20"
	claimA := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", task, "Agent A", "Model 1", "", 101)
	claimB := reviewClaim("BB-20261120T083000Z", "2026-11-20T08:30:00Z", task, "Agent B", "Model 2", "", 102)

	for _, tc := range []struct{ name, cites string }{
		{"cites only the next holder's claim", "BB-20261120T083000Z"},
		{"cites its own claim and the next holder's", "AA-20261120T080000Z, BB-20261120T083000Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", task, "Agent A", "Model 1", tc.cites, "handed off", 103)
			r := reviewRun(t, reviewSnapshot(claimA, claimB, out), AuditOptions{})
			if r.Blockers != 0 {
				t.Fatalf("claim-first handover should pass, got %d blocker(s):\n%s", r.Blockers, r.Text())
			}
			for _, rule := range []string{"HANDOVER-MISSING-CLAIM", "SAME-TASK-CONFLICT", "NON-HOLDER-OUTCOME"} {
				if reviewHas(r, rule, "") {
					t.Errorf("unexpected %s:\n%s", rule, r.Text())
				}
			}
			if got := r.ClosedClaims; len(got) != 1 || got[0] != "AA-20261120T080000Z" {
				t.Errorf("closed claims = %v, want the outgoing claim AA-20261120T080000Z", got)
			}
			if got := r.OpenClaims; len(got) != 1 || got[0] != "BB-20261120T083000Z" {
				t.Errorf("open claims = %v, want the next holder's claim BB-20261120T083000Z", got)
			}
		})
	}
}

// The decision keeps the other three conditions: the named CLAIM must be in
// the snapshot, on the same task and by a different holder.
func TestDecisionHandoverStillNeedsPresenceTaskAndHolder(t *testing.T) {
	const task = "example/app#20"
	claimA := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", task, "Agent A", "Model 1", "", 101)
	for _, tc := range []struct {
		name  string
		other LiveComment
		cites string
	}{
		{"named claim is on another task",
			reviewClaim("BB-20261120T083000Z", "2026-11-20T08:30:00Z", "example/app#21", "Agent B", "Model 2", "", 102),
			"BB-20261120T083000Z"},
		{"named claim is by the same holder",
			reviewClaim("AA-20261120T083000Z", "2026-11-20T08:30:00Z", task, "Agent A", "Model 1", "", 102),
			"AA-20261120T083000Z"},
		{"named claim is not in the snapshot",
			reviewStatus("AA-20261120T083000Z", "2026-11-20T08:30:00Z", task, "Agent A", "Model 1", 102),
			"ZZ-20261120T083000Z"},
		{"named entry is not a claim",
			reviewStatus("BB-20261120T083000Z", "2026-11-20T08:30:00Z", task, "Agent B", "Model 2", 102),
			"BB-20261120T083000Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", task, "Agent A", "Model 1", tc.cites, "handed off", 103)
			r := reviewRun(t, reviewSnapshot(claimA, tc.other, out), AuditOptions{})
			if !reviewHas(r, "HANDOVER-MISSING-CLAIM", "AA-20261120T090000Z") {
				t.Fatalf("expected HANDOVER-MISSING-CLAIM:\n%s", r.Text())
			}
		})
	}
}

// A cited CLAIM is the next holder's only when the OUTCOME's author is the
// outgoing holder. A handed-off OUTCOME by someone who holds no open claim
// on the task keeps the closure rules: a different product is a non-holder
// closure, and the same product on a different model closes the cited claim
// with an advisory (decision of 2026-11-21). The cited claim is then the
// outgoing claim, not a next holder's.
func TestDecisionHandoverByANonHolderKeepsClosureRules(t *testing.T) {
	const task = "example/app#20"
	claimA := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", task, "Agent A", "Model 2", "", 101)
	t.Run("different product", func(t *testing.T) {
		out := reviewOutcome("BB-20261120T090000Z", "2026-11-20T09:00:00Z", task, "Agent B", "Model 2", "AA-20261120T080000Z", "handed off", 102)
		r := reviewRun(t, reviewSnapshot(claimA, out), AuditOptions{})
		if !reviewHas(r, "NON-HOLDER-OUTCOME", "BB-20261120T090000Z") || !reviewHas(r, "HANDOVER-MISSING-CLAIM", "BB-20261120T090000Z") {
			t.Fatalf("expected NON-HOLDER-OUTCOME and HANDOVER-MISSING-CLAIM:\n%s", r.Text())
		}
		if got := r.OpenClaims; len(got) != 1 || got[0] != "AA-20261120T080000Z" {
			t.Errorf("open claims = %v, want AA-20261120T080000Z", got)
		}
	})
	t.Run("same product on a different model", func(t *testing.T) {
		out := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", task, "Agent A", "Model 1", "AA-20261120T080000Z", "handed off", 102)
		r := reviewRun(t, reviewSnapshot(claimA, out), AuditOptions{})
		if !reviewHas(r, "HOLDER-MODEL-MISMATCH", "AA-20261120T090000Z") || !reviewHas(r, "HANDOVER-MISSING-CLAIM", "AA-20261120T090000Z") {
			t.Fatalf("expected HOLDER-MODEL-MISMATCH and HANDOVER-MISSING-CLAIM:\n%s", r.Text())
		}
		if got := r.ClosedClaims; len(got) != 1 || got[0] != "AA-20261120T080000Z" {
			t.Errorf("closed claims = %v, want AA-20261120T080000Z", got)
		}
	})
}

// The holder's product on a different model hands off to a next holder that
// claimed first: the outgoing claim closes with HOLDER-MODEL-MISMATCH and the
// next holder's CLAIM is neither a closure target nor a conflict.
func TestDecisionHandoverByTheHolderProductOnAnotherModel(t *testing.T) {
	const task = "example/app#20"
	claimA := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", task, "Agent A", "Model 2", "", 101)
	claimB := reviewClaim("BB-20261120T083000Z", "2026-11-20T08:30:00Z", task, "Agent B", "Model 3", "", 102)
	out := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", task, "Agent A", "Model 1",
		"AA-20261120T080000Z, BB-20261120T083000Z", "handed off", 103)
	r := reviewRun(t, reviewSnapshot(claimA, claimB, out), AuditOptions{})
	if r.Blockers != 0 || !reviewHas(r, "HOLDER-MODEL-MISMATCH", "AA-20261120T090000Z") {
		t.Fatalf("expected no blockers and a HOLDER-MODEL-MISMATCH advisory:\n%s", r.Text())
	}
	if got := r.ClosedClaims; len(got) != 1 || got[0] != "AA-20261120T080000Z" {
		t.Errorf("closed claims = %v, want AA-20261120T080000Z", got)
	}
	if got := r.OpenClaims; len(got) != 1 || got[0] != "BB-20261120T083000Z" {
		t.Errorf("open claims = %v, want BB-20261120T083000Z", got)
	}
}
