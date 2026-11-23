package repostate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	fixtureRepo   = "example/app"
	fixtureIssues = "repos/example/app/issues?state=all&per_page=100"
	fixturePulls  = "repos/example/app/pulls?state=all&per_page=100"
	fixtureChats  = "repos/example/app/issues/comments?per_page=100&state=all"
	fixtureInline = "repos/example/app/pulls/comments?per_page=100"
	fixtureReview = "repos/example/app/pulls/57/reviews?per_page=100"
)

type graphKey struct{ query, variables string }

type graphFake struct {
	replies map[graphKey][]byte
	calls   []graphKey
}

func keyFor(query string, variables map[string]any) graphKey {
	raw, err := json.Marshal(variables)
	if err != nil {
		panic(err)
	}
	// Ignore formatting only; fields, aliases, and cursor bindings are tested.
	return graphKey{strings.Join(strings.Fields(query), " "), string(raw)}
}

func (f *graphFake) query(query string, vars map[string]any) ([]byte, error) {
	key := keyFor(query, vars)
	f.calls = append(f.calls, key)
	if reply, ok := f.replies[key]; ok {
		return reply, nil
	}
	return nil, fmt.Errorf("unexpected GraphQL query/variables: %+v", key)
}

type graphPage struct {
	node, typename string
	after          any
	connection     string
}

func (f *graphFake) add(threads bool, pages []graphPage, partialError bool) {
	var declarations, selections []string
	vars, data := map[string]any{}, map[string]any{}
	for i, page := range pages {
		id, after, alias := fmt.Sprintf("id%d", i), fmt.Sprintf("after%d", i), fmt.Sprintf("n%d", i)
		declarations = append(declarations, "$"+id+": ID!", "$"+after+": String")
		fragment := fmt.Sprintf("... on Reactable { reactions(first: 100, after: $%s) { nodes { id content } pageInfo { hasNextPage endCursor } } }", after)
		connection := "reactions"
		if threads {
			fragment = fmt.Sprintf("... on PullRequest { reviewThreads(first: 100, after: $%s) { nodes { id isResolved } pageInfo { hasNextPage endCursor } } }", after)
			connection = "reviewThreads"
		}
		selections = append(selections, fmt.Sprintf("%s: node(id: $%s) { id __typename %s }", alias, id, fragment))
		vars[id], vars[after] = page.node, page.after
		node := map[string]any{"id": page.node, "__typename": page.typename}
		if page.connection != "" {
			node[connection] = json.RawMessage(page.connection)
		}
		data[alias] = node
	}
	query := fmt.Sprintf("query(%s) { %s }", strings.Join(declarations, ", "), strings.Join(selections, " "))
	reply := map[string]any{"data": data}
	if partialError {
		reply["errors"] = []map[string]any{{"message": "synthetic permission failure"}}
	}
	raw, err := json.Marshal(reply)
	if err != nil {
		panic(err)
	}
	f.replies[keyFor(query, vars)] = raw
}

const emptyGraphPage = `{"nodes":[],"pageInfo":{"hasNextPage":false,"endCursor":null}}`

func pageWith(nodes string, after string) string {
	cursor := "null"
	if after != "" {
		cursor = fmt.Sprintf("%q", after)
	}
	return fmt.Sprintf(`{"nodes":[%s],"pageInfo":{"hasNextPage":%t,"endCursor":%s}}`, nodes, after != "", cursor)
}

type fieldFixture struct {
	rest map[string][]map[string]any
	gql  graphFake
}

func fieldsFixture() *fieldFixture {
	return &fieldFixture{
		rest: map[string][]map[string]any{
			fixtureIssues: {
				{"number": float64(8), "node_id": "I8", "title": "Ledger", "state": "open", "assignees": []any{}, "milestone": nil},
				{"number": float64(57), "pull_request": map[string]any{}, "node_id": "skip-this-row"},
			},
			fixturePulls: {{
				"number": float64(57), "node_id": "P57", "state": "open", "draft": true,
				"base": map[string]any{"ref": "main"}, "head": map[string]any{"sha": "abc"},
				"assignees": []any{}, "milestone": nil,
			}},
		},
		gql: graphFake{replies: map[graphKey][]byte{}},
	}
}

func (f *fieldFixture) restAPI(path string) ([]map[string]any, error) {
	switch path {
	case fixtureIssues, fixturePulls, fixtureChats, fixtureInline, fixtureReview,
		"repos/example/app/labels?per_page=100", "repos/example/app/branches?per_page=100":
		return f.rest[path], nil
	default:
		return nil, fmt.Errorf("unexpected REST endpoint %s", path)
	}
}

