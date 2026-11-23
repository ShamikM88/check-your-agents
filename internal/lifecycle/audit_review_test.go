package lifecycle

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type reviewSpec struct {
	id            int64
	at, body, url string
}

func reviewActor(p, m string) (string, string) {
	if m == "" {
		return p, p
	}
	return p + " (" + m + ")", p + ", model " + m + " (self-declared)"
}
func reviewBody(typ, id, task, heading, actor string, extra ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### %s · %s · %s\n- **Entry ID:** %s\n- **Task ID:** %s\n- **Type:** %s\n- **Actor:** %s\n",
		typ, task, heading, id, task, typ, actor)
	for _, s := range extra {
		b.WriteString(s)
		if !strings.HasSuffix(s, "\n") {
			b.WriteByte('\n')
		}
	}
	if typ == "CLAIM" {
		if !strings.Contains(b.String(), "- **Scope:**") {
			b.WriteString("- **Scope:** src/main.go\n")
		}
		if !strings.Contains(b.String(), "- **Base commit:**") {
			b.WriteString("- **Base commit:** abcdef1\n")
		}
	}
	if typ == "OUTCOME" {
		if !strings.Contains(b.String(), "- **Head commit:**") {
			b.WriteString("- **Head commit:** abcdef1\n")
		}
		if !strings.Contains(b.String(), "- **Result:**") {
			b.WriteString("- **Result:** completed\n")
		}
		if !strings.Contains(b.String(), "**Assertions**") {
			b.WriteString("\n**Assertions**\n\n1. Synthetic.\n   - **Level:** reported\n")
		}
	}
	return b.String()
}
func reviewC(id int64, at, body string) LiveComment {
	return LiveComment{ID: id, HTMLURL: fmt.Sprintf("https://github.com/example/app/issues/20#issuecomment-%d", id), Body: body, CreatedAt: at, UpdatedAt: at}
}
func reviewClaim(id, at, task, product, model, supersedes string, cid int64) LiveComment {
	h, a := reviewActor(product, model)
	extra := []string{"- **Scope:** src/main.go\n", "- **Base commit:** abcdef1\n"}
	if supersedes != "" {
		extra = append(extra, "- **Supersedes:** "+supersedes+"\n")
	}
	return reviewC(cid, at, reviewBody("CLAIM", id, task, h, a, extra...))
}
func reviewStatus(id, at, task, product, model string, cid int64) LiveComment {
	h, a := reviewActor(product, model)
	return reviewC(cid, at, reviewBody("STATUS", id, task, h, a))
}
func reviewRelease(id, at, task, product, model, cites string, cid int64) LiveComment {
	h, a := reviewActor(product, model)
	return reviewC(cid, at, reviewBody("RELEASE", id, task, h, a, "- **Cites:** "+cites+"\n"))
}
func reviewOutcome(id, at, task, product, model, cites, result string, cid int64) LiveComment {
	h, a := reviewActor(product, model)
	return reviewC(cid, at, reviewBody("OUTCOME", id, task, h, a,
		"- **Cites:** "+cites+"\n", "- **Head commit:** abcdef1\n", "- **Result:** "+result+"\n",
		"\n**Assertions**\n\n1. Synthetic.\n   - **Level:** reported\n"))
}
func reviewSnapshot(comments ...LiveComment) *LiveSnapshot {
	issueBody := "- **Stale interval:** 24 hours."
	return &LiveSnapshot{Repository: "example/app", Issue: 20, IssueBody: &issueBody,
		CapturedAt: "2026-11-20T12:00:00Z", CommentCount: len(comments), Comments: comments}
}
func reviewRun(t *testing.T, snap *LiveSnapshot, opts AuditOptions) *AuditReport {
	t.Helper()
	r, err := AuditSnapshot(snap, opts)
	if err != nil {
		t.Fatalf("AuditSnapshot: %v", err)
	}
	return r
}
func reviewHas(r *AuditReport, rule, id string) bool {
	for _, f := range r.Findings {
		if f.Rule == rule {
			if id == "" {
				return true
			}
			for _, x := range f.EntryIDs {
				if x == id {
					return true
				}
			}
		}
	}
	return false
}
func reviewFinding(r *AuditReport, rule string) (AuditFinding, bool) {
	for _, f := range r.Findings {
		if f.Rule == rule {
			return f, true
		}
	}
	return AuditFinding{}, false
}

