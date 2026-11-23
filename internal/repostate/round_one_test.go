package repostate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const fakeGhPages = "CYA_REPOSTATE_TEST_REST_PAGES"

// Run this test binary as a synthetic gh executable, so the test covers the
// same command invocation and raw page decoder on Unix and Windows.
func TestMain(m *testing.M) {
	// A stalled gh (PX59-6): the named kind of call ("rest" or "graphql")
	// answers nothing for far longer than any test's deadline.
	if stall := os.Getenv(fakeGhStall); stall != "" && len(os.Args) > 2 &&
		(stall == "graphql") == (os.Args[2] == "graphql") {
		time.Sleep(fakeGhStallFor)
		fmt.Fprintln(os.Stderr, "synthetic gh stalled")
		os.Exit(3)
	}
	if path := os.Getenv(fakeGhPages); path != "" {
		raw, err := os.ReadFile(path)
		var pages map[string]string
		if err != nil || json.Unmarshal(raw, &pages) != nil || len(os.Args) != 4 ||
			os.Args[1] != "api" || os.Args[2] != "--paginate" {
			fmt.Fprintln(os.Stderr, "invalid synthetic gh invocation")
			os.Exit(2)
		}
		if body, ok := pages[os.Args[3]]; ok {
			fmt.Print(body)
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, "unexpected REST endpoint", os.Args[3])
		os.Exit(2)
	}
	os.Exit(m.Run())
}

func useFakeGh(t *testing.T, pages map[string]string) {
	t.Helper()
	tmp := t.TempDir()
	name := "gh"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(tmp, name)
	if err := os.Link(exe, dest); err != nil {
		src, err := os.Open(exe)
		if err != nil {
			t.Fatal(err)
		}
		defer src.Close()
		dst, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o700)
		if err != nil {
			t.Fatal(err)
		}
		_, copyErr := io.Copy(dst, src)
		if err := dst.Close(); copyErr != nil || err != nil {
			t.Fatalf("copy synthetic gh: %v, %v", copyErr, err)
		}
	}
	// Under -race, each fake gh would otherwise wait a second at exit and use
	// up a short test deadline before the call under test (PX59-13).
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	p := filepath.Join(tmp, "pages.json")
	raw, err := json.Marshal(pages)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeGhPages, p)
	t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// restViaGh is the real REST reader with no deadline, for tests that check
// what it decodes.
func restViaGh(path string) ([]map[string]any, error) { return ghAPI(context.Background(), path) }

func rawREST(issues, pulls string) map[string]string {
	return map[string]string{
		fixtureIssues: issues, fixturePulls: pulls, fixtureReview: "[]",
		"repos/example/app/pulls/56/reviews?per_page=100": "[]",
		fixtureChats: "[]", fixtureInline: "[]",
		"repos/example/app/labels?per_page=100":   "[]",
		"repos/example/app/branches?per_page=100": "[]",
	}
}

func TestRoundOne_ConversationIssueURL(t *testing.T) {
	for _, tc := range []struct {
		path string
		want int
	}{
		{"https://api.github.com/repos/issues/app/issues/8", 8},
		{"https://api.github.com/repos/example/issues/issues/8", 8},
		{"https://api.github.com/repos/example/issues/issues/57", 57},
	} {
		t.Run(tc.path, func(t *testing.T) {
			f := fieldsFixture()
			f.rest[fixtureChats] = []map[string]any{{"id": float64(25), "node_id": "C25", "issue_url": tc.path}}
			f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, emptyGraphPage}}, false)
			f.gql.add(false, []graphPage{
				{"I8", "Issue", nil, emptyGraphPage},
				{"C25", "IssueComment", nil, pageWith(reactionNodes("R25"), "")},
				{"P57", "PullRequest", nil, emptyGraphPage},
			}, false)
			s := f.take(t)
			if len(s.Comments) != 1 || s.Comments[0].Issue != tc.want ||
				len(s.Reactions) != 1 || s.Reactions[0].Number != tc.want {
				t.Fatalf("wrong parent: comments %v, reactions %v", s.Comments, s.Reactions)
			}
		})
	}
}