func (f *fieldFixture) take(t *testing.T) *Snapshot {
	t.Helper()
	s, err := Take(fixtureRepo, f.restAPI, f.gql.query)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func (f *fieldFixture) first(threads string, extra ...graphPage) {
	f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, threads}}, false)
	f.gql.add(false, append([]graphPage{
		{"I8", "Issue", nil, emptyGraphPage}, {"P57", "PullRequest", nil, emptyGraphPage},
	}, extra...), false)
}

func requireDiff(t *testing.T, a, b *Snapshot, allow int, want ...string) *DiffReport {
	t.Helper()
	d, err := Diff(a, b, allow)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Lines(); !slices.Equal(got, want) || d.Empty() != (len(want) == 0) {
		t.Fatalf("diff lines:\n got %q\nwant %q", got, want)
	}
	return d
}

func TestFields_ReviewThreads(t *testing.T) {
	thread := func(id string, resolved bool) string {
		return fmt.Sprintf(`{"id":%q,"isResolved":%t}`, id, resolved)
	}
	build := func(first, second string) *Snapshot {
		f := fieldsFixture()
		f.first(pageWith(first, "threads-57"))
		f.gql.add(true, []graphPage{{"P57", "PullRequest", "threads-57", pageWith(second, "")}}, false)
		return f.take(t)
	}
	a := build(thread("T2", true), thread("T1", false))
	b := build(thread("T2", true), thread("T1", true))
	reordered := build(thread("T1", false), thread("T2", true))
	removed := build(thread("T2", true), "")
	t.Run("resolve", func(t *testing.T) {
		requireDiff(t, a, b, 8, "review thread changed on pull request 57 (id T1): unresolved -> resolved")
	})
	t.Run("reopen", func(t *testing.T) {
		requireDiff(t, b, a, 8, "review thread changed on pull request 57 (id T1): resolved -> unresolved")
	})
	t.Run("remove", func(t *testing.T) {
		requireDiff(t, a, removed, 0, "review thread removed from pull request 57 (id T1): unresolved")
	})
	t.Run("add", func(t *testing.T) {
		requireDiff(t, removed, a, 0, "review thread added on pull request 57 (id T1): unresolved")
	})
	t.Run("reorder", func(t *testing.T) {
		requireDiff(t, a, reordered, 0)
	})
}

func reactionNodes(ids ...string) string {
	nodes := make([]string, 0, len(ids))
	for _, id := range ids {
		nodes = append(nodes, fmt.Sprintf(`{"id":%q,"content":"THUMBS_UP"}`, id))
	}
	return strings.Join(nodes, ",")
}

func TestFields_Reactions(t *testing.T) {
	targets := []struct {
		node, typename, description string
	}{
		{"I8", "Issue", "issue 8"},
		{"C23", "IssueComment", "issue or pull request 8 comment (id 23)"},
		{"C24", "IssueComment", "issue or pull request 57 comment (id 24)"},
		{"P57", "PullRequest", "pull request 57"},
		{"R41", "PullRequestReview", "pull request 57 review (id 41)"},
		{"L12", "PullRequestReviewComment", "pull request 57 review comment (id 12)"},
		{"L13", "PullRequestReviewComment", "pull request 57 review comment (id 13)"},
	}
	build := func(node, nodes string, addedComment bool) *Snapshot {
		f := fieldsFixture()
		f.rest[fixtureChats] = []map[string]any{
			{"id": float64(23), "node_id": "C23", "issue_url": "https://api.github.com/repos/example/app/issues/8"},
			{"id": float64(24), "node_id": "C24", "issue_url": "https://api.github.com/repos/example/app/issues/57"},
		}
		f.rest[fixtureReview] = []map[string]any{
			{"id": float64(41), "node_id": "R41", "state": "COMMENTED"},
			{"id": float64(42), "state": "PENDING"},
		}
		f.rest[fixtureInline] = []map[string]any{
			{"id": float64(12), "node_id": "L12", "pull_request_url": "https://api.github.com/repos/example/app/pulls/57"},
			{"id": float64(13), "node_id": "L13", "pull_request_url": "https://api.github.com/repos/example/app/pulls/57", "in_reply_to_id": float64(12)},
		}
		var pages []graphPage
		for _, target := range targets {
			connection := emptyGraphPage
			if target.node == node {
				connection = pageWith(nodes, "")
			}
			pages = append(pages, graphPage{target.node, target.typename, nil, connection})
		}
		if addedComment {
			f.rest[fixtureChats] = append(f.rest[fixtureChats], map[string]any{
				"id": float64(25), "node_id": "C25", "issue_url": "https://api.github.com/repos/example/app/issues/8",
			})
			// Reaction reads preserve collection order: Issue, conversations,
			// PR and its reviews, then inline review comments.
			connection := emptyGraphPage
			if node == "C25" {
				connection = pageWith(nodes, "")
			}
			pages = slices.Insert(pages, 3, graphPage{"C25", "IssueComment", nil, connection})
		}
		f.gql.add(false, pages, false)
		f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, emptyGraphPage}}, false)
		return f.take(t)
	}
	for _, target := range targets {
		t.Run(target.node, func(t *testing.T) {
			a := build(target.node, reactionNodes("Rold", "Rkeep"), false)
			b := build(target.node, reactionNodes("Rnew", "Rkeep"), false)
			requireDiff(t, a, b, 8,
				"reaction added on "+target.description+": THUMBS_UP (reaction Rnew)",
				"reaction removed from "+target.description+": THUMBS_UP (reaction Rold)")
			requireDiff(t, a, build(target.node, reactionNodes("Rkeep", "Rold"), false), 8)
		})
	}
	t.Run("new-allowed-ledger-comment", func(t *testing.T) {
		a := build("", "", false)
		requireDiff(t, a, build("", "", true), 8)
		requireDiff(t, a, build("C25", reactionNodes("Rnew"), true), 8,
			"reaction added on issue or pull request 8 comment (id 25): THUMBS_UP (reaction Rnew)")
	})
}