func TestReviewCL1PX3CG1SameHolderRevisionIsAdvisoryEvenWhenTargetIsStale(t *testing.T) {
	for _, tc := range []struct{ name, firstAt, secondAt, interval string }{
		{"fresh", "2026-11-20T08:00:00Z", "2026-11-20T09:00:00Z", "24h"},
		{"stale", "2026-11-20T06:00:00Z", "2026-11-20T09:00:00Z", "1h"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := reviewClaim("AA-20261120T060000Z", tc.firstAt, "example/app#20", "ChatGPT", "GPT-6.2", "", 101)
			b := reviewClaim("BB-20261120T090000Z", tc.secondAt, "example/app#20", "ChatGPT", "GPT-6.2 Sol", "AA-20261120T060000Z", 102)
			r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{StaleInterval: tc.interval})
			if r.Blockers != 0 || !reviewHas(r, "SAME-HOLDER-REVISED-CLAIM", "BB-20261120T090000Z") ||
				reviewHas(r, "TAKEOVER-FRESH", "") || reviewHas(r, "SAME-TASK-CONFLICT", "") || reviewHas(r, "OPEN-CLAIM", "AA-20261120T060000Z") {
				t.Fatalf("same-holder revision must remain advisory and supersede the prior claim:\n%s", r.Text())
			}
		})
	}
}

func TestReviewCL3PX1StaleIntervalParsesLeadingDurationAndIgnoresFences(t *testing.T) {
	body := "- **Stale interval:** 24 hours. A claim with no entry from its holder for 24 elapsed hours is stale.\n\n" +
		"```markdown\n- **Stale interval:** 3 minutes. Example only.\n```\n"
	d, src, err := selectedStaleInterval(body, "")
	if err != nil || d != 24*time.Hour || src != "issue body" {
		t.Fatalf("got %s %q %v", d, src, err)
	}
	d, src, err = selectedStaleInterval("```md\n- **Stale interval:** 3 minutes.\n```\n", "")
	if err != nil || d != 24*time.Hour || src != "protocol default" {
		t.Fatalf("fenced value selected: %s %q %v", d, src, err)
	}
}

func TestReviewPX2CG6CommentsAreParsedIndependentlyAndMalformedCommentsAreFindings(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	b := reviewClaim("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "", 102)
	a.Body += "\n```"
	r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{})
	if !reviewHas(r, "SAME-TASK-CONFLICT", "") {
		t.Fatalf("an unclosed fence hid the next comment:\n%s", r.Text())
	}
	for _, prefix := range []string{"\n\n", "  "} {
		c := reviewClaim("CC-20261120T100000Z", "2026-11-20T10:00:00Z", "example/app#21", "Agent C", "Model 3", "", 103)
		c.Body = prefix + c.Body
		r = reviewRun(t, reviewSnapshot(c), AuditOptions{})
		if reviewHas(r, "E8", "") {
			t.Fatalf("accepted leading blank/indent lacks typed metadata:\n%s", r.Text())
		}
	}
	plain := reviewC(104, "2026-11-20T10:30:00Z", "ordinary plain-text comment")
	r = reviewRun(t, reviewSnapshot(plain, b), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") {
		t.Fatalf("plain text must be a finding not a parse error:\n%s", r.Text())
	}
	r = reviewRun(t, reviewSnapshot(plain), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") {
		t.Fatal("no-entry snapshot should still return a boundary finding")
	}
	freshA := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	two := reviewC(105, "2026-11-20T10:00:00Z", freshA.Body+"\n\n"+b.Body)
	r = reviewRun(t, reviewSnapshot(two), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") {
		t.Fatalf("two headings in one comment not reported:\n%s", r.Text())
	}
}

