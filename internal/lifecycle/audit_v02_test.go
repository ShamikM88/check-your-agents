package lifecycle

import (
	"strings"
	"testing"
)

// The 0.2 audit rules (#68). Each case runs under 0.2 and under 0.1, which
// must read the snapshot as before.

const v02Task = "example/app#20"

var v02 = AuditOptions{Protocol: "0.2"}

func v02Decision(id, at, cites, value string, cid int64) LiveComment {
	return reviewC(cid, at, reviewBody("DECISION", id, v02Task, "PM (a person)", "PM, a person",
		"- **Cites:** "+cites+"\n", "- **Decision:** "+value+", **Person:** PM\n"))
}

func v02ClaimWith(id, at, product, model, extra string, cid int64) LiveComment {
	h, a := reviewActor(product, model)
	return reviewC(cid, at, reviewBody("CLAIM", id, v02Task, h, a, extra))
}

func v02StatusWith(id, at, product, model, extra string, cid int64) LiveComment {
	h, a := reviewActor(product, model)
	return reviewC(cid, at, reviewBody("STATUS", id, v02Task, h, a, extra))
}

func openClaimReason(r *AuditReport, id string) string {
	for _, f := range r.Findings {
		if f.Rule == "OPEN-CLAIM" && len(f.EntryIDs) == 1 && f.EntryIDs[0] == id {
			return f.Reason
		}
	}
	return ""
}

// D3: a DECISION close closes the claims it cites, and the advisory goes.
func TestV02AuditDecisionCloseClosesTheCitedClaim(t *testing.T) {
	snap := func() *LiveSnapshot {
		return reviewSnapshot(
			reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
			reviewClaim("BB-20261120T083000Z", "2026-11-20T08:30:00Z", v02Task, "Agent B", "Model 2", "", 102),
			v02Decision("PM-20261120T090000Z", "2026-11-20T09:00:00Z", "AA-20261120T080000Z", "close", 103))
	}
	r := reviewRun(t, snap(), v02)
	if got := r.ClosedClaims; len(got) != 1 || got[0] != "AA-20261120T080000Z" {
		t.Errorf("0.2: closed claims = %v, want AA-20261120T080000Z", got)
	}
	for _, rule := range []string{"DECISION-CLOSE-NO-EFFECT", "SAME-TASK-CONFLICT"} {
		if reviewHas(r, rule, "") {
			t.Errorf("0.2: unexpected %s:\n%s", rule, r.Text())
		}
	}
	r = reviewRun(t, snap(), AuditOptions{})
	if len(r.ClosedClaims) != 0 || !reviewHas(r, "DECISION-CLOSE-NO-EFFECT", "PM-20261120T090000Z") || !reviewHas(r, "SAME-TASK-CONFLICT", "") {
		t.Errorf("0.1: want no closed claim, the advisory and the conflict, got:\n%s", r.Text())
	}
}

// D3: a close that cites no open CLAIM closes nothing, and says so.
func TestV02AuditDecisionCloseWithNoOpenClaim(t *testing.T) {
	r := reviewRun(t, reviewSnapshot(
		reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
		reviewStatus("AA-20261120T081000Z", "2026-11-20T08:10:00Z", v02Task, "Agent A", "Model 1", 102),
		v02Decision("PM-20261120T090000Z", "2026-11-20T09:00:00Z", "AA-20261120T081000Z", "close", 103)), v02)
	f, ok := reviewFinding(r, "DECISION-CLOSE-NO-OPEN-CLAIM")
	if !ok || !strings.Contains(f.Reason, "cites no open CLAIM") || len(r.OpenClaims) != 1 || reviewHas(r, "DECISION-CLOSE-NO-EFFECT", "") {
		t.Errorf("0.2: want the claim open and an advisory that the close cites no open CLAIM, got:\n%s", r.Text())
	}
}