func TestFields_RESTChanges(t *testing.T) {
	for _, item := range []struct{ endpoint, prefix string }{
		{fixtureIssues, "issue changed: #8 Ledger (open): "},
		{fixturePulls, "pull request changed: #57 (open, draft): "},
	} {
		build := func(field string, v any) *Snapshot {
			f := fieldsFixture()
			f.first(emptyGraphPage)
			f.rest[item.endpoint][0][field] = v
			return f.take(t)
		}
		t.Run(item.endpoint+"/assignees", func(t *testing.T) {
			assignees := func(a, b, login string) []any {
				return []any{map[string]any{"id": json.Number(a), "login": login}, map[string]any{"id": json.Number(b)}}
			}
			a := build("assignees", assignees("9007199254740993", "101", "before"))
			requireDiff(t, a, build("assignees", assignees("102", "101", "before")), 8,
				item.prefix+"assignees [101, 9007199254740993] -> [101, 102]")
			reordered := append(assignees("101", "9007199254740993", "after"), map[string]any{"id": json.Number("101")})
			requireDiff(t, a, build("assignees", reordered), 8)
		})
		t.Run(item.endpoint+"/milestone", func(t *testing.T) {
			milestone := func(n int, text string) map[string]any {
				return map[string]any{"number": json.Number(fmt.Sprint(n)), "title": text, "description": text}
			}
			none := build("milestone", nil)
			three := build("milestone", milestone(3, "before"))
			four := build("milestone", milestone(4, "before"))
			requireDiff(t, none, three, 8, item.prefix+"milestone none -> #3")
			requireDiff(t, three, four, 8, item.prefix+"milestone #3 -> #4")
			requireDiff(t, four, none, 8, item.prefix+"milestone #4 -> none")
			requireDiff(t, three, build("milestone", milestone(3, "after")), 8)
		})
		if item.endpoint == fixturePulls {
			t.Run("base-ref", func(t *testing.T) {
				main := build("base", map[string]any{"ref": "main", "sha": "base1"})
				requireDiff(t, main, build("base", map[string]any{"ref": "release", "sha": "base1"}), 8,
					item.prefix+"base ref main -> release")
				requireDiff(t, main, build("base", map[string]any{"ref": "main", "sha": "base2"}), 8)
			})
		}
	}
}