func TestRoundOne_RESTIntegerBoundary(t *testing.T) {
	for _, id := range []string{"9223372036854775807", "9223372036854775808", "9223372036854775809"} {
		t.Run(id, func(t *testing.T) {
			useFakeGh(t, rawREST(`[{"number":8,"node_id":"I8","assignees":[{"id":`+id+`}],"milestone":null}]`, `[]`))
			f := fieldsFixture()
			f.gql.add(false, []graphPage{{"I8", "Issue", nil, emptyGraphPage}}, false)
			s, err := Take(fixtureRepo, restViaGh, f.gql.query)
			if id == "9223372036854775807" {
				if err != nil || len(s.Issues[0].AssigneeIDs) != 1 || s.Issues[0].AssigneeIDs[0] != 9223372036854775807 {
					t.Fatalf("lost valid int64 boundary: %+v, %v", s, err)
				}
			} else if s != nil || err == nil || !strings.Contains(err.Error(), "assignee id") {
				t.Fatalf("expected invalid ID and no snapshot, got %+v, %v", s, err)
			}
		})
	}
}

func TestRoundOne_RESTPageTwoChanges(t *testing.T) {
	pages := rawREST("", "")
	capture := func(assignee, milestone, base string) *Snapshot {
		t.Helper()
		pages[fixtureIssues] = `[{"number":7,"node_id":"I7","assignees":[],"milestone":null}]` +
			`[{"number":8,"node_id":"I8","state":"open","title":"Ledger","assignees":[{"id":` + assignee + `}],"milestone":` + milestone + `}]`
		pages[fixturePulls] = `[{"number":56,"node_id":"P56","assignees":[],"milestone":null,"base":{"ref":"main"}}]` +
			`[{"number":57,"node_id":"P57","state":"open","draft":true,"assignees":[{"id":` + assignee + `}],"milestone":` + milestone +
			`,"base":{"ref":"` + base + `"},"head":{"sha":"abc"}}]`
		useFakeGh(t, pages)
		f := fieldsFixture()
		pulls := []graphPage{{"P56", "PullRequest", nil, emptyGraphPage}, {"P57", "PullRequest", nil, emptyGraphPage}}
		f.gql.add(true, pulls, false)
		f.gql.add(false, append([]graphPage{{"I7", "Issue", nil, emptyGraphPage}, {"I8", "Issue", nil, emptyGraphPage}}, pulls...), false)
		s, err := Take(fixtureRepo, restViaGh, f.gql.query)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a, b := capture("101", `{"number":3}`, "main"), capture("102", `null`, "release")
	requireDiff(t, a, b, 0,
		"issue changed: #8 Ledger (open): assignees [101] -> [102]; milestone #3 -> none",
		"pull request changed: #57 (open, draft): base ref main -> release; assignees [101] -> [102]; milestone #3 -> none")
}

func TestRoundOne_RESTPageTwoDuplicates(t *testing.T) {
	for _, kind := range []string{"issue", "pull request"} {
		t.Run(kind, func(t *testing.T) {
			pages := rawREST("[]", "[]")
			f := fieldsFixture()
			if kind == "issue" {
				pages[fixtureIssues] = `[{"number":8,"node_id":"I8","assignees":[],"milestone":null}]` +
					`[{"number":8,"node_id":"I8","assignees":[{"id":101}],"milestone":null}]`
				p := graphPage{"I8", "Issue", nil, emptyGraphPage}
				f.gql.add(false, []graphPage{p, p}, false)
			} else {
				pages[fixturePulls] = `[{"number":57,"node_id":"P57","assignees":[],"milestone":null,"base":{"ref":"main"}}]` +
					`[{"number":57,"node_id":"P57","assignees":[],"milestone":null,"base":{"ref":"release"}}]`
				p := graphPage{"P57", "PullRequest", nil, emptyGraphPage}
				f.gql.add(true, []graphPage{p, p}, false)
				f.gql.add(false, []graphPage{p, p}, false)
			}
			useFakeGh(t, pages)
			s, err := Take(fixtureRepo, restViaGh, f.gql.query)
			if s != nil || err == nil || !strings.Contains(err.Error(), "duplicate "+kind) {
				t.Fatalf("expected duplicate %s error and no snapshot, got %+v, %v", kind, s, err)
			}
		})
	}
}

func TestRoundOne_ContinuationReactionReplacement(t *testing.T) {
	capture := func(id string) *Snapshot {
		f := fieldsFixture()
		f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, emptyGraphPage}}, false)
		f.gql.add(false, []graphPage{
			{"I8", "Issue", nil, pageWith(reactionNodes("Rkeep"), "next")},
			{"P57", "PullRequest", nil, emptyGraphPage},
		}, false)
		f.gql.add(false, []graphPage{{"I8", "Issue", "next", pageWith(reactionNodes(id), "")}}, false)
		return f.take(t)
	}
	requireDiff(t, capture("Rold"), capture("Rnew"), 0,
		"reaction added on issue 8: THUMBS_UP (reaction Rnew)",
		"reaction removed from issue 8: THUMBS_UP (reaction Rold)")
}

