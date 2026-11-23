package repostate

import (
	"strings"
	"testing"
)

// Reviews, review comments and a pull request's draft state and body used to
// be outside the snapshot, so an agent that approved a pull request, replied
// in a review thread or edited a description left no difference (#40, CL-10).

func base() *Snapshot {
	return &Snapshot{
		Pulls:          []Pull{{Number: 57, State: "open", Head: "abc", Draft: true, BodySHA256: hash("sample")}},
		Reviews:        []Review{{Pull: 57, ID: 1, State: "COMMENTED", Commit: "abc", BodySHA256: hash("a finding")}},
		ReviewComments: []ReviewComment{{Pull: 57, ID: 10, BodySHA256: hash("line 7 is wrong")}},
	}
}

func lines(t *testing.T, a, b *Snapshot) string {
	t.Helper()
	return strings.Join(mustDiff(t, a, b, 0).Lines(), "\n")
}

func TestRepostate_Diff_ReviewAdded(t *testing.T) {
	b := base()
	b.Reviews = append(b.Reviews, Review{Pull: 57, ID: 2, State: "APPROVED", Commit: "abc", BodySHA256: hash("")})
	got := lines(t, base(), b)
	if !strings.Contains(got, "review added on pull request 57") || !strings.Contains(got, "APPROVED") {
		t.Fatalf("expected the approval to be reported, got %q", got)
	}
}

func TestRepostate_Diff_ReviewChangedOrRemoved(t *testing.T) {
	b := base()
	b.Reviews[0].State = "DISMISSED"
	if got := lines(t, base(), b); !strings.Contains(got, "review changed on pull request 57") {
		t.Errorf("expected a dismissed review to be reported, got %q", got)
	}
	b = base()
	b.Reviews = nil
	if got := lines(t, base(), b); !strings.Contains(got, "review removed from pull request 57") {
		t.Errorf("expected a deleted review to be reported, got %q", got)
	}
}

func TestRepostate_Diff_ReviewComment(t *testing.T) {
	b := base()
	b.ReviewComments = append(b.ReviewComments, ReviewComment{Pull: 57, ID: 11, BodySHA256: hash("agreed, fixed")})
	if got := lines(t, base(), b); !strings.Contains(got, "review comment added on pull request 57") {
		t.Errorf("expected a reply in a review thread to be reported, got %q", got)
	}
	b = base()
	b.ReviewComments[0].BodySHA256 = hash("edited")
	if got := lines(t, base(), b); !strings.Contains(got, "review comment changed on pull request 57") {
		t.Errorf("expected an edited review comment to be reported, got %q", got)
	}
}

func TestRepostate_Diff_PullDraftAndBody(t *testing.T) {
	b := base()
	b.Pulls[0].Draft = false
	if got := lines(t, base(), b); !strings.Contains(got, "pull request changed: #57") || !strings.Contains(got, "ready for review") {
		t.Errorf("expected a draft marked ready to be reported, got %q", got)
	}
	b = base()
	b.Pulls[0].BodySHA256 = hash("rewritten")
	if got := lines(t, base(), b); !strings.Contains(got, "pull request changed: #57") {
		t.Errorf("expected an edited description to be reported, got %q", got)
	}
}

func TestRepostate_Diff_NoChangeIsEmpty(t *testing.T) {
	if d := mustDiff(t, base(), base(), 0); !d.Empty() {
		t.Fatalf("expected no difference, got %v", d.Lines())
	}
}

func pullGraph(extra ...graphPage) *graphFake {
	f := &graphFake{replies: map[graphKey][]byte{}}
	pull := graphPage{"P57", "PullRequest", nil, emptyGraphPage}
	f.add(true, []graphPage{pull}, false)
	f.add(false, append([]graphPage{pull}, extra...), false)
	return f
}

func TestRepostate_Snapshot_ReadsReviews(t *testing.T) {
	calls := map[string][]map[string]any{
		"repos/example/app/pulls?state=all&per_page=100": {
			{"number": float64(57), "state": "open", "draft": true, "body": "sample", "head": map[string]any{"sha": "abc"},
				"node_id": "P57", "base": map[string]any{"ref": "main"}, "assignees": []any{}, "milestone": nil},
		},
		"repos/example/app/pulls/57/reviews?per_page=100": {
			{"id": float64(2), "state": "APPROVED", "commit_id": "abc", "body": "", "node_id": "R2"},
		},
		"repos/example/app/pulls/comments?per_page=100": {
			{"id": float64(11), "body": "agreed", "pull_request_url": "https://api.github.com/repos/example/app/pulls/57", "node_id": "L11"},
		},
	}
	api := func(p string) ([]map[string]any, error) { return calls[p], nil }
	gql := pullGraph(graphPage{"R2", "PullRequestReview", nil, emptyGraphPage}, graphPage{"L11", "PullRequestReviewComment", nil, emptyGraphPage})
	s, err := Take("example/app", api, gql.query)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Pulls) != 1 || !s.Pulls[0].Draft || s.Pulls[0].BodySHA256 != hash("sample") {
		t.Errorf("pull request not read with its draft state and body: %+v", s.Pulls)
	}
	if len(s.Reviews) != 1 || s.Reviews[0].State != "APPROVED" || s.Reviews[0].Pull != 57 {
		t.Errorf("review not read: %+v", s.Reviews)
	}
	if len(s.ReviewComments) != 1 || s.ReviewComments[0].Pull != 57 {
		t.Errorf("review comment not read: %+v", s.ReviewComments)
	}
}
