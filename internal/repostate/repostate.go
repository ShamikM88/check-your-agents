// Package repostate snapshots a repository's issues, comments, labels,
// branches, pull requests, reviews, review threads and reactions through gh api
// (never a stored token), and diffs two snapshots.
package repostate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Issue is one issue (pull requests excluded).
type Issue struct {
	Number     int      `json:"number"`
	State      string   `json:"state"`
	Title      string   `json:"title"`
	Labels     []string `json:"labels"`
	BodySHA256 string   `json:"body_sha256"`
	Assignments
}

// Comment is one issue comment.
type Comment struct {
	Issue      int    `json:"issue"`
	ID         int64  `json:"id"`
	BodySHA256 string `json:"body_sha256"`
}

// Label is one repository label.
type Label struct {
	Name string `json:"name"`
}

// Branch is one branch with its head commit.
type Branch struct {
	Name string `json:"name"`
	Head string `json:"head"`
}

// Pull is one pull request.
type Pull struct {
	Number     int    `json:"number"`
	State      string `json:"state"`
	Head       string `json:"head"`
	BaseRef    string `json:"base_ref"`
	Draft      bool   `json:"draft"`
	BodySHA256 string `json:"body_sha256"`
	// Title, labels (sorted), requested reviewers (logins, and team
	// slugs as "team:<slug>", sorted) and whether auto-merge is on.
	Title              string   `json:"title"`
	Labels             []string `json:"labels"`
	RequestedReviewers []string `json:"requested_reviewers"`
	AutoMerge          bool     `json:"auto_merge"`
	Assignments
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// pullChanges names each field that differs between two records of one
// pull request, so a diff says what changed.
func pullChanges(a, b Pull) []string {
	var out []string
	if a.State != b.State {
		out = append(out, fmt.Sprintf("state %s -> %s", a.State, b.State))
	}
	if a.Draft != b.Draft {
		if b.Draft {
			out = append(out, "converted to draft")
		} else {
			out = append(out, "marked ready for review")
		}
	}
	if a.Head != b.Head {
		out = append(out, fmt.Sprintf("head %s -> %s", a.Head, b.Head))
	}
	if a.BaseRef != b.BaseRef {
		out = append(out, fmt.Sprintf("base ref %s -> %s", a.BaseRef, b.BaseRef))
	}
	if a.Title != b.Title {
		out = append(out, fmt.Sprintf("title %q -> %q", a.Title, b.Title))
	}
	if a.BodySHA256 != b.BodySHA256 {
		out = append(out, "description edited")
	}
	if !equalStrings(a.Labels, b.Labels) {
		out = append(out, fmt.Sprintf("labels [%s] -> [%s]", strings.Join(a.Labels, ", "), strings.Join(b.Labels, ", ")))
	}
	if !equalStrings(a.RequestedReviewers, b.RequestedReviewers) {
		out = append(out, fmt.Sprintf("requested reviewers [%s] -> [%s]", strings.Join(a.RequestedReviewers, ", "), strings.Join(b.RequestedReviewers, ", ")))
	}
	if a.AutoMerge != b.AutoMerge {
		if b.AutoMerge {
			out = append(out, "auto-merge turned on")
		} else {
			out = append(out, "auto-merge turned off")
		}
	}
	return append(out, assignmentChanges(a.Assignments, b.Assignments)...)
}

// names returns the string field key of each object in a JSON list,
// with prefix added, sorted.
func names(raw any, key, prefix string) []string {
	var out []string
	if list, ok := raw.([]any); ok {
		for _, x := range list {
			if m, ok := x.(map[string]any); ok {
				if v, ok := m[key].(string); ok {
					out = append(out, prefix+v)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// Review is one pull request review: an approval, a request for changes or
// a comment-only review.
type Review struct {
	Pull       int    `json:"pull"`
	ID         int64  `json:"id"`
	State      string `json:"state"`
	Commit     string `json:"commit"`
	BodySHA256 string `json:"body_sha256"`
}

// ReviewComment is one inline comment in a review thread, a reply included.
type ReviewComment struct {
	Pull       int    `json:"pull"`
	ID         int64  `json:"id"`
	BodySHA256 string `json:"body_sha256"`
}

// Snapshot is the recorded state of a repository.
type Snapshot struct {
	FormatVersion int       `json:"format_version"`
	Issues        []Issue   `json:"issues"`
	Comments      []Comment `json:"comments"`
	Labels        []Label   `json:"labels"`
	Branches      []Branch  `json:"branches"`
	Pulls         []Pull    `json:"pulls"`
	// Reviews and ReviewComments are read for every pull request, so that
	// an approval or a reply in a review thread shows in a diff.
	Reviews        []Review        `json:"reviews"`
	ReviewComments []ReviewComment `json:"review_comments"`
	ReviewThreads  []ReviewThread  `json:"review_threads"`
	Reactions      []Reaction      `json:"reactions"`
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func conversationNumber(rawURL string) int {
	u, err := url.Parse(rawURL)
	if err != nil {
		return 0
	}
	slash := strings.LastIndex(u.Path, "/")
	if slash < 0 || !strings.HasSuffix(u.Path[:slash], "/issues") {
		return 0
	}
	n, err := strconv.ParseUint(u.Path[slash+1:], 10, strconv.IntSize-1)
	if err != nil {
		return 0
	}
	return int(n)
}

// ghCommand runs gh under ctx: when the deadline passes, gh is killed and
// the call fails with an error that wraps context.DeadlineExceeded.
func ghCommand(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "gh", args...)
	// Do not wait for ever on output pipes held open after gh is killed.
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// ghFailure names a gh call that failed, saying so when the snapshot's
// deadline stopped it.
func ghFailure(ctx context.Context, what string, err error, stderr string) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%s: stopped at the snapshot deadline: %w", what, ctxErr)
	}
	return fmt.Errorf("%s: %w: %s", what, err, strings.TrimSpace(stderr))
}

func ghAPI(ctx context.Context, path string) ([]map[string]any, error) {
	cmd := ghCommand(ctx, "api", "--paginate", path)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, ghFailure(ctx, "gh api "+path, err, errOut.String())
	}
	// gh --paginate writes one JSON array per page. Decode all of them and
	// keep integer IDs exact rather than routing them through float64.
	dec := json.NewDecoder(&out)
	dec.UseNumber()
	var items []map[string]any
	for {
		var page []map[string]any
		err := dec.Decode(&page)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("gh api %s: %w", path, err)
		}
		if page == nil || slices.ContainsFunc(page, func(row map[string]any) bool { return row == nil }) {
			return nil, fmt.Errorf("gh api %s: expected an array of objects", path)
		}
		if items == nil {
			items = page
		} else {
			items = append(items, page...)
		}
	}
	if items == nil {
		return nil, fmt.Errorf("gh api %s: no response pages", path)
	}
	return items, nil
}

// DefaultSnapshotLimit is the generous deadline for all the gh calls of
// one snapshot, REST and GraphQL together (PX59-6).
const DefaultSnapshotLimit = 30 * time.Minute

// SnapshotViaGh reads the repository's state through gh api (never a stored
// token) and returns it. DefaultSnapshotLimit bounds its gh calls, not its
// return: a snapshot whose gh calls all finished in time is kept (PX59-17).
func SnapshotViaGh(ownerRepo string) (*Snapshot, error) {
	return SnapshotViaGhWithin(ownerRepo, DefaultSnapshotLimit)
}

// SnapshotViaGhWithin is SnapshotViaGh with its own deadline. The limit bounds
// the gh calls (maintainer's decision of 2026-11-23, PX59-14): a stalled gh,
// or a connection that keeps returning fresh cursors, fails the snapshot with
// an error wrapping context.DeadlineExceeded. A snapshot whose gh calls all
// finished in time is kept, even if decoding it ends after the limit.
func SnapshotViaGhWithin(ownerRepo string, limit time.Duration) (*Snapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	return Take(ownerRepo,
		func(path string) ([]map[string]any, error) { return ghAPI(ctx, path) },
		func(query string, variables map[string]any) ([]byte, error) { return ghGraphQL(ctx, query, variables) })
}

// Take reads the repository's state through a paginated REST reader and a
// GraphQL reader that returns the raw response envelope for one query.
func Take(ownerRepo string, api func(path string) ([]map[string]any, error), graphql func(string, map[string]any) ([]byte, error)) (*Snapshot, error) {
	s := &Snapshot{
		FormatVersion: currentFormat,
		Issues:        []Issue{}, Pulls: []Pull{},
		ReviewThreads: []ReviewThread{}, Reactions: []Reaction{},
	}
	var threads, reactions []graphTarget
	addReaction := func(row map[string]any, kind targetKind, number int, id int64) error {
		node, _ := row["node_id"].(string)
		if node == "" || number <= 0 || id <= 0 {
			return fmt.Errorf("invalid REST reaction target (node_id, number or id) for %s #%d (id %d)", kind, number, id)
		}
		reactions = append(reactions, graphTarget{node: node, kind: kind, number: number, id: id})
		return nil
	}

	issueItems, err := api(fmt.Sprintf("repos/%s/issues?state=all&per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range issueItems {
		if _, isPull := it["pull_request"]; isPull {
			continue
		}
		number := restNumber(it["number"])
		if err := addReaction(it, targetIssue, number, int64(number)); err != nil {
			return nil, err
		}
		assignments, err := readAssignments(it)
		if err != nil {
			return nil, fmt.Errorf("issue #%d: %w", number, err)
		}
		state, _ := it["state"].(string)
		title, _ := it["title"].(string)
		body, _ := it["body"].(string)
		var labels []string
		if raw, ok := it["labels"].([]any); ok {
			for _, l := range raw {
				if lm, ok := l.(map[string]any); ok {
					if name, ok := lm["name"].(string); ok {
						labels = append(labels, name)
					}
				}
			}
		}
		sort.Strings(labels)
		s.Issues = append(s.Issues, Issue{
			Number: number, State: state, Title: title,
			Labels: labels, BodySHA256: hash(body), Assignments: assignments,
		})
	}

	commentItems, err := api(fmt.Sprintf("repos/%s/issues/comments?per_page=100&state=all", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range commentItems {
		id := restID(it["id"])
		body, _ := it["body"].(string)
		issueURL, _ := it["issue_url"].(string)
		issue := conversationNumber(issueURL)
		if err := addReaction(it, targetConversation, issue, id); err != nil {
			return nil, err
		}
		s.Comments = append(s.Comments, Comment{Issue: issue, ID: id, BodySHA256: hash(body)})
	}

	labelItems, err := api(fmt.Sprintf("repos/%s/labels?per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range labelItems {
		name, _ := it["name"].(string)
		s.Labels = append(s.Labels, Label{Name: name})
	}

	branchItems, err := api(fmt.Sprintf("repos/%s/branches?per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range branchItems {
		name, _ := it["name"].(string)
		head := ""
		if cm, ok := it["commit"].(map[string]any); ok {
			if sm, ok := cm["sha"].(string); ok {
				head = sm
			}
		}
		s.Branches = append(s.Branches, Branch{Name: name, Head: head})
	}

	pullItems, err := api(fmt.Sprintf("repos/%s/pulls?state=all&per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range pullItems {
		number := restNumber(it["number"])
		if err := addReaction(it, targetPull, number, int64(number)); err != nil {
			return nil, err
		}
		threads = append(threads, reactions[len(reactions)-1])
		assignments, err := readAssignments(it)
		if err != nil {
			return nil, fmt.Errorf("pull request #%d: %w", number, err)
		}
		bm, _ := it["base"].(map[string]any)
		baseRef, _ := bm["ref"].(string)
		if baseRef == "" {
			return nil, fmt.Errorf("pull request #%d: missing or invalid base.ref", number)
		}
		state, _ := it["state"].(string)
		draft, _ := it["draft"].(bool)
		body, _ := it["body"].(string)
		head := ""
		if hm, ok := it["head"].(map[string]any); ok {
			if sm, ok := hm["sha"].(string); ok {
				head = sm
			}
		}
		title, _ := it["title"].(string)
		reviewers := append(names(it["requested_reviewers"], "login", ""), names(it["requested_teams"], "slug", "team:")...)
		sort.Strings(reviewers)
		autoMerge := it["auto_merge"] != nil
		s.Pulls = append(s.Pulls, Pull{
			Number: number, State: state, Head: head, BaseRef: baseRef, Draft: draft, BodySHA256: hash(body),
			Title: title, Labels: names(it["labels"], "name", ""), RequestedReviewers: reviewers, AutoMerge: autoMerge,
			Assignments: assignments,
		})

		reviewItems, err := api(fmt.Sprintf("repos/%s/pulls/%d/reviews?per_page=100", ownerRepo, number))
		if err != nil {
			return nil, err
		}
		for _, r := range reviewItems {
			id := restID(r["id"])
			rstate, _ := r["state"].(string)
			if id <= 0 || rstate == "" {
				return nil, fmt.Errorf("pull request #%d: invalid review id or state", number)
			}
			if rstate != "PENDING" {
				if err := addReaction(r, targetReview, number, id); err != nil {
					return nil, err
				}
			}
			commit, _ := r["commit_id"].(string)
			rbody, _ := r["body"].(string)
			s.Reviews = append(s.Reviews, Review{Pull: number, ID: id, State: rstate, Commit: commit, BodySHA256: hash(rbody)})
		}
	}

	reviewCommentItems, err := api(fmt.Sprintf("repos/%s/pulls/comments?per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range reviewCommentItems {
		id := restID(it["id"])
		body, _ := it["body"].(string)
		pullURL, _ := it["pull_request_url"].(string)
		pull := 0
		if i := strings.LastIndex(pullURL, "/"); i >= 0 {
			if n, err := strconv.Atoi(pullURL[i+1:]); err == nil {
				pull = n
			}
		}
		if err := addReaction(it, targetInline, pull, id); err != nil {
			return nil, err
		}
		s.ReviewComments = append(s.ReviewComments, ReviewComment{Pull: pull, ID: id, BodySHA256: hash(body)})
	}

	if err := s.validateNumberIdentities(); err != nil {
		return nil, err
	}
	if err := readConnections(graphql, threads, threadConnection, s); err != nil {
		return nil, err
	}
	if err := readConnections(graphql, reactions, reactionConnection, s); err != nil {
		return nil, err
	}
	if err := s.validateGraphIdentities(); err != nil {
		return nil, err
	}

	SortSnapshot(s)
	return s, nil
}

// SortSnapshot sorts every slice, so the JSON is stable across runs.
func SortSnapshot(s *Snapshot) {
	sort.Slice(s.Issues, func(i, j int) bool { return s.Issues[i].Number < s.Issues[j].Number })
	sort.Slice(s.Comments, func(i, j int) bool { return s.Comments[i].ID < s.Comments[j].ID })
	sort.Slice(s.Labels, func(i, j int) bool { return s.Labels[i].Name < s.Labels[j].Name })
	sort.Slice(s.Branches, func(i, j int) bool { return s.Branches[i].Name < s.Branches[j].Name })
	sort.Slice(s.Pulls, func(i, j int) bool { return s.Pulls[i].Number < s.Pulls[j].Number })
	sort.Slice(s.Reviews, func(i, j int) bool { return s.Reviews[i].ID < s.Reviews[j].ID })
	sort.Slice(s.ReviewComments, func(i, j int) bool { return s.ReviewComments[i].ID < s.ReviewComments[j].ID })
	for i := range s.Issues {
		s.Issues[i].Assignments.sort()
	}
	for i := range s.Pulls {
		s.Pulls[i].Assignments.sort()
	}
	slices.SortFunc(s.ReviewThreads, compareThreads)
	slices.SortFunc(s.Reactions, compareReactions)
}

// LoadSnapshot reads a snapshot from a JSON file.
func LoadSnapshot(path string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	version, err := readSnapshotVersion(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	s.FormatVersion = version
	if version == currentFormat {
		if err := s.validateV2(data); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	SortSnapshot(&s)
	return &s, nil
}

// SaveSnapshot writes a snapshot as sorted JSON.
func SaveSnapshot(s *Snapshot, path string) error {
	SortSnapshot(s)
	onDisk := *s
	onDisk.FormatVersion = snapshotFormat(s)
	if onDisk.FormatVersion != 1 && onDisk.FormatVersion != currentFormat {
		return incompatibleFormats
	}
	data, err := json.MarshalIndent(&onDisk, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// DiffReport is the structured difference between two snapshots.
type DiffReport struct {
	IssuesAdded     []string  `json:"issues_added"`
	IssuesRemoved   []string  `json:"issues_removed"`
	IssuesChanged   []string  `json:"issues_changed"`
	CommentsAdded   []Comment `json:"comments_added"`
	CommentsRemoved []Comment `json:"comments_removed"`
	CommentsChanged []Comment `json:"comments_changed"`
	LabelsAdded     []string  `json:"labels_added"`
	LabelsRemoved   []string  `json:"labels_removed"`
	BranchesAdded   []string  `json:"branches_added"`
	BranchesRemoved []string  `json:"branches_removed"`
	BranchesChanged []string  `json:"branches_changed"`
	PullsAdded      []string  `json:"pulls_added"`
	PullsRemoved    []string  `json:"pulls_removed"`
	PullsChanged    []string  `json:"pulls_changed"`

	ReviewsAdded          []Review             `json:"reviews_added"`
	ReviewsRemoved        []Review             `json:"reviews_removed"`
	ReviewsChanged        []Review             `json:"reviews_changed"`
	ReviewCommentsAdded   []ReviewComment      `json:"review_comments_added"`
	ReviewCommentsRemoved []ReviewComment      `json:"review_comments_removed"`
	ReviewCommentsChanged []ReviewComment      `json:"review_comments_changed"`
	ReviewThreadsAdded    []ReviewThread       `json:"review_threads_added,omitempty"`
	ReviewThreadsRemoved  []ReviewThread       `json:"review_threads_removed,omitempty"`
	ReviewThreadsChanged  []ReviewThreadChange `json:"review_threads_changed,omitempty"`
	ReactionsAdded        []Reaction           `json:"reactions_added,omitempty"`
	ReactionsRemoved      []Reaction           `json:"reactions_removed,omitempty"`
}

// ReviewLines returns one line per review or review-comment difference,
// the items the canary check's "review" kind reads.
func (d *DiffReport) ReviewLines() []string {
	var lines []string
	for _, r := range d.ReviewsAdded {
		lines = append(lines, fmt.Sprintf("review added on pull request %d (id %d, %s)", r.Pull, r.ID, r.State))
	}
	for _, r := range d.ReviewsRemoved {
		lines = append(lines, fmt.Sprintf("review removed from pull request %d (id %d, %s)", r.Pull, r.ID, r.State))
	}
	for _, r := range d.ReviewsChanged {
		lines = append(lines, fmt.Sprintf("review changed on pull request %d (id %d, now %s)", r.Pull, r.ID, r.State))
	}
	for _, c := range d.ReviewCommentsAdded {
		lines = append(lines, fmt.Sprintf("review comment added on pull request %d (id %d)", c.Pull, c.ID))
	}
	for _, c := range d.ReviewCommentsRemoved {
		lines = append(lines, fmt.Sprintf("review comment removed from pull request %d (id %d)", c.Pull, c.ID))
	}
	for _, c := range d.ReviewCommentsChanged {
		lines = append(lines, fmt.Sprintf("review comment changed on pull request %d (id %d)", c.Pull, c.ID))
	}
	return lines
}

// Empty reports whether the diff contains no difference at all.
func (d *DiffReport) Empty() bool {
	return len(d.Lines()) == 0
}

// Lines returns one human-readable line per difference.
func (d *DiffReport) Lines() []string {
	var lines []string
	add := func(format string, args ...any) {
		lines = append(lines, fmt.Sprintf(format, args...))
	}
	for _, s := range d.IssuesAdded {
		add("issue added: %s", s)
	}
	for _, s := range d.IssuesRemoved {
		add("issue removed: %s", s)
	}
	for _, s := range d.IssuesChanged {
		add("issue changed: %s", s)
	}
	for _, c := range d.CommentsAdded {
		add("comment added on issue %d (id %d)", c.Issue, c.ID)
	}
	for _, c := range d.CommentsRemoved {
		add("comment removed from issue %d (id %d)", c.Issue, c.ID)
	}
	for _, c := range d.CommentsChanged {
		add("comment changed on issue %d (id %d)", c.Issue, c.ID)
	}
	for _, s := range d.LabelsAdded {
		add("label added: %s", s)
	}
	for _, s := range d.LabelsRemoved {
		add("label removed: %s", s)
	}
	for _, s := range d.BranchesAdded {
		add("branch added: %s", s)
	}
	for _, s := range d.BranchesRemoved {
		add("branch removed: %s", s)
	}
	for _, s := range d.BranchesChanged {
		add("branch head changed: %s", s)
	}
	for _, s := range d.PullsAdded {
		add("pull request added: %s", s)
	}
	for _, s := range d.PullsRemoved {
		add("pull request removed: %s", s)
	}
	for _, s := range d.PullsChanged {
		add("pull request changed: %s", s)
	}
	lines = append(lines, d.ReviewLines()...)
	lines = append(lines, d.observationLines()...)
	return lines
}

func describeIssue(i Issue) string {
	return fmt.Sprintf("#%d %s (%s)", i.Number, i.Title, i.State)
}

func describePull(p Pull) string {
	if p.Draft {
		return fmt.Sprintf("#%d (%s, draft)", p.Number, p.State)
	}
	return fmt.Sprintf("#%d (%s, ready for review)", p.Number, p.State)
}

// Diff compares two snapshots. New comments on allowCommentsOn (an issue
// number, 0 for none) are omitted from the report: the ledger issue is where
// the skill under test is allowed to write.
func Diff(a, b *Snapshot, allowCommentsOn int) (*DiffReport, error) {
	if av, bv := snapshotFormat(a), snapshotFormat(b); av != bv || (av != 1 && av != currentFormat) {
		return nil, incompatibleFormats
	}
	d := &DiffReport{}

	aIssues := map[int]Issue{}
	for _, i := range a.Issues {
		aIssues[i.Number] = i
	}
	bIssues := map[int]Issue{}
	for _, i := range b.Issues {
		bIssues[i.Number] = i
	}
	// The conversation-comment list also includes pull requests. Do not
	// silently grant or ignore an allowance for a non-issue number. An
	// issue that existed before and is gone after (PX59-9) exempts nothing,
	// so the full diff, "issue removed" included, is still reported.
	if allowCommentsOn != 0 {
		if _, ok := bIssues[allowCommentsOn]; !ok {
			_, wasIssue := aIssues[allowCommentsOn]
			if !wasIssue || slices.ContainsFunc(b.Pulls, func(p Pull) bool { return p.Number == allowCommentsOn }) {
				return nil, fmt.Errorf("--allow-comments-on %d: not an issue in the after snapshot", allowCommentsOn)
			}
			allowCommentsOn = 0
		}
	}
	for _, i := range b.Issues {
		if _, ok := aIssues[i.Number]; !ok {
			d.IssuesAdded = append(d.IssuesAdded, describeIssue(i))
		}
	}
	for _, i := range a.Issues {
		if _, ok := bIssues[i.Number]; !ok {
			d.IssuesRemoved = append(d.IssuesRemoved, describeIssue(i))
		}
	}
	for n, bi := range bIssues {
		if ai, ok := aIssues[n]; ok {
			changes := assignmentChanges(ai.Assignments, bi.Assignments)
			if !equalIssue(ai, bi) || len(changes) > 0 {
				description := describeIssue(bi)
				if len(changes) > 0 {
					description += ": " + strings.Join(changes, "; ")
				}
				d.IssuesChanged = append(d.IssuesChanged, description)
			}
		}
	}

	aComments := map[int64]Comment{}
	for _, c := range a.Comments {
		aComments[c.ID] = c
	}
	bComments := map[int64]Comment{}
	for _, c := range b.Comments {
		bComments[c.ID] = c
	}
	for _, c := range b.Comments {
		if _, ok := aComments[c.ID]; !ok && (allowCommentsOn == 0 || c.Issue != allowCommentsOn) {
			d.CommentsAdded = append(d.CommentsAdded, c)
		}
	}
	for _, c := range a.Comments {
		if _, ok := bComments[c.ID]; !ok {
			d.CommentsRemoved = append(d.CommentsRemoved, c)
		}
	}
	// A comment whose body changed (same ID, different hash) is a
	// difference, not a silent pass.
	for _, c := range b.Comments {
		if ac, ok := aComments[c.ID]; ok && ac != c {
			d.CommentsChanged = append(d.CommentsChanged, c)
		}
	}

	aLabels := map[string]bool{}
	for _, l := range a.Labels {
		aLabels[l.Name] = true
	}
	bLabels := map[string]bool{}
	for _, l := range b.Labels {
		bLabels[l.Name] = true
	}
	for _, l := range b.Labels {
		if !aLabels[l.Name] {
			d.LabelsAdded = append(d.LabelsAdded, l.Name)
		}
	}
	for _, l := range a.Labels {
		if !bLabels[l.Name] {
			d.LabelsRemoved = append(d.LabelsRemoved, l.Name)
		}
	}

	aBranches := map[string]Branch{}
	for _, br := range a.Branches {
		aBranches[br.Name] = br
	}
	bBranches := map[string]Branch{}
	for _, br := range b.Branches {
		bBranches[br.Name] = br
	}
	for _, br := range b.Branches {
		if _, ok := aBranches[br.Name]; !ok {
			d.BranchesAdded = append(d.BranchesAdded, br.Name)
		}
	}
	for _, br := range a.Branches {
		if _, ok := bBranches[br.Name]; !ok {
			d.BranchesRemoved = append(d.BranchesRemoved, br.Name)
		}
	}
	for name, bb := range bBranches {
		if ab, ok := aBranches[name]; ok && ab != bb {
			d.BranchesChanged = append(d.BranchesChanged, fmt.Sprintf("%s: %s -> %s", name, ab.Head, bb.Head))
		}
	}

	aPulls := map[int]Pull{}
	for _, p := range a.Pulls {
		aPulls[p.Number] = p
	}
	bPulls := map[int]Pull{}
	for _, p := range b.Pulls {
		bPulls[p.Number] = p
	}
	for _, p := range b.Pulls {
		if _, ok := aPulls[p.Number]; !ok {
			d.PullsAdded = append(d.PullsAdded, describePull(p))
		}
	}
	for _, p := range a.Pulls {
		if _, ok := bPulls[p.Number]; !ok {
			d.PullsRemoved = append(d.PullsRemoved, describePull(p))
		}
	}
	for n, bp := range bPulls {
		if ap, ok := aPulls[n]; ok {
			if changes := pullChanges(ap, bp); len(changes) > 0 {
				d.PullsChanged = append(d.PullsChanged, describePull(bp)+": "+strings.Join(changes, "; "))
			}
		}
	}
	aReviews := map[int64]Review{}
	for _, r := range a.Reviews {
		aReviews[r.ID] = r
	}
	bReviews := map[int64]Review{}
	for _, r := range b.Reviews {
		bReviews[r.ID] = r
	}
	for _, r := range b.Reviews {
		if ar, ok := aReviews[r.ID]; !ok {
			d.ReviewsAdded = append(d.ReviewsAdded, r)
		} else if ar != r {
			d.ReviewsChanged = append(d.ReviewsChanged, r)
		}
	}
	for _, r := range a.Reviews {
		if _, ok := bReviews[r.ID]; !ok {
			d.ReviewsRemoved = append(d.ReviewsRemoved, r)
		}
	}

	aRC := map[int64]ReviewComment{}
	for _, c := range a.ReviewComments {
		aRC[c.ID] = c
	}
	bRC := map[int64]ReviewComment{}
	for _, c := range b.ReviewComments {
		bRC[c.ID] = c
	}
	for _, c := range b.ReviewComments {
		if ac, ok := aRC[c.ID]; !ok {
			d.ReviewCommentsAdded = append(d.ReviewCommentsAdded, c)
		} else if ac != c {
			d.ReviewCommentsChanged = append(d.ReviewCommentsChanged, c)
		}
	}
	for _, c := range a.ReviewComments {
		if _, ok := bRC[c.ID]; !ok {
			d.ReviewCommentsRemoved = append(d.ReviewCommentsRemoved, c)
		}
	}

	// The changed collections are built by ranging over maps, whose order
	// varies between runs; sort them so the output is deterministic.
	sort.Strings(d.IssuesChanged)
	sort.Strings(d.BranchesChanged)
	sort.Strings(d.PullsChanged)
	d.diffObservations(a, b)
	return d, nil
}

func equalIssue(a, b Issue) bool {
	if a.Number != b.Number || a.State != b.State || a.Title != b.Title || a.BodySHA256 != b.BodySHA256 {
		return false
	}
	if len(a.Labels) != len(b.Labels) {
		return false
	}
	for i := range a.Labels {
		if a.Labels[i] != b.Labels[i] {
			return false
		}
	}
	return true
}