func TestFields_RequiredAndPartial(t *testing.T) {
	for _, tc := range []struct{ name, connection, field string }{
		{"missing-connection", "", ""},
		{"missing-nodes", `{"pageInfo":{"hasNextPage":false,"endCursor":null}}`, ""},
		{"null-nodes", `{"nodes":null,"pageInfo":{"hasNextPage":false,"endCursor":null}}`, ""},
		{"malformed-node", `[null]`, ""},
		{"missing-resolved", pageWith(`{"id":"T1"}`, ""), ""},
		{"missing-assignees", emptyGraphPage, "assignees"},
		{"missing-milestone", emptyGraphPage, "milestone"},
		{"missing-base", emptyGraphPage, "base"},
		{"missing-node-id", emptyGraphPage, "node_id"},
		{"partial", emptyGraphPage, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fieldsFixture()
			f.first(tc.connection)
			if tc.field != "" {
				delete(f.rest[fixturePulls][0], tc.field)
			}
			if tc.name == "partial" {
				f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, tc.connection}}, true)
			}
			s, err := Take(fixtureRepo, f.restAPI, f.gql.query)
			if err == nil || s != nil {
				t.Fatalf("malformed or partial capture must fail, got %+v, %v", s, err)
			}
			if tc.name == "partial" && !strings.Contains(err.Error(), "synthetic permission failure") {
				t.Fatalf("GraphQL error not propagated: %v", err)
			}
		})
	}
	t.Run("explicit-empty", func(t *testing.T) {
		f := fieldsFixture()
		f.first(emptyGraphPage)
		s := f.take(t)
		raw, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`"format_version":2`, `"assignee_ids":[]`, `"milestone_number":null`, `"base_ref":"main"`, `"review_threads":[]`, `"reactions":[]`} {
			if !bytes.Contains(raw, []byte(want)) {
				t.Errorf("missing %s in %s", want, raw)
			}
		}
	})
}

func TestFields_IndependentCursorsAndDeterminism(t *testing.T) {
	build := func(reverse bool, changed bool) *Snapshot {
		f := fieldsFixture()
		f.gql.add(true, []graphPage{{"P57", "PullRequest", nil, pageWith(`{"id":"T2","isResolved":false}`, "thread-cursor")}}, false)
		f.gql.add(true, []graphPage{{"P57", "PullRequest", "thread-cursor", pageWith(`{"id":"T1","isResolved":false}`, "")}}, false)
		issueIDs := []string{"B", "A"}
		if reverse {
			slices.Reverse(issueIDs)
		}
		if changed {
			issueIDs = append(issueIDs, "C")
		}
		f.gql.add(false, []graphPage{
			{"I8", "Issue", nil, pageWith(reactionNodes(issueIDs...), "issue-cursor")},
			{"P57", "PullRequest", nil, pageWith(reactionNodes("P"), "pull-cursor")},
		}, false)
		f.gql.add(false, []graphPage{
			{"I8", "Issue", "issue-cursor", pageWith(reactionNodes("D"), "")},
			{"P57", "PullRequest", "pull-cursor", pageWith(reactionNodes("Q"), "pull-last")},
		}, false)
		f.gql.add(false, []graphPage{{"P57", "PullRequest", "pull-last", pageWith(reactionNodes("R"), "")}}, false)
		s := f.take(t)
		if len(f.gql.calls) != 5 {
			t.Errorf("GraphQL calls = %d, want 5", len(f.gql.calls))
		}
		return s
	}
	save := func(s *Snapshot) []byte {
		p := filepath.Join(t.TempDir(), "snapshot.json")
		if err := SaveSnapshot(s, p); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	a, reordered := build(false, false), build(true, false)
	x, y := save(a), save(reordered)
	if !bytes.Equal(x, y) {
		t.Fatalf("snapshot changed when API order changed:\n%s\n%s", x, y)
	}
	var parsed struct {
		Threads   []struct{ ID string } `json:"review_threads"`
		Reactions []struct{ ID string } `json:"reactions"`
	}
	if err := json.Unmarshal(x, &parsed); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range parsed.Reactions {
		ids = append(ids, r.ID)
	}
	if !slices.Equal(ids, []string{"A", "B", "D", "P", "Q", "R"}) ||
		len(parsed.Threads) != 2 || parsed.Threads[0].ID != "T1" || parsed.Threads[1].ID != "T2" {
		t.Errorf("pagination or sort lost data: threads %+v, reactions %v", parsed.Threads, ids)
	}
	want := "reaction added on issue 8: THUMBS_UP (reaction C)"
	d1 := requireDiff(t, a, build(false, true), 0, want)
	d2 := requireDiff(t, reordered, build(true, true), 0, want)
	reportJSON := func(d *DiffReport) []byte {
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	j1, j2 := reportJSON(d1), reportJSON(d2)
	if !bytes.Equal(j1, j2) || !bytes.Contains(j1, []byte(`"reactions_added":[`)) || !bytes.Contains(j1, []byte(`"id":"C"`)) {
		t.Fatalf("JSON report is not deterministic or aligned with lines:\n%s\n%s", j1, j2)
	}
}

func TestFields_SnapshotVersions(t *testing.T) {
	legacy, _ := snapshots(t)
	v2, err := LoadSnapshot(filepath.Join(dir, "snapshot-v2-empty.json"))
	if err != nil {
		t.Fatal(err)
	}
	requireDiff(t, legacy, legacy, 0)
	requireDiff(t, v2, v2, 0)
	for _, tc := range []struct {
		name string
		a, b *Snapshot
	}{{"legacy-v2", legacy, v2}, {"v2-legacy", v2, legacy}} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := Diff(tc.a, tc.b, 0)
			if d != nil || err == nil || !strings.Contains(err.Error(), "incompatible snapshot formats; take both snapshots with the same checker version") {
				t.Fatalf("mixed formats must return an error and no report, got %+v, %v", d, err)
			}
		})
	}
	for _, version := range []string{"0", "3", "null"} {
		t.Run("unknown-"+version, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "unknown.json")
			if err := os.WriteFile(path, []byte(`{"format_version":`+version+`}`), 0o600); err != nil {
				t.Fatal(err)
			}
			s, err := LoadSnapshot(path)
			if err == nil {
				d, err := Diff(s, s, 0)
				if d != nil || err == nil {
					t.Fatalf("unknown format was compared: %+v, %v", d, err)
				}
			}
		})
	}
}