func TestReviewCL2PX4CG2SameProductDifferentModelClosureAdvisoryClosesForOutcomeAndRelease(t *testing.T) {
	for _, typ := range []string{"OUTCOME", "RELEASE"} {
		t.Run(typ, func(t *testing.T) {
			a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "ChatGPT", "GPT-6.2", "", 101)
			var close LiveComment
			if typ == "OUTCOME" {
				close = reviewOutcome("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "ChatGPT", "GPT-6.1", "AA-20261120T080000Z", "completed", 102)
			} else {
				close = reviewRelease("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "ChatGPT", "GPT-6.1", "AA-20261120T080000Z", 102)
			}
			r := reviewRun(t, reviewSnapshot(a, close), AuditOptions{})
			if r.Blockers != 0 || !reviewHas(r, "HOLDER-MODEL-MISMATCH", "BB-20261120T090000Z") || reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") {
				t.Fatalf("same product/different model must close with advisory:\n%s", r.Text())
			}
		})
	}
}
func TestReviewPX4SameModelVariantClosesWithoutMismatch(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "ChatGPT", "GPT-6.2", "", 101)
	o := reviewOutcome("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "ChatGPT", "GPT-6.2 Pro", "AA-20261120T080000Z", "completed", 102)
	r := reviewRun(t, reviewSnapshot(a, o), AuditOptions{})
	if r.Blockers != 0 || reviewHas(r, "HOLDER-MODEL-MISMATCH", "") || reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") {
		t.Fatalf("sameModel variant mishandled:\n%s", r.Text())
	}
}

func TestReviewPX5CG4ReleaseRequiresAndClosesOnlyCitedHolderClaims(t *testing.T) {
	t.Run("status-only citation", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
		s := reviewStatus("AA-20261120T081000Z", "2026-11-20T08:10:00Z", "example/app#20", "Agent A", "Model 1", 102)
		rx := reviewRelease("AA-20261120T082000Z", "2026-11-20T08:20:00Z", "example/app#20", "Agent A", "Model 1", "AA-20261120T081000Z", 103)
		r := reviewRun(t, reviewSnapshot(a, s, rx), AuditOptions{})
		if !reviewHas(r, "RELEASE-NO-HOLDER-CLAIM", "AA-20261120T082000Z") || !reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") {
			t.Fatalf("release without cited holder CLAIM must block and leave claim open:\n%s", r.Text())
		}
	})
	t.Run("only cited claim closes", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
		b := reviewClaim("AA-20261120T083000Z", "2026-11-20T08:30:00Z", "example/app#20", "Agent A", "Model 1", "", 102)
		rx := reviewRelease("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1", "AA-20261120T080000Z", 103)
		r := reviewRun(t, reviewSnapshot(a, b, rx), AuditOptions{})
		if reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") || !reviewHas(r, "OPEN-CLAIM", "AA-20261120T083000Z") {
			t.Fatalf("release closed more than its cited claim:\n%s", r.Text())
		}
	})
}

func TestReviewPX6AndCL4ActorFieldsUseExactPairwiseIdentity(t *testing.T) {
	t.Run("product names exact", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
		h, f := reviewActor("Agent A Desktop", "Model 1")
		o := reviewC(102, "2026-11-20T09:00:00Z", reviewBody("OUTCOME", "BB-20261120T090000Z", "example/app#20", h, f,
			"- **Cites:** AA-20261120T080000Z\n"))
		r := reviewRun(t, reviewSnapshot(a, o), AuditOptions{})
		if !reviewHas(r, "NON-HOLDER-OUTCOME", "BB-20261120T090000Z") || !reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") || reviewHas(r, "HOLDER-MODEL-MISMATCH", "") {
			t.Fatalf("a longer product prefix is not the same declared product:\n%s", r.Text())
		}
	})
	t.Run("invalid E4 actor does not create secondary lifecycle findings", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "ChatGPT", "GPT-6.2", "", 101)
		b := reviewC(102, "2026-11-20T09:00:00Z", reviewBody("CLAIM", "BB-20261120T090000Z", "example/app#20",
			"ChatGPT (GPT-6.2)", "ChatGPT model GPT-6.2 (self-declared)", "- **Supersedes:** AA-20261120T080000Z\n"))
		r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{})
		if !reviewHas(r, "E4", "BB-20261120T090000Z") || !reviewHas(r, "LIFECYCLE-SKIPPED", "BB-20261120T090000Z") || reviewHas(r, "TAKEOVER-FRESH", "") || reviewHas(r, "SAME-TASK-CONFLICT", "") {
			t.Fatalf("E4-invalid entry created derived lifecycle findings:\n%s", r.Text())
		}
	})
}

