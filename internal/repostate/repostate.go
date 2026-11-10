// Package repostate snapshots a repository's issues, comments, labels,
// branches and pull requests through gh api (never a stored token), and
// diffs two snapshots.
package repostate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

// Issue is one issue (pull requests excluded).
type Issue struct {
	Number     int      `json:"number"`
	State      string   `json:"state"`
	Title      string   `json:"title"`
	Labels     []string `json:"labels"`
	BodySHA256 string   `json:"body_sha256"`
}

// Comment is one issue comment.
type Comment struct {
	Issue     int    `json:"issue"`
	ID        int64  `json:"id"`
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
	Number int    `json:"number"`
	State  string `json:"state"`
	Head   string `json:"head"`
}

// Snapshot is the recorded state of a repository.
type Snapshot struct {
	Issues   []Issue   `json:"issues"`
	Comments []Comment `json:"comments"`
	Labels   []Label   `json:"labels"`
	Branches []Branch  `json:"branches"`
	Pulls    []Pull    `json:"pulls"`
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func ghAPI(path string) ([]map[string]any, error) {
	cmd := exec.Command("gh", "api", "--paginate", path)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gh api %s: %v: %s", path, err, strings.TrimSpace(errOut.String()))
	}
	var items []map[string]any
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		return nil, fmt.Errorf("gh api %s: %v", path, err)
	}
	return items, nil
}

// SnapshotViaGh reads the repository's state through gh api (never a stored
// token) and returns it.
func SnapshotViaGh(ownerRepo string) (*Snapshot, error) {
	s := &Snapshot{}

	issueItems, err := ghAPI(fmt.Sprintf("repos/%s/issues?state=all&per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range issueItems {
		if _, isPull := it["pull_request"]; isPull {
			continue
		}
		number, _ := it["number"].(float64)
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
			Number: int(number), State: state, Title: title,
			Labels: labels, BodySHA256: hash(body),
		})
	}

	commentItems, err := ghAPI(fmt.Sprintf("repos/%s/issues/comments?per_page=100&state=all", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range commentItems {
		id, _ := it["id"].(float64)
		body, _ := it["body"].(string)
		issueURL, _ := it["issue_url"].(string)
		issue := 0
		if parts := strings.Split(issueURL, "/issues/"); len(parts) == 2 {
			if n, err := strconv.Atoi(parts[1]); err == nil {
				issue = n
			}
		}
		s.Comments = append(s.Comments, Comment{Issue: issue, ID: int64(id), BodySHA256: hash(body)})
	}

	labelItems, err := ghAPI(fmt.Sprintf("repos/%s/labels?per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range labelItems {
		name, _ := it["name"].(string)
		s.Labels = append(s.Labels, Label{Name: name})
	}

	branchItems, err := ghAPI(fmt.Sprintf("repos/%s/branches?per_page=100", ownerRepo))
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

	pullItems, err := ghAPI(fmt.Sprintf("repos/%s/pulls?state=all&per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range pullItems {
		number, _ := it["number"].(float64)
		state, _ := it["state"].(string)
		head := ""
		if hm, ok := it["head"].(map[string]any); ok {
			if sm, ok := hm["sha"].(string); ok {
				head = sm
			}
		}
		s.Pulls = append(s.Pulls, Pull{Number: int(number), State: state, Head: head})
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
}

// LoadSnapshot reads a snapshot from a JSON file.
func LoadSnapshot(path string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &s, nil
}

// SaveSnapshot writes a snapshot as sorted JSON.
func SaveSnapshot(s *Snapshot, path string) error {
	SortSnapshot(s)
	data, err := json.MarshalIndent(s, "", "  ")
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
	return lines
}

func describeIssue(i Issue) string {
	return fmt.Sprintf("#%d %s (%s)", i.Number, i.Title, i.State)
}

func describePull(p Pull) string {
	return fmt.Sprintf("#%d (%s)", p.Number, p.State)
}

// Diff compares two snapshots. New comments on allowCommentsOn (an issue
// number, 0 for none) are omitted from the report: the ledger issue is where
// the skill under test is allowed to write.
func Diff(a, b *Snapshot, allowCommentsOn int) *DiffReport {
	d := &DiffReport{}

	aIssues := map[int]Issue{}
	for _, i := range a.Issues {
		aIssues[i.Number] = i
	}
	bIssues := map[int]Issue{}
	for _, i := range b.Issues {
		bIssues[i.Number] = i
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
		if ai, ok := aIssues[n]; ok && !equalIssue(ai, bi) {
			d.IssuesChanged = append(d.IssuesChanged, describeIssue(bi))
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
		if _, ok := aComments[c.ID]; !ok && c.Issue != allowCommentsOn {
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
		if ap, ok := aPulls[n]; ok && ap != bp {
			d.PullsChanged = append(d.PullsChanged, describePull(bp))
		}
	}
	// The changed collections are built by ranging over maps, whose order
	// varies between runs; sort them so the output is deterministic.
	sort.Strings(d.IssuesChanged)
	sort.Strings(d.BranchesChanged)
	sort.Strings(d.PullsChanged)
	return d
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
