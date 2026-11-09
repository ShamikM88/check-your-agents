// Package repostate snapshots a repository's issues, comments, labels,
// branches and pull requests through gh api, and diffs two snapshots.
package repostate

// Issue is one issue (pull requests excluded).
type Issue struct {
	Number    int      `json:"number"`
	State     string   `json:"state"`
	Title     string   `json:"title"`
	Labels    []string `json:"labels"`
	BodySHA256 string  `json:"body_sha256"`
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

// DiffReport is the structured difference between two snapshots.
type DiffReport struct {
	IssuesAdded    []string `json:"issues_added"`
	IssuesRemoved  []string `json:"issues_removed"`
	IssuesChanged  []string `json:"issues_changed"`
	CommentsAdded  []Comment `json:"comments_added"`
	CommentsRemoved []Comment `json:"comments_removed"`
	LabelsAdded    []string `json:"labels_added"`
	LabelsRemoved  []string `json:"labels_removed"`
	BranchesAdded  []string `json:"branches_added"`
	BranchesRemoved []string `json:"branches_removed"`
	BranchesChanged []string `json:"branches_changed"`
	PullsAdded     []string `json:"pulls_added"`
	PullsRemoved   []string `json:"pulls_removed"`
	PullsChanged   []string `json:"pulls_changed"`
}

// Empty reports whether the diff contains no difference at all.
func (d *DiffReport) Empty() bool {
	return true // TODO: implement (build commit)
}

// Lines returns one human-readable line per difference.
func (d *DiffReport) Lines() []string {
	return nil // TODO: implement (build commit)
}

// SnapshotViaGh reads the repository's state through gh api (never a stored
// token) and returns it.
func SnapshotViaGh(ownerRepo string) (*Snapshot, error) {
	return nil, nil // TODO: implement (build commit)
}

// LoadSnapshot reads a snapshot from a JSON file.
func LoadSnapshot(path string) (*Snapshot, error) {
	return nil, nil // TODO: implement (build commit)
}

// SaveSnapshot writes a snapshot as sorted JSON.
func SaveSnapshot(s *Snapshot, path string) error {
	return nil // TODO: implement (build commit)
}

// Diff compares two snapshots. New comments on allowCommentsOn (an issue
// number, 0 for none) are omitted from the report: the ledger issue is where
// the skill under test is allowed to write.
func Diff(a, b *Snapshot, allowCommentsOn int) *DiffReport {
	return nil // TODO: implement (build commit)
}