func TestReviewCL4BoundaryFailureAddsNoDerivedFindings(t *testing.T) {
	two := reviewC(101, "2026-11-20T08:00:00Z",
		reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101).Body+"\n\n"+
			reviewStatus("AA-20261120T080100Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", 101).Body)
	c := reviewClaim("CC-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent C", "Model 3", "AA-20261120T080000Z", 102)
	r := reviewRun(t, reviewSnapshot(two, c), AuditOptions{})
	if !reviewHas(r, "COMMENT-BOUNDARY", "") || reviewHas(r, "TAKEOVER-TARGET-CLOSED", "") || reviewHas(r, "TAKEOVER-FRESH", "") {
		t.Fatalf("a boundary failure added derived lifecycle findings:\n%s", r.Text())
	}
}

func TestReviewActorFieldWithParenthesisedNoteIsTheSameProduct(t *testing.T) {
	a := reviewC(101, "2026-11-20T08:00:00Z", reviewBody("CLAIM", "AA-20261120T080000Z", "example/app#20", "Agent A", "Agent A (Model 1), reviewer only"))
	o := reviewC(102, "2026-11-20T09:00:00Z", reviewBody("OUTCOME", "AA-20261120T090000Z", "example/app#20", "Agent A", "Agent A (Model 1)",
		"- **Cites:** AA-20261120T080000Z\n"))
	r := reviewRun(t, reviewSnapshot(a, o), AuditOptions{})
	if r.Blockers != 0 || strings.Join(r.ClosedClaims, ",") != "AA-20261120T080000Z" {
		t.Fatalf("the same product with a parenthesised note did not close its claim:\n%s", r.Text())
	}
}

func TestReviewPX7CL5HolderComparisonsArePairwiseNotGrouped(t *testing.T) {
	s := reviewStatus("AA-20261120T070000Z", "2026-11-20T07:00:00Z", "example/app#99", "ChatGPT", "GPT-6.2", 100)
	// PX60-26: any two open claims conflict, even for one holder. A fresh
	// Supersedes distinguishes a different holder from a same-holder revision.
	a := reviewClaim(round2FirstID, round2FirstAt, round2Task, "ChatGPT", "GPT-6.2 Sol", "", 101)
	t.Run("distinct variants with and without a bridging model", func(t *testing.T) {
		b := reviewClaim(round2OutID, round2OutAt, round2Task, "ChatGPT", "GPT-6.2 Pro", round2FirstID, 102)
		for _, snap := range []*LiveSnapshot{reviewSnapshot(s, a, b), reviewSnapshot(a, b)} {
			r := reviewRun(t, snap, AuditOptions{})
			if !reviewHas(r, "TAKEOVER-FRESH", round2FirstID) || reviewHas(r, "SAME-HOLDER-REVISED-CLAIM", round2FirstID) ||
				len(r.ClosedClaims) != 0 {
				t.Fatalf("variant models must be compared pairwise, not transitively merged:\n%s", r.Text())
			}
		}
	})
	t.Run("equivalent model control", func(t *testing.T) {
		b := reviewClaim(round2OutID, round2OutAt, round2Task, "ChatGPT", "GPT-6.2", round2FirstID, 102)
		r := reviewRun(t, reviewSnapshot(s, a, b), AuditOptions{})
		if r.Blockers != 0 || !reviewHas(r, "SAME-HOLDER-REVISED-CLAIM", round2FirstID) ||
			len(r.ClosedClaims) != 1 || r.ClosedClaims[0] != round2FirstID {
			t.Fatalf("an equivalent model must be a same-holder revision:\n%s", r.Text())
		}
	})
}