func TestRoundOne_GraphQLPageFailures(t *testing.T) {
	const first = `{"id":"T1","isResolved":false}`
	const second = `{"id":"T2","isResolved":true}`
	for _, tc := range []struct {
		name, page, continuation, want string
		missingAlias                   bool
	}{
		{"missing-alias", emptyGraphPage, "", "mismatched node", true},
		{"missing-page-info", `{"nodes":[]}`, "", "connection page", false},
		{"null-next-cursor", `{"nodes":[` + first + `],"pageInfo":{"hasNextPage":true,"endCursor":null}}`, "", "endCursor", false},
		{"repeated-cursor", pageWith(first, "next"), pageWith(second, "next"), "repeated endCursor", false},
		{"no-progress", pageWith("", "next"), emptyGraphPage, "no progress", false},
		{"conflicting-thread", pageWith(first, "next"), pageWith(`{"id":"T1","isResolved":true}`, ""), "repeated item id", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fieldsFixture()
			f.first(tc.page)
			if tc.missingAlias {
				for key := range f.gql.replies {
					if strings.Contains(key.query, "reviewThreads") {
						f.gql.replies[key] = []byte(`{"data":{}}`)
					}
				}
			}
			if tc.continuation != "" {
				f.gql.add(true, []graphPage{{"P57", "PullRequest", "next", tc.continuation}}, false)
			}
			s, err := Take(fixtureRepo, f.restAPI, f.gql.query)
			if s != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q and no snapshot, got %+v, %v", tc.want, s, err)
			}
			if tc.name == "repeated-cursor" && len(f.gql.calls) != 2 {
				t.Fatalf("should stop at the repeated cursor, ran %d requests", len(f.gql.calls))
			}
		})
	}
}

func TestRoundOne_ConflictingReactionOnContinuation(t *testing.T) {
	f := fieldsFixture()
	f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, emptyGraphPage}}, false)
	f.gql.add(false, []graphPage{
		{"I8", "Issue", nil, pageWith(reactionNodes("R1"), "next")},
		{"P57", "PullRequest", nil, emptyGraphPage},
	}, false)
	f.gql.add(false, []graphPage{{"I8", "Issue", "next", pageWith(`{"id":"R1","content":"HEART"}`, "")}}, false)
	s, err := Take(fixtureRepo, f.restAPI, f.gql.query)
	if s != nil || err == nil || !strings.Contains(err.Error(), "repeated item id") {
		t.Fatalf("expected repeated reaction error and no snapshot, got %+v, %v", s, err)
	}
}