// D1: a claim's own Check in by replaces the ledger's interval until its
// holder's next entry; an entry without the field returns it to the
// interval.
func TestV02AuditCheckInBy(t *testing.T) {
	for _, tc := range []struct {
		name      string
		comments  []LiveComment
		want, was string // freshness under 0.2, and under 0.1
	}{
		{"a duration that has passed", []LiveComment{
			v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "- **Check in by:** 1 hour", 101),
		}, "stale", "fresh"},
		{"a time that has not passed", []LiveComment{
			v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "- **Check in by:** 2026-11-20T13:00:00Z", 101),
		}, "fresh", "fresh"},
		{"a later entry without the field", []LiveComment{
			v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "- **Check in by:** 1 hour", 101),
			v02StatusWith("AA-20261120T093000Z", "2026-11-20T09:30:00Z", "Agent A", "Model 1", "- **Note:** still working.", 102),
		}, "fresh", "fresh"},
		{"a later entry that sets a new time", []LiveComment{
			v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "", 101),
			v02StatusWith("AA-20261120T093000Z", "2026-11-20T09:30:00Z", "Agent A", "Model 1", "- **Check in by:** 2026-11-20T11:00:00Z", 102),
		}, "stale", "fresh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, run := range []struct {
				opt  AuditOptions
				want string
			}{{v02, tc.want}, {AuditOptions{}, tc.was}} {
				r := reviewRun(t, reviewSnapshot(tc.comments...), run.opt)
				if reason := openClaimReason(r, "AA-20261120T080000Z"); !strings.HasPrefix(reason, "claim remains "+run.want) {
					t.Errorf("protocol %q: want the claim %s, got %q:\n%s", run.opt.Protocol, run.want, reason, r.Text())
				}
			}
		})
	}
}

// D1: a takeover is allowed once the holder's own check-in time has passed,
// even within the ledger's interval.
func TestV02AuditTakeoverAfterTheCheckInTime(t *testing.T) {
	snap := func() *LiveSnapshot {
		return reviewSnapshot(
			v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "- **Check in by:** 1 hour", 101),
			reviewClaim("BB-20261120T100000Z", "2026-11-20T10:00:00Z", v02Task, "Agent B", "Model 2", "AA-20261120T080000Z", 102))
	}
	if r := reviewRun(t, snap(), v02); r.Blockers != 0 || len(r.ClosedClaims) != 1 {
		t.Errorf("0.2: want the takeover to supersede the claim, got:\n%s", r.Text())
	}
	if r := reviewRun(t, snap(), AuditOptions{}); !reviewHas(r, "TAKEOVER-FRESH", "BB-20261120T100000Z") {
		t.Errorf("0.1: want TAKEOVER-FRESH, got:\n%s", r.Text())
	}
}

// D11: a suffixed Entry ID is a valid, whole ID under 0.2.
func TestV02AuditSuffixedEntryID(t *testing.T) {
	snap := func() *LiveSnapshot {
		return reviewSnapshot(
			reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
			reviewRelease("AA-20261120T080100Z", "2026-11-20T08:01:00Z", v02Task, "Agent A", "Model 1", "AA-20261120T080000Z", 102),
			reviewClaim("AA-20261120T080000Z-2", "2026-11-20T08:02:00Z", v02Task, "Agent A", "Model 1", "", 103))
	}
	r := reviewRun(t, snap(), v02)
	if r.Blockers != 0 || len(r.OpenClaims) != 1 || r.OpenClaims[0] != "AA-20261120T080000Z-2" {
		t.Errorf("0.2: want the suffixed claim open and no blocker, got:\n%s", r.Text())
	}
	if r := reviewRun(t, snap(), AuditOptions{}); !reviewHas(r, "E2", "") {
		t.Errorf("0.1: want E2 for the suffixed ID, got:\n%s", r.Text())
	}
}

// The 0.2 entry rules apply in the audit too (#67): a malformed Check in by
// is an E10 blocker under 0.2 only.
func TestV02AuditAppliesTheEntryRules(t *testing.T) {
	snap := func() *LiveSnapshot {
		return reviewSnapshot(v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "- **Check in by:** soon", 101))
	}
	if r := reviewRun(t, snap(), v02); !reviewHas(r, "E10", "") {
		t.Errorf("0.2: want E10, got:\n%s", r.Text())
	}
	if r := reviewRun(t, snap(), AuditOptions{}); reviewHas(r, "E10", "") || r.Blockers != 0 {
		t.Errorf("0.1: want no E10 and no blocker, got:\n%s", r.Text())
	}
}