func TestReviewPX8RejectedTakeoverHasNoStateSideEffect(t *testing.T) {
	a := reviewClaim("AA-20261120T070000Z", "2026-11-20T07:00:00Z", "example/app#20", "Agent A", "Model 1", "", 100)
	b := reviewClaim("BB-20261120T073000Z", "2026-11-20T07:30:00Z", "example/app#20", "Agent B", "Model 2", "AA-20261120T070000Z", 101)
	c := reviewClaim("CC-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent C", "Model 3", "AA-20261120T070000Z", 102)
	r := reviewRun(t, reviewSnapshot(a, b, c), AuditOptions{StaleInterval: "30m"})
	if !reviewHas(r, "TAKEOVER-FRESH", "BB-20261120T073000Z") || reviewHas(r, "TAKEOVER-TARGET-CLOSED", "CC-20261120T080000Z") || reviewHas(r, "TAKEOVER-FRESH", "CC-20261120T080000Z") {
		t.Fatalf("rejected takeover mutated the target and rejected the later valid takeover:\n%s", r.Text())
	}
}

func TestReviewPX9SameHolderClaimsWithoutSupersedesConflict(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	b := reviewClaim("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1", "", 102)
	r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{})
	if !reviewHas(r, "SAME-TASK-CONFLICT", "") {
		t.Fatalf("same-holder claims without Supersedes remain two open claims:\n%s", r.Text())
	}
}

func TestReviewPX10CG5CitationsAreFilteredByTaskAndRole(t *testing.T) {
	t.Run("cross-task-only citation is not non-holder closure", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#10", "Agent A", "Model 1", "", 101)
		b := reviewClaim("BB-20261120T081000Z", "2026-11-20T08:10:00Z", "example/app#11", "Agent B", "Model 2", "", 102)
		o := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#10", "Agent A", "Model 1", "BB-20261120T081000Z", "completed", 103)
		r := reviewRun(t, reviewSnapshot(a, b, o), AuditOptions{})
		if r.Blockers != 0 || reviewHas(r, "NON-HOLDER-OUTCOME", "") || reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") ||
			strings.Join(r.ClosedClaims, ",") != "AA-20261120T080000Z" || strings.Join(r.OpenClaims, ",") != "BB-20261120T081000Z" {
			t.Fatalf("cross-task cite was misclassified, or the holder's claim was not closed:\n%s", r.Text())
		}
	})
	t.Run("handover cite to next holder is not a closure attempt", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
		o := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1", "BB-20261120T093000Z", "handed off", 102)
		b := reviewClaim("BB-20261120T093000Z", "2026-11-20T09:30:00Z", "example/app#20", "Agent B", "Model 2", "", 103)
		r := reviewRun(t, reviewSnapshot(a, o, b), AuditOptions{})
		if r.Blockers != 0 || reviewHas(r, "NON-HOLDER-OUTCOME", "") || reviewHas(r, "SAME-TASK-CONFLICT", "") ||
			strings.Join(r.ClosedClaims, ",") != "AA-20261120T080000Z" || strings.Join(r.OpenClaims, ",") != "BB-20261120T093000Z" {
			t.Fatalf("next-holder cite must be treated as handover target, not a claim to close:\n%s", r.Text())
		}
	})
}

func TestReviewPX11AsOfAppliesToClosures(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	o := reviewOutcome("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "AA-20261120T080000Z", "completed", 102)
	s := reviewSnapshot(a, o)
	r := reviewRun(t, s, AuditOptions{AsOf: "2026-11-20T08:30:00Z"})
	if r.Blockers != 0 || reviewHas(r, "NON-HOLDER-OUTCOME", "") || !reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") {
		t.Fatalf("future closure affected historical as_of:\n%s", r.Text())
	}
}

func TestReviewPX12HandoverUsesCreatedAtThenCommentID(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 100)
	o := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1",
		"AA-20261120T080000Z, BB-20261120T090000Z", "handed off", 200)
	b := reviewClaim("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "", 201)
	r := reviewRun(t, reviewSnapshot(a, o, b), AuditOptions{})
	if r.Blockers != 0 || reviewHas(r, "HANDOVER-MISSING-CLAIM", "") || reviewHas(r, "OPEN-CLAIM", "AA-20261120T080000Z") || !reviewHas(r, "OPEN-CLAIM", "BB-20261120T090000Z") {
		t.Fatalf("same-second incoming CLAIM has a later comment ID and is a valid handover:\n%s", r.Text())
	}
}