func TestFields_LoadRequiredV2Data(t *testing.T) {
	const complete = `{"format_version":2,"issues":[{"number":8,"assignee_ids":[],"milestone_number":null}],"pulls":[],"review_threads":[],"reactions":[]}`
	for _, omit := range []string{
		`"issues":[{"number":8,"assignee_ids":[],"milestone_number":null}],`,
		`"assignee_ids":[],`,
		`,"milestone_number":null`,
		`"pulls":[],`,
		`"review_threads":[],`,
		`,"reactions":[]`,
	} {
		p := filepath.Join(t.TempDir(), "partial.json")
		if err := os.WriteFile(p, []byte(strings.Replace(complete, omit, "", 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		if snap, err := LoadSnapshot(p); snap != nil || err == nil {
			t.Errorf("accepted v2 file missing %s: %+v, %v", omit, snap, err)
		}
	}
	p := filepath.Join(t.TempDir(), "complete.json")
	if err := os.WriteFile(p, []byte(complete), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSnapshot(p)
	if err != nil {
		t.Fatal(err)
	}
	requireDiff(t, s, s, 0)
}

func TestFields_FirstPagesBatchLimit(t *testing.T) {
	f := fieldsFixture()
	f.rest[fixtureIssues], f.rest[fixturePulls] = nil, nil
	var pages []graphPage
	for i := 1; i <= 26; i++ {
		node := fmt.Sprintf("I%d", i)
		f.rest[fixtureIssues] = append(f.rest[fixtureIssues], map[string]any{
			"number": float64(i), "node_id": node, "assignees": []any{}, "milestone": nil,
		})
		pages = append(pages, graphPage{node, "Issue", nil, emptyGraphPage})
	}
	f.gql.add(false, pages[:25], false)
	f.gql.add(false, pages[25:], false)
	s := f.take(t)
	if len(f.gql.calls) != 2 || len(s.Issues) != 26 || len(s.Reactions) != 0 {
		t.Fatalf("want 26 issues in two GraphQL batches with no reactions; got %d, %d, %d", len(s.Issues), len(f.gql.calls), len(s.Reactions))
	}
}

func TestFields_CommentAllowanceIsForIssues(t *testing.T) {
	f := fieldsFixture()
	f.first(emptyGraphPage)
	a := f.take(t)

	f.rest[fixtureChats] = []map[string]any{
		{"id": float64(23), "node_id": "C23", "issue_url": "https://api.github.com/repos/example/app/issues/57"},
	}
	f.gql.add(false, []graphPage{
		{"I8", "Issue", nil, emptyGraphPage},
		{"C23", "IssueComment", nil, emptyGraphPage},
		{"P57", "PullRequest", nil, emptyGraphPage},
	}, false)
	d, err := Diff(a, f.take(t), 57)
	if d != nil || err == nil || !strings.Contains(err.Error(), "--allow-comments-on 57: not an issue in the after snapshot") {
		t.Fatalf("expected a usage error naming the PR number and no report, got %+v, %v", d, err)
	}
}
