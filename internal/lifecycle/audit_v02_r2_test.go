package lifecycle

import (
	"strings"
	"testing"
)

// Round 2 of the review of #72 (Perplexity), audit side.

// PX72-9: a DECISION close posted before the claim does not close it.
func TestV02AuditCloseBeforeTheClaim(t *testing.T) {
	r := reviewRun(t, reviewSnapshot(
		v02Decision("PM-20261120T070000Z", "2026-11-20T07:00:00Z", "AA-20261120T080000Z", "close", 100),
		reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101)), v02)
	if len(r.OpenClaims) != 1 || !reviewHas(r, "DECISION-CLOSE-NO-OPEN-CLAIM", "PM-20261120T070000Z") {
		t.Errorf("want the claim open and the advisory, got:\n%s", r.Text())
	}
}

// PX72-13: an Entry ID after its comment is not also far before it, and a
// suffixed ID far before its comment is reported.
func TestV02AuditFarBeforeEdges(t *testing.T) {
	r := reviewRun(t, reviewSnapshot(
		reviewClaim("AA-20261120T090000Z", "2026-11-20T08:00:00Z", v02Task, "Agent A", "Model 1", "", 101),
		reviewStatus("AA-20261120T060000Z-2", "2026-11-20T08:30:00Z", v02Task, "Agent A", "Model 1", 102)), v02)
	if reviewHas(r, "ENTRY-ID-FAR-BEFORE-COMMENT", "AA-20261120T090000Z") || !reviewHas(r, "ENTRY-ID-AFTER-COMMENT", "AA-20261120T090000Z") {
		t.Errorf("an ID after its comment: want only ENTRY-ID-AFTER-COMMENT, got:\n%s", r.Text())
	}
	if !reviewHas(r, "ENTRY-ID-FAR-BEFORE-COMMENT", "AA-20261120T060000Z-2") {
		t.Errorf("a suffixed ID far before its comment: want the advisory, got:\n%s", r.Text())
	}
}

// The clock (the maintainer's decision of 2026-11-26 on PX72-8): in the audit
// a duration counts from the comment's time, not the earlier Entry ID.
func TestV02AuditCheckInByCountsFromTheComment(t *testing.T) {
	r := reviewRun(t, reviewSnapshot(
		v02ClaimWith("AA-20261120T060000Z", "2026-11-20T09:00:00Z", "Agent A", "Model 1", "- **Check in by:** 2 hours", 101)),
		AuditOptions{Protocol: "0.2", AsOf: "2026-11-20T10:00:00Z"})
	if reason := openClaimReason(r, "AA-20261120T060000Z"); !strings.HasPrefix(reason, "claim remains fresh") || !strings.Contains(reason, "2026-11-20T11:00:00Z") {
		t.Errorf("want fresh until 11:00, got %q:\n%s", reason, r.Text())
	}
}