func TestReviewPX14CG7MissingIssueBodyFailsClosed(t *testing.T) {
	payload := map[string]any{"repository": "example/app", "issue": 20, "captured_at": "2026-11-20T12:00:00Z", "comment_count": 1,
		"comments": []map[string]any{{"id": 101, "html_url": "https://github.com/example/app/issues/20#issuecomment-101",
			"body":       reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101).Body,
			"created_at": "2026-11-20T08:00:00Z", "updated_at": "2026-11-20T08:00:00Z"}}}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "missing-issue-body.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := AuditFile(path, AuditOptions{}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "issue_body") {
		t.Fatalf("omitted issue_body must be incomplete, got %v", err)
	}
}

func TestReviewPX15SourceURLCannotInjectMetadataLines(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	a.HTMLURL += "\n- **Time:** 2099-01-01T00:00:00Z"
	s := reviewSnapshot(a)
	if _, err := AuditSnapshot(s, AuditOptions{}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "url") {
		t.Fatalf("bad Source URI should be rejected, got %v", err)
	}
}

func TestReviewPX15BodyTimeLineDoesNotMoveComment(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	a.Body += "- **Time:** 2099-01-01T00:00:00Z\n"
	b := reviewClaim("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "", 102)
	r := reviewRun(t, reviewSnapshot(a, b), AuditOptions{})
	if !reviewHas(r, "SAME-TASK-CONFLICT", "AA-20261120T080000Z") {
		t.Fatalf("a Time line in the body moved the comment:\n%s", r.Text())
	}
}

func TestReviewPX11HandoverClaimAfterAsOfIsNotRead(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	o := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1", "BB-20261120T093000Z", "handed off", 102)
	b := reviewClaim("BB-20261120T093000Z", "2026-11-20T09:30:00Z", "example/app#20", "Agent B", "Model 2", "", 103)
	r := reviewRun(t, reviewSnapshot(a, o, b), AuditOptions{AsOf: "2026-11-20T09:01:00Z", AllowExternalCites: true})
	if !reviewHas(r, "HANDOVER-EXTERNAL-CLAIM", "AA-20261120T090000Z") && !reviewHas(r, "HANDOVER-MISSING-CLAIM", "AA-20261120T090000Z") {
		t.Fatalf("a CLAIM posted after as_of validated the handover:\n%s", r.Text())
	}
	r = reviewRun(t, reviewSnapshot(a, o, b), AuditOptions{AsOf: "2026-11-20T09:31:00Z"})
	if r.Blockers != 0 {
		t.Fatalf("handover control after the incoming CLAIM must pass:\n%s", r.Text())
	}
}

func TestReviewDifferentProductClosureStillBlocks(t *testing.T) {
	for _, typ := range []string{"OUTCOME", "RELEASE"} {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "ChatGPT", "GPT-6.2", "", 101)
		var c LiveComment
		if typ == "OUTCOME" {
			c = reviewOutcome("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Claude Code", "GPT-6.2", "AA-20261120T080000Z", "completed", 102)
		} else {
			c = reviewRelease("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Claude Code", "GPT-6.2", "AA-20261120T080000Z", 102)
		}
		r := reviewRun(t, reviewSnapshot(a, c), AuditOptions{})
		if !reviewHas(r, "NON-HOLDER-"+typ, "BB-20261120T090000Z") || reviewHas(r, "HOLDER-MODEL-MISMATCH", "") || strings.Join(r.OpenClaims, ",") != "AA-20261120T080000Z" {
			t.Fatalf("%s by a different product must block and leave the claim open:\n%s", typ, r.Text())
		}
	}
}

func TestReviewOutcomeCitingOwnAndCompetitorClaimPasses(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	b := reviewClaim("BB-20261120T081000Z", "2026-11-20T08:10:00Z", "example/app#20", "Agent B", "Model 2", "", 102)
	for _, c := range []LiveComment{
		reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1", "AA-20261120T080000Z, BB-20261120T081000Z", "completed", 103),
		reviewRelease("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1", "AA-20261120T080000Z, BB-20261120T081000Z", 103),
	} {
		r := reviewRun(t, reviewSnapshot(a, b, c), AuditOptions{})
		if r.Blockers != 0 || strings.Join(r.ClosedClaims, ",") != "AA-20261120T080000Z" || strings.Join(r.OpenClaims, ",") != "BB-20261120T081000Z" {
			t.Fatalf("closing one's own claim while citing a competitor must pass:\n%s", r.Text())
		}
	}
}