func TestRoundOne_InvalidSnapshotFiles(t *testing.T) {
	const fields = `"issues":[],"pulls":[],"review_threads":[],"reactions":[]`
	const pull = `"number":57,"assignee_ids":[],"milestone_number":null`
	for _, tc := range []struct{ name, data, want string }{
		{"marker-value-null", `{"format_version":2,"format_version":null,` + fields + `}`, "duplicate format_version"},
		{"marker-null-value", `{"format_version":null,"format_version":2,` + fields + `}`, "duplicate format_version"},
		{"marker-repeat-same", `{"format_version":2,"format_version":2,` + fields + `}`, "duplicate format_version"},
		{"marker-fraction", `{"format_version":2.0,` + fields + `}`, ""},
		{"marker-string", `{"format_version":"2",` + fields + `}`, ""},
		{"duplicate-issue", `{"format_version":2,` + strings.Replace(fields, `"issues":[]`, `"issues":[{"number":8,"assignee_ids":[],"milestone_number":null},{"number":8,"assignee_ids":[101],"milestone_number":null}]`, 1) + `}`, "duplicate issue"},
		{"duplicate-pull", `{"format_version":2,` + strings.Replace(fields, `"pulls":[]`, `"pulls":[{`+pull+`,"base_ref":"main"},{`+pull+`,"base_ref":"release"}]`, 1) + `}`, "duplicate pull request"},
		{"duplicate-thread", `{"format_version":2,` + strings.Replace(fields, `"review_threads":[]`, `"review_threads":[{"pull":57,"id":"T1","resolved":true},{"pull":57,"id":"T1","resolved":false}]`, 1) + `}`, "duplicate review thread"},
		{"duplicate-reaction", `{"format_version":2,` + strings.Replace(fields, `"reactions":[]`, `"reactions":[{"target_kind":"issue","number":8,"target_id":8,"id":"R1","content":"THUMBS_UP"},{"target_kind":"issue","number":8,"target_id":8,"id":"R1","content":"HEART"}]`, 1) + `}`, "duplicate reaction"},
		{"missing-base", `{"format_version":2,` + strings.Replace(fields, `"pulls":[]`, `"pulls":[{`+pull+`}]`, 1) + `}`, "base_ref"},
		{"null-base", `{"format_version":2,` + strings.Replace(fields, `"pulls":[]`, `"pulls":[{`+pull+`,"base_ref":null}]`, 1) + `}`, "base_ref"},
		{"empty-base", `{"format_version":2,` + strings.Replace(fields, `"pulls":[]`, `"pulls":[{`+pull+`,"base_ref":""}]`, 1) + `}`, "base_ref"},
		{"missing-resolved", `{"format_version":2,` + strings.Replace(fields, `"review_threads":[]`, `"review_threads":[{"pull":57,"id":"T1"}]`, 1) + `}`, "invalid review thread"},
		{"null-resolved", `{"format_version":2,` + strings.Replace(fields, `"review_threads":[]`, `"review_threads":[{"pull":57,"id":"T1","resolved":null}]`, 1) + `}`, "invalid review thread"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "snapshot.json")
			if err := os.WriteFile(p, []byte(tc.data), 0o600); err != nil {
				t.Fatal(err)
			}
			s, err := LoadSnapshot(p)
			if s != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected invalid file (%q), got %+v, %v", tc.want, s, err)
			}
		})
	}
}

func TestRoundOne_SaveZeroVersion(t *testing.T) {
	p := filepath.Join(t.TempDir(), "snapshot.json")
	original := &Snapshot{}
	if err := SaveSnapshot(original, p); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSnapshot(p)
	if err != nil || loaded.FormatVersion != 1 {
		t.Fatalf("zero-value snapshot must round-trip as v1, got %+v, %v", loaded, err)
	}
	requireDiff(t, original, loaded, 0)
}
