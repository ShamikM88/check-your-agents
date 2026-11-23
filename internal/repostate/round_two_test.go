package repostate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Review round 2 on PR #59. Synthetic data only.

const (
	fakeGhStall    = "CYA_REPOSTATE_TEST_STALL"
	fakeGhStallFor = 30 * time.Second
)

func roundTwoIssue(n int) Issue {
	return Issue{Number: n, State: "open", Title: "Ledger", Labels: []string{}, BodySHA256: "aa",
		Assignments: Assignments{AssigneeIDs: []int64{}}}
}

func roundTwoSnapshot(issues []Issue, comments []Comment) *Snapshot {
	return &Snapshot{
		FormatVersion: currentFormat, Issues: issues, Comments: comments,
		Pulls: []Pull{{Number: 57, State: "open", Head: "abc", BaseRef: "main", Title: "Change",
			Labels: []string{}, RequestedReviewers: []string{}, BodySHA256: "bb",
			Assignments: Assignments{AssigneeIDs: []int64{}}}},
		ReviewThreads: []ReviewThread{}, Reactions: []Reaction{},
	}
}

// PX59-9: a number that was an issue before but is gone after exempts
// nothing and keeps the full diff; a pull request number or a number that
// was never an issue stays a usage error.
func TestRoundTwo_AllowanceForRemovedIssue(t *testing.T) {
	before := roundTwoSnapshot([]Issue{roundTwoIssue(1), roundTwoIssue(8)}, []Comment{})
	after := roundTwoSnapshot([]Issue{roundTwoIssue(1)}, []Comment{{Issue: 8, ID: 23, BodySHA256: "cc"}})

	d, err := Diff(before, after, 8)
	if err != nil {
		t.Fatalf("removed issue 8: want the full diff, got error %v", err)
	}
	lines := strings.Join(d.Lines(), "\n")
	for _, want := range []string{"issue removed: #8 Ledger (open)", "comment added on issue 8 (id 23)"} {
		if !strings.Contains(lines, want) {
			t.Errorf("want %q in the diff (nothing exempted), got:\n%s", want, lines)
		}
	}

	for _, tc := range []struct {
		name  string
		allow int
	}{{"pull request", 57}, {"never an issue", 99}} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := Diff(before, after, tc.allow)
			if d != nil || err == nil || !strings.Contains(err.Error(), "not an issue") {
				t.Fatalf("want a usage error and no report, got %+v, %v", d, err)
			}
		})
	}

	// A number that was a pull request before is not an issue that went away.
	t.Run("pull request before", func(t *testing.T) {
		gone := roundTwoSnapshot([]Issue{roundTwoIssue(1)}, []Comment{})
		gone.Pulls = []Pull{}
		d, err := Diff(before, gone, 57)
		if d != nil || err == nil || !strings.Contains(err.Error(), "not an issue") {
			t.Fatalf("want a usage error and no report, got %+v, %v", d, err)
		}
	})
}

const roundTwoV2 = `{"format_version":2,` +
	`"issues":[{"number":8,"state":"open","title":"Ledger","labels":[],"body_sha256":"aa","assignee_ids":[],"milestone_number":null%s}],` +
	`"comments":[{"issue":8,"id":23,"body_sha256":"cc"%s}],"labels":[],"branches":[],` +
	`"pulls":[{"number":57,"state":"open","head":"abc","base_ref":"main","draft":true,"body_sha256":"bb","title":"Change",` +
	`"labels":[],"requested_reviewers":[],"auto_merge":false,"assignee_ids":[],"milestone_number":null%s}],` +
	`"reviews":[],"review_comments":[],` +
	`"review_threads":[{"pull":57,"id":"T1","resolved":true%s}],` +
	`"reactions":[{"target_kind":"issue","number":8,"target_id":8,"id":"R1","content":"THUMBS_UP"%s}]%s}`

func roundTwoFile(t *testing.T, issue, comment, pull, thread, reaction, top string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "snapshot.json")
	body := fmt.Sprintf(roundTwoV2, issue, comment, pull, thread, reaction, top)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// PX59-10: a v2 file that repeats any audited member name is rejected, with
// member names matched the way encoding/json matches them (letter case
// folded), not only format_version.
func TestRoundTwo_RepeatedMembers(t *testing.T) {
	if _, err := LoadSnapshot(roundTwoFile(t, "", "", "", "", "", "")); err != nil {
		t.Fatalf("the unshadowed file must load: %v", err)
	}
	// The decoder maps "ſtate" (U+017F, long s) to the State field, so it
	// shadows "state" exactly as a repeated "state" would.
	var probe Issue
	if err := json.Unmarshal([]byte(`{"state":"open","ſtate":"closed"}`), &probe); err != nil || probe.State != "closed" {
		t.Fatalf("precondition: decoder folding changed: %+v, %v", probe, err)
	}
	for _, tc := range []struct {
		name                                        string
		issue, comment, pull, thread, reaction, top string
	}{
		{name: "shadowed list", top: `,"review_threads":[]`},
		{name: "shadowed list, other case", top: `,"Reactions":[]`},
		{name: "shadowed issue field", issue: `,"state":"closed"`},
		{name: "shadowed issue field, folded", issue: `,"ſtate":"closed"`},
		{name: "shadowed issue assignment", issue: `,"Assignee_IDs":[5]`},
		{name: "shadowed comment field", comment: `,"body_sha256":"dd"`},
		{name: "shadowed pull field", pull: `,"BASE_REF":"release"`},
		{name: "shadowed thread field", thread: `,"resolved":false`},
		{name: "shadowed reaction field", reaction: `,"content":"HEART"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := LoadSnapshot(roundTwoFile(t, tc.issue, tc.comment, tc.pull, tc.thread, tc.reaction, tc.top))
			if s != nil || err == nil || !strings.Contains(err.Error(), "repeated member") {
				t.Fatalf("want a repeated-member error and no snapshot, got %+v, %v", s, err)
			}
		})
	}
}

// PX59-6, the deadline part: a stalled gh, REST or GraphQL, fails the
// snapshot with a deadline error instead of hanging.
func TestRoundTwo_GhDeadline(t *testing.T) {
	// Each fake gh is a fresh process, which can take over a second to start
	// on a loaded Windows runner. The GraphQL case comes after several REST
	// calls, so its limit is wider, to make sure it reaches the GraphQL call;
	// both limits stay well inside the stall (PX59-13). The error names the call.
	for _, tc := range []struct {
		stall, call string
		limit       time.Duration
	}{
		{"rest", "gh api repos/example/app/issues?", 5 * time.Second},
		{"graphql", "gh api graphql", 15 * time.Second},
	} {
		t.Run(tc.stall, func(t *testing.T) {
			useFakeGh(t, rawREST(`[{"number":8,"node_id":"I8","assignees":[],"milestone":null}]`, `[]`))
			t.Setenv(fakeGhStall, tc.stall)
			start := time.Now()
			s, err := SnapshotViaGhWithin(fixtureRepo, tc.limit)
			if took := time.Since(start); s != nil || !errors.Is(err, context.DeadlineExceeded) ||
				!strings.Contains(err.Error(), tc.call) || took > fakeGhStallFor*2/3 {
				t.Fatalf("want a deadline error from %q well before the stall ends; got %+v, %v after %s", tc.call, s, err, took)
			}
		})
	}
}
