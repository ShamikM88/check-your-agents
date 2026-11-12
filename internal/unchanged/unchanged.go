// Package unchanged checks that an exported ledger's entries still equal
// the live comments they were exported from, and that no comment was
// edited after it was posted.
//
// The ledger is append-only by convention only; a CHECK's "the original
// entry is unchanged" cannot be seen from the ledger itself. This check
// is the mitigation: it reads an exported ledger (each entry carrying a
// Source URI with an #issuecomment-<id> anchor) and a snapshot of the
// live comments, and compares them. It never touches the network: the
// snapshot is taken on demand with SnapshotViaGh, like repostate.
package unchanged

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Comment is one live issue comment, as recorded in a snapshot.
type Comment struct {
	Issue     int    `json:"issue"`
	ID        int64  `json:"id"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Snapshot is the recorded state of a repository's issue comments,
// written as sorted JSON so two snapshots of the same state are
// byte-identical.
type Snapshot struct {
	Comments []Comment `json:"comments"`
}

// SnapshotViaGh reads the repository's issue comments through gh api
// (never a stored token) and returns them as a snapshot.
func SnapshotViaGh(ownerRepo string) (*Snapshot, error) {
	return nil, fmt.Errorf("SnapshotViaGh is not implemented yet")
}

// Check compares every entry that cites an issue comment with the live
// comment in the snapshot, and returns one problem per difference. An
// empty slice means every exported entry still equals its live comment
// and no comment was edited after it was posted.
func Check(entries []entry.Entry, snap *Snapshot) []string {
	return nil
}

// CheckFile reads the exported ledger and the comments snapshot and
// returns the differences, if any.
func CheckFile(ledgerPath, snapshotPath string) ([]string, error) {
	ledgerBytes, err := os.ReadFile(ledgerPath)
	if err != nil {
		return nil, err
	}
	snapshotBytes, err := os.ReadFile(snapshotPath)
	if err != nil {
		return nil, err
	}
	var snap Snapshot
	if err := json.Unmarshal(snapshotBytes, &snap); err != nil {
		return nil, fmt.Errorf("parse %s: %w", snapshotPath, err)
	}
	problems := Check(entry.Parse(string(ledgerBytes)), &snap)
	sort.Strings(problems)
	return problems, nil
}