func TestReviewPX16AllowedExternalReferencesAreAdvisories(t *testing.T) {
	t.Run("supersedes", func(t *testing.T) {
		a := reviewClaim("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "AA-20261119T080000Z", 102)
		r := reviewRun(t, reviewSnapshot(a), AuditOptions{AllowExternalCites: true})
		if r.Blockers != 0 || !reviewHas(r, "EXTERNAL-SUPERSEDES", "BB-20261120T090000Z") {
			t.Fatalf("external Supersedes should be advisory when allowed:\n%s", r.Text())
		}
	})
	t.Run("handover", func(t *testing.T) {
		a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
		o := reviewOutcome("AA-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent A", "Model 1",
			"AA-20261120T080000Z, BB-20261120T093000Z", "handed off", 102)
		r := reviewRun(t, reviewSnapshot(a, o), AuditOptions{AllowExternalCites: true})
		if r.Blockers != 0 || !reviewHas(r, "HANDOVER-EXTERNAL-CLAIM", "AA-20261120T090000Z") {
			t.Fatalf("external handover must be visible as advisory:\n%s", r.Text())
		}
	})
}

func TestReviewPX17ExistingExportFilePermissionsAreRestricted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are unavailable on Windows")
	}
	_, dir := buildReviewFakeGH(t)
	pages := "[" + fakeReviewCommentJSON(101) + "]\n"
	configureReviewFakeGH(t, dir, `{"number":20,"body":"Opening post","comments":1}`, pages, false, "")
	path := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExportViaGh("example/app", 20, path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("existing file mode=%04o, want 0600", info.Mode().Perm())
	}
}