// D11: the entries check's corrected-duplicate advisory reaches the audit.
func TestV02AuditCorrectedDuplicate(t *testing.T) {
	const link = "https://github.com/example/app/issues/20#issuecomment-"
	h, a := reviewActor("Agent A", "Model 1")
	corr := reviewC(104, "2026-11-20T08:10:00Z", reviewBody("CORRECTION", "AA-20261120T081000Z", v02Task, h, a,
		"- **Cites:** AA-20261120T080000Z, AA-20261120T080000Z-2\n",
		"- **Original:** "+link+"101 and "+link+"102 share an ID.\n",
		"- **Corrected:** the later one is posted again as AA-20261120T080000Z-2.\n",
		"- **Why:** both were posted in the same second.\n", "- **Evidence:** the two comments.\n"))
	r := reviewRun(t, reviewSnapshot(
		reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
		reviewStatus("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", 102),
		reviewStatus("AA-20261120T080000Z-2", "2026-11-20T08:05:00Z", v02Task, "Agent A", "Model 1", 103),
		corr), v02)
	if reviewHas(r, "E2", "") {
		t.Errorf("0.2: want no E2 blocker for the corrected pair, got:\n%s", r.Text())
	}
	if f, ok := reviewFinding(r, "DUPLICATE-ID-CORRECTED"); !ok || f.Severity != "advisory" {
		t.Errorf("0.2: want a DUPLICATE-ID-CORRECTED advisory, got:\n%s", r.Text())
	}
	// The earliest comment keeps the ID and its effect: the CLAIM stays open.
	// Only the later duplicate is skipped (RV72-1).
	if len(r.OpenClaims) != 1 || r.OpenClaims[0] != "AA-20261120T080000Z" {
		t.Errorf("0.2: want the first comment's CLAIM open, got open claims %v:\n%s", r.OpenClaims, r.Text())
	}
}

// RV72-3: a Check in by on an entry that is not a CLAIM or STATUS (E10
// refuses it there) sets no check-in time.
func TestV02AuditCheckInByOnlyOnClaimOrStatus(t *testing.T) {
	h, a := reviewActor("Agent A", "Model 1")
	corr := reviewC(102, "2026-11-20T08:30:00Z", reviewBody("CORRECTION", "AA-20261120T083000Z", v02Task, h, a,
		"- **Cites:** AA-20261120T080000Z\n", "- **Check in by:** 1 hour\n", "- **Original:** x\n", "- **Corrected:** y\n",
		"- **Why:** z\n", "- **Evidence:** w\n"))
	r := reviewRun(t, reviewSnapshot(
		reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101), corr), v02)
	if reason := openClaimReason(r, "AA-20261120T080000Z"); !strings.HasPrefix(reason, "claim remains fresh") || strings.Contains(reason, "check-in") {
		t.Errorf("want the claim fresh on the ledger's interval, got %q:\n%s", reason, r.Text())
	}
}

