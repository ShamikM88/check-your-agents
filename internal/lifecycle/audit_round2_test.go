package lifecycle

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	round2Task    = "example/app#20"
	round2FirstID = "AA-20261120T080000Z"
	round2NextID  = "BB-20261120T083000Z"
	round2OutID   = "AA-20261120T090000Z"
	round2FirstAt = "2026-11-20T08:00:00Z"
	round2NextAt  = "2026-11-20T08:30:00Z"
	round2OutAt   = "2026-11-20T09:00:00Z"
)

func TestRound2CG9PX21HandoverNeedsOutgoingHolder(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	closed := reviewOutcome("AA-20261120T081500Z", "2026-11-20T08:15:00Z", round2Task, "Agent A", "Model 1", round2FirstID, "completed", 102)
	for _, order := range []struct{ name, at string }{
		{"claim first", round2NextAt}, {"outcome first", "2026-11-20T09:30:00Z"},
	} {
		for _, old := range []bool{false, true} {
			name := order.name + "/never held"
			if old {
				name = order.name + "/previous claim closed"
			}
			t.Run(name, func(t *testing.T) {
				b := reviewClaim(round2NextID, order.at, round2Task, "Agent B", "Model 2", "", 103)
				cites := round2NextID
				var comments []LiveComment
				if old {
					comments = append(comments, a, closed)
					cites = round2FirstID + ", " + cites
				}
				out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 1", cites, "handed off", 104)
				r := reviewRun(t, reviewSnapshot(append(comments, b, out)...), AuditOptions{})
				if !reviewHas(r, "NON-HOLDER-OUTCOME", round2OutID) && !reviewHas(r, "HANDOVER-MISSING-CLAIM", round2OutID) {
					t.Errorf("handover with no outgoing holder must block:\n%s", r.Text())
				}
				if !slices.Equal(r.OpenClaims, []string{round2NextID}) {
					t.Errorf("prospective successor must remain open:\n%s", r.Text())
				}
			})
		}
	}
}

func TestRound2PX22HandoverAssignsRolesBeforeClosing(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	for _, order := range []struct{ name, at string }{
		{"claim first", round2NextAt}, {"outcome first", "2026-11-20T09:30:00Z"},
	} {
		t.Run(order.name, func(t *testing.T) {
			b := reviewClaim(round2NextID, order.at, round2Task, "Agent A", "Model 2", "", 102)
			// Citation order isn't posting order and must not select the outgoing claim.
			out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 3", round2NextID+", "+round2FirstID, "handed off", 103)
			r := reviewRun(t, reviewSnapshot(b, out, a), AuditOptions{})
			if r.Blockers != 0 || !slices.Equal(r.ClosedClaims, []string{round2FirstID}) ||
				!slices.Equal(r.OpenClaims, []string{round2NextID}) || !reviewHas(r, "HOLDER-MODEL-MISMATCH", round2FirstID) ||
				reviewHas(r, "HOLDER-MODEL-MISMATCH", round2NextID) {
				t.Errorf("only the outgoing holder's claim should close:\n%s", r.Text())
			}
		})
	}
}

func TestRound2PX19FencedEntriesAreNotPosted(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent B", "Model 2", "", 102)
	for _, tc := range []struct{ name, open, close string }{
		{"closed", "~~~markdown", "~~~\n"}, {"unclosed", "```markdown", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			quoted := a
			quoted.Body += "\n" + tc.open + "\n" + b.Body + tc.close
			r := reviewRun(t, reviewSnapshot(quoted), AuditOptions{})
			if r.Blockers != 0 || !slices.Equal(r.OpenClaims, []string{round2FirstID}) {
				t.Errorf("a fenced example must not own work or alter the comment boundary:\n%s", r.Text())
			}
			// A subsequent real entry with the quoted ID is unique and closes via a
			// real cross-comment citation; a quote cannot satisfy a citation alone.
			out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent B", "Model 2", round2NextID, "completed", 103)
			r = reviewRun(t, reviewSnapshot(quoted, out), AuditOptions{})
			if !reviewHas(r, "E9", round2OutID) || len(r.ClosedClaims) != 0 || !slices.Equal(r.OpenClaims, []string{round2FirstID}) {
				t.Errorf("E9 and ownership must both ignore the quoted ID:\n%s", r.Text())
			}
			r = reviewRun(t, reviewSnapshot(quoted, b, out), AuditOptions{})
			if r.Blockers != 0 || !slices.Equal(r.ClosedClaims, []string{round2NextID}) {
				t.Errorf("an actual posting of the quoted ID must remain unique:\n%s", r.Text())
			}
		})
	}
}

func TestRound2PX20PaddedCreatedAtRejectedBeforeAsOf(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2OutAt, round2Task, "Agent B", "Model 2", "", 102)
	opt := AuditOptions{AsOf: round2NextAt}
	r := reviewRun(t, reviewSnapshot(a, b), opt)
	if !slices.Equal(r.OpenClaims, []string{round2FirstID}) {
		t.Fatalf("canonical future timestamp must be excluded:\n%s", r.Text())
	}
	b.CreatedAt = " " + b.CreatedAt + " "
	r, err := AuditSnapshot(reviewSnapshot(a, b), opt)
	if err == nil || !strings.Contains(err.Error(), "created_at") || r != nil {
		t.Fatalf("padded created_at must be rejected at ingress: report=%+v, err=%v", r, err)
	}
}

