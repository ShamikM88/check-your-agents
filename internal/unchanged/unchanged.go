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
//
// The export adds a Source URI and a Time field to each entry, so the
// comparison removes those two field lines from the exported text
// before comparing, and compares the Time with the comment's created_at.
// The exported entry, less those two lines and less a trailing
// "*What this shows:*" commentary paragraph (the one form of commentary
// an exported ledger adds after an entry), must equal the live comment
// body. Normalisation converts CRLF to LF and strips trailing
// whitespace from each line, so the same comment on different
// platforms compares equal.
package unchanged

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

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
	cmd := exec.Command("gh", "api", "--paginate",
		fmt.Sprintf("repos/%s/issues/comments?per_page=100", ownerRepo))
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gh api repos/%s/issues/comments: %v: %s",
			ownerRepo, err, strings.TrimSpace(errOut.String()))
	}
	var items []map[string]any
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		return nil, fmt.Errorf("gh api repos/%s/issues/comments: %v", ownerRepo, err)
	}
	s := &Snapshot{}
	for _, it := range items {
		id, _ := it["id"].(float64)
		issue, _ := it["issue_url"].(string)
		issueNumber := 0
		// The issue URL ends in /issues/<number>.
		if i := strings.LastIndex(issue, "/issues/"); i >= 0 {
			n, err := strconv.Atoi(issue[i+len("/issues/"):])
			if err == nil {
				issueNumber = n
			}
		}
		body, _ := it["body"].(string)
		created, _ := it["created_at"].(string)
		updated, _ := it["updated_at"].(string)
		s.Comments = append(s.Comments, Comment{
			Issue: issueNumber, ID: int64(id), Body: body,
			CreatedAt: created, UpdatedAt: updated,
		})
	}
	sort.Slice(s.Comments, func(i, j int) bool { return s.Comments[i].ID < s.Comments[j].ID })
	return s, nil
}

var (
	// commentAnchorRe extracts the comment ID from an entry's Source URI.
	commentAnchorRe = regexp.MustCompile(`issuecomment-(\d+)`)
	// exportFieldRe matches the two field lines the export adds to each
	// entry; the live comment body ends at the entry's own content.
	exportFieldRe = regexp.MustCompile(`^- \*\*(Source URI|Time):\*\*`)
)

// normalize converts CRLF to LF, strips trailing whitespace from each
// line and trims leading and trailing blank lines.
func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}

// Check compares every entry that cites an issue comment with the live
// comment in the snapshot, and returns one problem per difference. An
// empty slice means every exported entry still equals its live comment
// and no comment was edited after it was posted.
//
// An entry without a Source URI carrying an #issuecomment-<id> anchor
// cannot be compared and is reported, and so is a check that compared
// no entry at all: a check that verified nothing must not pass.
func Check(entries []entry.Entry, snap *Snapshot) []string {
	byID := map[int64]Comment{}
	for _, c := range snap.Comments {
		byID[c.ID] = c
	}
	var problems []string
	compared := 0
	for _, e := range entries {
		entryID := strings.TrimSpace(e.Fields["Entry ID"])
		uri := strings.TrimSpace(e.Fields["Source URI"])
		m := commentAnchorRe.FindStringSubmatch(uri)
		if m == nil {
			problems = append(problems, fmt.Sprintf("entry %s has no #issuecomment-<id> anchor in its Source URI, so it cannot be compared with a live comment", entryID))
			continue
		}
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			problems = append(problems, fmt.Sprintf("entry %s has a Source URI comment ID that is not a number, so it cannot be compared with a live comment", entryID))
			continue
		}
		c, ok := byID[id]
		if !ok {
			problems = append(problems, fmt.Sprintf("entry %s cites comment %d, which is not in the snapshot", entryID, id))
			continue
		}
		compared++
		// The exported text minus the two field lines the export adds.
		var kept []string
		for _, line := range strings.Split(e.Text, "\n") {
			if exportFieldRe.MatchString(line) {
				continue
			}
			kept = append(kept, line)
		}
		exported := normalize(strings.Join(kept, "\n"))
		if i := strings.Index(exported, commentaryMarker); i >= 0 {
			exported = strings.TrimRight(exported[:i], "\n")
		}
		body := normalize(c.Body)
		if exported != body {
			problems = append(problems, fmt.Sprintf("comment %d (entry %s) no longer matches the exported text; the comment was edited after the ledger was exported, or the export diverged", id, entryID))
		}
		if c.UpdatedAt != c.CreatedAt {
			problems = append(problems, fmt.Sprintf("comment %d (entry %s) was edited after it was posted (created %s, updated %s)", id, entryID, c.CreatedAt, c.UpdatedAt))
		}
		if !sameInstant(strings.TrimSpace(e.Fields["Time"]), c.CreatedAt) {
			problems = append(problems, fmt.Sprintf("comment %d (entry %s): the exported Time %q is not the comment's created_at %q", id, entryID, strings.TrimSpace(e.Fields["Time"]), c.CreatedAt))
		}
	}
	if compared == 0 {
		problems = append(problems, "no entry was compared with a live comment")
	}
	sort.Strings(problems)
	return problems
}

// commentaryMarker starts the one form of commentary an exported ledger
// adds after an entry: a paragraph beginning "*What this shows:*".
const commentaryMarker = "\n\n*What this shows:*"

// sameInstant reports whether two RFC 3339 times name the same instant,
// whatever offset each is written with. Anything that does not parse is
// not the same.
func sameInstant(a, b string) bool {
	ta, errA := time.Parse(time.RFC3339, a)
	tb, errB := time.Parse(time.RFC3339, b)
	return errA == nil && errB == nil && ta.Equal(tb)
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
	return Check(entry.Parse(string(ledgerBytes)), &snap), nil
}