// The takeover message names the holder's check-in time when one is set.
func TestV02AuditTakeoverBeforeTheCheckInTime(t *testing.T) {
	r := reviewRun(t, reviewSnapshot(
		v02ClaimWith("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "Agent A", "Model 1", "- **Check in by:** 2026-11-21T08:00:00Z", 101),
		reviewClaim("BB-20261121T070000Z", "2026-11-21T07:00:00Z", v02Task, "Agent B", "Model 2", "AA-20261120T080000Z", 102)), AuditOptions{Protocol: "0.2", AsOf: "2026-11-21T07:30:00Z"})
	f, ok := reviewFinding(r, "TAKEOVER-FRESH")
	if !ok || !strings.Contains(f.Reason, "before the holder's check-in time, 2026-11-21T08:00:00Z") {
		t.Errorf("want TAKEOVER-FRESH naming the check-in time, got:\n%s", r.Text())
	}
}

// D4: under 0.2 a holder's CLAIM that names its own earlier claim in
// Supersedes is a scope change, not an advisory; while another holder's
// earlier claim is open, the same-task conflict stands.
func TestV02AuditSameHolderRevision(t *testing.T) {
	own := func() []LiveComment {
		return []LiveComment{
			reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
			reviewClaim("AA-20261120T083000Z", "2026-11-20T08:30:00Z", v02Task, "Agent A", "Model 1", "AA-20261120T080000Z", 102),
		}
	}
	r := reviewRun(t, reviewSnapshot(own()...), v02)
	if reviewHas(r, "SAME-HOLDER-REVISED-CLAIM", "") || r.Blockers != 0 {
		t.Errorf("0.2: want a plain scope change, got:\n%s", r.Text())
	}
	if r := reviewRun(t, reviewSnapshot(own()...), AuditOptions{}); !reviewHas(r, "SAME-HOLDER-REVISED-CLAIM", "") {
		t.Errorf("0.1: want the advisory, got:\n%s", r.Text())
	}
	other := append([]LiveComment{reviewClaim("BB-20261120T070000Z", "2026-11-20T07:00:00Z", v02Task, "Agent B", "Model 2", "", 100)}, own()...)
	if r := reviewRun(t, reviewSnapshot(other...), v02); !reviewHas(r, "SAME-TASK-CONFLICT", "") {
		t.Errorf("0.2, another holder's claim open: want SAME-TASK-CONFLICT, got:\n%s", r.Text())
	}
}

// D8: under 0.2 an Entry ID whose time is later than its comment's is an
// advisory.
func TestV02AuditEntryIDLaterThanItsComment(t *testing.T) {
	snap := func() *LiveSnapshot {
		return reviewSnapshot(
			reviewClaim("AA-20261120T080500Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
			reviewStatus("AA-20261120T080000Z", "2026-11-20T08:10:00Z", v02Task, "Agent A", "Model 1", 102))
	}
	r := reviewRun(t, snap(), v02)
	if !reviewHas(r, "ENTRY-ID-AFTER-COMMENT", "AA-20261120T080500Z") || reviewHas(r, "ENTRY-ID-AFTER-COMMENT", "AA-20261120T080000Z") {
		t.Errorf("0.2: want the advisory for the later Entry ID only, got:\n%s", r.Text())
	}
	if r := reviewRun(t, snap(), AuditOptions{}); reviewHas(r, "ENTRY-ID-AFTER-COMMENT", "") {
		t.Errorf("0.1: want no advisory, got:\n%s", r.Text())
	}
}

// D8, the maintainer's decision of 2026-11-26: an Entry ID more than an hour
// before its comment is an advisory; within the hour it is normal.
func TestV02AuditEntryIDFarBeforeItsComment(t *testing.T) {
	snap := func() *LiveSnapshot {
		return reviewSnapshot(
			reviewClaim("AA-20261120T065959Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
			reviewStatus("AA-20261120T070100Z", "2026-11-20T08:00:30Z", v02Task, "Agent A", "Model 1", 102),
			reviewStatus("AA-20261120T080500Z", "2026-11-20T09:05:00Z", v02Task, "Agent A", "Model 1", 103))
	}
	r := reviewRun(t, snap(), v02)
	if !reviewHas(r, "ENTRY-ID-FAR-BEFORE-COMMENT", "AA-20261120T065959Z") {
		t.Errorf("0.2: want the advisory for an ID 1h0m1s before its comment, got:\n%s", r.Text())
	}
	for _, id := range []string{"AA-20261120T070100Z", "AA-20261120T080500Z"} {
		if reviewHas(r, "ENTRY-ID-FAR-BEFORE-COMMENT", id) {
			t.Errorf("0.2: an ID within the hour (%s) must not be flagged:\n%s", id, r.Text())
		}
	}
	if r := reviewRun(t, snap(), AuditOptions{}); reviewHas(r, "ENTRY-ID-FAR-BEFORE-COMMENT", "") {
		t.Errorf("0.1: want no advisory, got:\n%s", r.Text())
	}
}