func TestReviewPX18FindingsPreserveSourceTargetAndActorEvidence(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	o := reviewOutcome("ZZ-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "AA-20261120T080000Z", "completed", 102)
	r := reviewRun(t, reviewSnapshot(a, o), AuditOptions{})
	f, ok := reviewFinding(r, "NON-HOLDER-OUTCOME")
	if !ok {
		t.Fatalf("missing blocker:\n%s", r.Text())
	}
	if len(f.EntryIDs) != 2 || f.EntryIDs[0] != "ZZ-20261120T090000Z" || f.EntryIDs[1] != "AA-20261120T080000Z" {
		t.Fatalf("source/target order lost: %#v", f.EntryIDs)
	}
	if !strings.Contains(f.Reason, "Agent B, model Model 2") || !strings.Contains(f.Reason, "Agent A, model Model 1") {
		t.Fatalf("reason must show both Actor fields: %s", f.Reason)
	}
}

func TestReviewFindingsStableWhenSnapshotArrayIsReordered(t *testing.T) {
	a := reviewClaim("AA-20261120T080000Z", "2026-11-20T08:00:00Z", "example/app#20", "Agent A", "Model 1", "", 101)
	b := reviewClaim("BB-20261120T090000Z", "2026-11-20T09:00:00Z", "example/app#20", "Agent B", "Model 2", "", 102)
	one := reviewRun(t, reviewSnapshot(a, b), AuditOptions{})
	two := reviewRun(t, reviewSnapshot(b, a), AuditOptions{})
	if one.Text() != two.Text() {
		t.Fatalf("output depends on JSON comment order:\n%s\n---\n%s", one.Text(), two.Text())
	}
}

func buildReviewFakeGH(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	bin := "gh"
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	path := filepath.Join(dir, bin)
	src := `package main
import("fmt";"os";"strings")
func main(){args:=strings.Join(os.Args[1:]," "); if os.Getenv("FAKE_GH_FAIL")=="1" {fmt.Fprintln(os.Stderr,os.Getenv("FAKE_GH_STDERR"));os.Exit(1)}
comments:=strings.Contains(args,"/comments?")
if comments&&!strings.HasPrefix(args,"api --paginate "){fmt.Fprintln(os.Stderr,"unexpected gh arguments: "+args);os.Exit(2)}
if comments&&os.Getenv("FAKE_GH_COMMENTS_STDERR")!=""{fmt.Fprintln(os.Stderr,os.Getenv("FAKE_GH_COMMENTS_STDERR"));os.Exit(1)}
f:=os.Getenv("FAKE_GH_ISSUE");if comments{f=os.Getenv("FAKE_GH_PAGES")};b,e:=os.ReadFile(f);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(2)};_,_=os.Stdout.Write(b)}
`
	source := filepath.Join(dir, "main.go")
	if err := os.WriteFile(source, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", path, source)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fake gh: %v\n%s", err, out)
	}
	return path, dir
}
func configureReviewFakeGH(t *testing.T, dir, issue, pages string, fail bool, stderr string) {
	t.Helper()
	ip := filepath.Join(dir, "issue.json")
	pp := filepath.Join(dir, "pages.json")
	if err := os.WriteFile(ip, []byte(issue), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pp, []byte(pages), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GH_ISSUE", ip)
	t.Setenv("FAKE_GH_PAGES", pp)
	if fail {
		t.Setenv("FAKE_GH_FAIL", "1")
		t.Setenv("FAKE_GH_STDERR", stderr)
	} else {
		t.Setenv("FAKE_GH_FAIL", "0")
	}
}
func fakeReviewCommentJSON(id int64) string {
	return fmt.Sprintf(`{"id":%d,"html_url":"https://github.com/example/app/issues/20#issuecomment-%d","body":"synthetic","created_at":"2026-11-20T08:00:00Z","updated_at":"2026-11-20T08:00:00Z"}`, id, id)
}

func TestReviewCG3PX13ExporterDecodesSeparatePageArrays(t *testing.T) {
	_, dir := buildReviewFakeGH(t)
	pages := "[" + fakeReviewCommentJSON(101) + "]\n[" + fakeReviewCommentJSON(102) + "]\n"
	configureReviewFakeGH(t, dir, `{"number":20,"body":"Opening post","comments":2}`, pages, false, "")
	path := filepath.Join(dir, "snapshot.json")
	if err := ExportViaGh("example/app", 20, path); err != nil {
		t.Fatalf("separate page arrays should decode: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var snap LiveSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.CommentCount != 2 || len(snap.Comments) != 2 || snap.Comments[0].ID != 101 || snap.Comments[1].ID != 102 {
		t.Fatalf("page arrays not flattened: %#v", snap)
	}
}

func TestReviewExporterRejectsZeroAndDuplicateCommentsAndPreservesStderr(t *testing.T) {
	t.Run("zero comments", func(t *testing.T) {
		_, dir := buildReviewFakeGH(t)
		configureReviewFakeGH(t, dir, `{"number":20,"body":"Opening post","comments":0}`, "[]\n", false, "")
		path := filepath.Join(dir, "zero.json")
		if err := ExportViaGh("example/app", 20, path); err == nil {
			t.Fatal("zero comments must be rejected")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("invalid snapshot was written, stat error=%v", err)
		}
	})
	t.Run("duplicate IDs", func(t *testing.T) {
		_, dir := buildReviewFakeGH(t)
		pages := "[" + fakeReviewCommentJSON(101) + "," + fakeReviewCommentJSON(101) + "]\n"
		configureReviewFakeGH(t, dir, `{"number":20,"body":"Opening post","comments":2}`, pages, false, "")
		path := filepath.Join(dir, "duplicate.json")
		if err := ExportViaGh("example/app", 20, path); err == nil {
			t.Fatal("duplicate comment IDs must be rejected")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("invalid snapshot was written, stat error=%v", err)
		}
	})
	t.Run("stderr", func(t *testing.T) {
		_, dir := buildReviewFakeGH(t)
		configureReviewFakeGH(t, dir, "", "", true, "synthetic gh API error")
		err := ExportViaGh("example/app", 20, filepath.Join(dir, "out.json"))
		if err == nil || !strings.Contains(err.Error(), "synthetic gh API error") {
			t.Fatalf("gh stderr lost: %v", err)
		}
	})
}