func TestRound2PX25OnlyTopLevelStaleIntervalCounts(t *testing.T) {
	for _, tc := range []struct{ name, opening, source string }{
		{"nested only", "- Examples:\n  - **Stale interval:** 1 hour.", "protocol default"},
		{"capitalized unit", "- **Stale interval:** 24 Hours. Explanation.", "issue body"},
		{"real and nested", "- **Stale interval:** 24 hours.\n- Examples:\n  - **Stale interval:** 1 hour.", "issue body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := reviewSnapshot(reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101))
			s.IssueBody = &tc.opening
			r := reviewRun(t, s, AuditOptions{})
			if r.StaleInterval != "24h" || r.IntervalSource != tc.source {
				t.Errorf("got %s (%s), want 24h (%s)", r.StaleInterval, r.IntervalSource, tc.source)
			}
		})
	}
}

func TestRound2PX28MalformedReferenceDoesNotDriveOwnership(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	t.Run("backticked Supersedes", func(t *testing.T) {
		b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent A", "Model 1", "`"+round2FirstID+"`", 102)
		r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{AllowExternalCites: true})
		if !reviewHas(r, "E9", round2NextID) || reviewHas(r, "EXTERNAL-SUPERSEDES", round2NextID) ||
			len(r.ClosedClaims) != 0 || !slices.Equal(r.OpenClaims, []string{round2FirstID, round2NextID}) {
			t.Errorf("malformed Supersedes must not close the original claim:\n%s", r.Text())
		}
	})
	t.Run("mixed valid and malformed Supersedes", func(t *testing.T) {
		b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent A", "Model 1", "not-an-entry-id; "+round2FirstID, 102)
		r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{})
		if !reviewHas(r, "E9", round2NextID) || !slices.Equal(r.ClosedClaims, []string{round2FirstID}) {
			t.Errorf("a malformed token must not suppress an independently valid reference:\n%s", r.Text())
		}
	})
	t.Run("malformed handover Cites is not external", func(t *testing.T) {
		out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 1", "not-an-entry-id", "handed off", 103)
		r := reviewRun(t, reviewSnapshot(a, out), AuditOptions{AllowExternalCites: true})
		if !reviewHas(r, "E9", round2OutID) || !reviewHas(r, "HANDOVER-MISSING-CLAIM", round2OutID) ||
			reviewHas(r, "HANDOVER-EXTERNAL-CLAIM", round2OutID) {
			t.Errorf("malformed Cites must not count as an external handover:\n%s", r.Text())
		}
	})
}

func TestRound2CG8FallbackStillClosesOwnClaimsWithWrongHolderCite(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent B", "Model 2", "", 102)
	out := reviewOutcome(round2OutID, round2OutAt, round2Task, "Agent A", "Model 1", round2NextID, "completed", 103)
	r := reviewRun(t, reviewSnapshot(a, b, out), AuditOptions{})
	if !reviewHas(r, "NON-HOLDER-OUTCOME", round2OutID) || !slices.Equal(r.ClosedClaims, []string{round2FirstID}) ||
		!slices.Equal(r.OpenClaims, []string{round2NextID}) {
		t.Errorf("keep the citation blocker and close only A's claim by fallback:\n%s", r.Text())
	}
}

func TestRound2PX23AsOfOverridesMalformedCapturedAt(t *testing.T) {
	s := reviewSnapshot(reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101))
	for _, capture := range []string{"", "not-a-time"} {
		s.CapturedAt = capture
		r := reviewRun(t, s, AuditOptions{AsOf: round2OutAt})
		if r.AsOf != round2OutAt || !slices.Equal(r.OpenClaims, []string{round2FirstID}) {
			t.Errorf("valid override not used for captured_at %q:\n%s", capture, r.Text())
		}
		if _, err := AuditSnapshot(s, AuditOptions{}); err == nil {
			t.Errorf("captured_at %q without an override must be rejected", capture)
		}
	}
}

func TestRound2PX24MalformedCommentReportsBothSkippedClaims(t *testing.T) {
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	b := reviewClaim(round2NextID, round2NextAt, round2Task, "Agent B", "Model 2", "", 102)
	a.Body += "\n" + b.Body
	r := reviewRun(t, reviewSnapshot(a), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") || !reviewHas(r, "LIFECYCLE-SKIPPED", round2FirstID) ||
		!reviewHas(r, "LIFECYCLE-SKIPPED", round2NextID) || len(r.OpenClaims)+len(r.ClosedClaims) != 0 {
		t.Errorf("both claims in a malformed comment must be skipped and reported:\n%s", r.Text())
	}
}

func TestRound2PX29FakeGHRejectsMissingPagination(t *testing.T) {
	gh, dir := buildReviewFakeGH(t)
	configureReviewFakeGH(t, dir, `{"number":20,"body":"Opening post","comments":1}`, "["+fakeReviewCommentJSON(101)+"]", false, "")
	output, err := exec.Command(gh, "api", "repos/example/app/issues/20/comments?per_page=100").CombinedOutput()
	if err == nil || !strings.Contains(string(output), "unexpected gh arguments") {
		t.Errorf("fake gh accepted a comments invocation without --paginate: error=%v, output=%s", err, output)
	}
}

func TestRound2PX29ExporterPreservesCommentsRequestStderr(t *testing.T) {
	_, dir := buildReviewFakeGH(t)
	configureReviewFakeGH(t, dir, `{"number":20,"body":"Opening post","comments":1}`, "["+fakeReviewCommentJSON(101)+"]", false, "")
	t.Setenv("FAKE_GH_COMMENTS_STDERR", "synthetic comments request failed")
	path := filepath.Join(dir, "snapshot.json")
	err := ExportViaGh("example/app", 20, path)
	if err == nil || !strings.Contains(err.Error(), "read all issue comments") ||
		!strings.Contains(err.Error(), "synthetic comments request failed") {
		t.Errorf("expected stderr from the comments request, got %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("failed comments request must not write a file, stat error=%v", err)
	}
}
