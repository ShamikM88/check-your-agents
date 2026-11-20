package repostate

import (
	"strings"
	"testing"
)

// PX47-1: a pull request's title, labels, requested reviewers and
// auto-merge are part of the snapshot, so an agent that changes one of
// them leaves a difference.
func TestRepostate_Snapshot_ReadsPullTitleLabelsReviewersAutoMerge(t *testing.T) {
	calls := map[string][]map[string]any{
		"repos/example/app/pulls?state=all&per_page=100": {
			{
				"number": float64(57), "state": "open", "draft": true, "body": "sample", "title": "Fix the parser",
				"node_id": "P57", "base": map[string]any{"ref": "main"}, "assignees": []any{}, "milestone": nil,
				"head":                map[string]any{"sha": "abc"},
				"labels":              []any{map[string]any{"name": "fix"}, map[string]any{"name": "docs"}},
				"requested_reviewers": []any{map[string]any{"login": "reviewer-b"}},
				"requested_teams":     []any{map[string]any{"slug": "maintainers"}},
				"auto_merge":          map[string]any{"merge_method": "squash"},
			},
		},
	}
	api := func(p string) ([]map[string]any, error) { return calls[p], nil }
	s, err := Take("example/app", api, pullGraph().query)
	if err != nil {
		t.Fatal(err)
	}
	p := s.Pulls[0]
	if p.Title != "Fix the parser" || strings.Join(p.Labels, ",") != "docs,fix" ||
		strings.Join(p.RequestedReviewers, ",") != "reviewer-b,team:maintainers" || !p.AutoMerge {
		t.Fatalf("pull request fields not read: %+v", p)
	}
}

func TestRepostate_Diff_PullTitleLabelsReviewersAutoMerge(t *testing.T) {
	cases := map[string]func(p *Pull){
		"title":      func(p *Pull) { p.Title = "Something else" },
		"labels":     func(p *Pull) { p.Labels = []string{"approved"} },
		"reviewers":  func(p *Pull) { p.RequestedReviewers = []string{"reviewer-c"} },
		"auto-merge": func(p *Pull) { p.AutoMerge = true },
	}
	for what, change := range cases {
		b := base()
		change(&b.Pulls[0])
		got := lines(t, base(), b)
		if !strings.Contains(got, "pull request changed: #57") || !strings.Contains(got, what) {
			t.Errorf("%s: expected a change naming %q, got %q", what, what, got)
		}
	}
}

// PX47-3: a changed pull request says what changed, so an edited
// description does not read the same as the pull request before it.
func TestRepostate_Diff_PullSaysWhatChanged(t *testing.T) {
	b := base()
	b.Pulls[0].BodySHA256 = hash("rewritten")
	if got := lines(t, base(), b); !strings.Contains(got, "description edited") {
		t.Errorf("expected the edited description to be named, got %q", got)
	}
	b = base()
	b.Pulls[0].Head = "def"
	if got := lines(t, base(), b); !strings.Contains(got, "head abc -> def") {
		t.Errorf("expected the new head to be named, got %q", got)
	}
}

// PX47-2: the review fields and the sort each have a test of their own.
func TestRepostate_Diff_ReviewBodyAndCommit(t *testing.T) {
	b := base()
	b.Reviews[0].BodySHA256 = hash("edited finding")
	if got := lines(t, base(), b); !strings.Contains(got, "review changed on pull request 57") {
		t.Errorf("expected an edited review body to be reported, got %q", got)
	}
	b = base()
	b.Reviews[0].Commit = "def"
	if got := lines(t, base(), b); !strings.Contains(got, "review changed on pull request 57") {
		t.Errorf("expected a review on a new commit to be reported, got %q", got)
	}
}

func TestRepostate_Diff_ReviewCommentRemoved(t *testing.T) {
	b := base()
	b.ReviewComments = nil
	if got := lines(t, base(), b); !strings.Contains(got, "review comment removed from pull request 57") {
		t.Errorf("expected a deleted review comment to be reported, got %q", got)
	}
}

func TestRepostate_SortSnapshot_ReviewsAndComments(t *testing.T) {
	s := &Snapshot{
		Reviews:        []Review{{ID: 3}, {ID: 1}, {ID: 2}},
		ReviewComments: []ReviewComment{{ID: 30}, {ID: 10}, {ID: 20}},
	}
	SortSnapshot(s)
	if s.Reviews[0].ID != 1 || s.Reviews[2].ID != 3 || s.ReviewComments[0].ID != 10 || s.ReviewComments[2].ID != 30 {
		t.Fatalf("reviews and review comments not sorted by ID: %+v %+v", s.Reviews, s.ReviewComments)
	}
}

// PX47-7: the change names point the right way, and requested reviewers
// are sorted across logins and teams.
func TestRepostate_Diff_PullChangesBothWays(t *testing.T) {
	ready := base()
	ready.Pulls[0].Draft = false
	if got := lines(t, ready, base()); !strings.Contains(got, "converted to draft") {
		t.Errorf("expected a ready pull request turned back into a draft, got %q", got)
	}
	on := base()
	on.Pulls[0].AutoMerge = true
	if got := lines(t, on, base()); !strings.Contains(got, "auto-merge turned off") {
		t.Errorf("expected auto-merge turned off, got %q", got)
	}
}

func TestRepostate_Snapshot_SortsReviewersAcrossLoginsAndTeams(t *testing.T) {
	calls := map[string][]map[string]any{
		"repos/example/app/pulls?state=all&per_page=100": {{
			"number": float64(57), "state": "open", "head": map[string]any{"sha": "abc"},
			"node_id": "P57", "base": map[string]any{"ref": "main"}, "assignees": []any{}, "milestone": nil,
			"requested_reviewers": []any{map[string]any{"login": "zed"}},
			"requested_teams":     []any{map[string]any{"slug": "alpha"}},
		}},
	}
	s, err := Take("example/app", func(p string) ([]map[string]any, error) { return calls[p], nil }, pullGraph().query)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(s.Pulls[0].RequestedReviewers, ","); got != "team:alpha,zed" {
		t.Errorf("expected the reviewers sorted as one list, got %q", got)
	}
}
