// Package ledger checks a ledger as GitHub stores it: one issue whose
// comments are the entries. The entries check reads a file and finds the
// entries in it, so a comment that is not an entry at all (plain text, a
// near-miss heading, prose before the heading) leaves nothing for it to see,
// and the file passes (issue #38). Here each comment is one unit: it must
// be exactly one entry that starts with its heading, and every entry rule
// then applies across the whole ledger.
package ledger

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Comment is one ledger comment, in the order it was posted.
type Comment struct {
	ID   int64
	Body string
}

// Options controls how strict CheckComments is.
type Options struct {
	// AllowExternalCites lets Cites and Supersedes name entry IDs that are
	// not on this ledger (a ledger that cites a rotated one, say).
	AllowExternalCites bool
	// Protocol is the ledger protocol version to check against. The empty
	// value means protocol 0.1: read it with Protocol.Effective (#66).
	Protocol entry.Protocol
}

var lineRe = regexp.MustCompile(`^line (\d+): (.*)$`)

// trimBlankLines removes the blank lines before and after body, and the
// trailing spaces of its last line, and returns how many lines it removed
// before the first, so that a problem's line can still be given as posted.
// The first line keeps an indent of four spaces or more, which makes it code
// in Markdown, not a heading; an indent of one to three spaces, which
// Markdown ignores, is removed.
func trimBlankLines(body string) (string, int) {
	lines := strings.Split(body, "\n")
	lead := 0
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
		lead++
	}
	if len(lines) > 0 {
		if n := len(lines[0]) - len(strings.TrimLeft(lines[0], " ")); n > 0 && n <= 3 {
			lines[0] = lines[0][n:]
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if n := len(lines); n > 0 {
		lines[n-1] = strings.TrimRight(lines[n-1], " \t")
	}
	return strings.Join(lines, "\n"), lead
}

// CheckComments returns one problem per rule a ledger's comments break, each
// naming its comment. An empty slice means every comment is exactly one
// valid entry. A ledger with no comment is a problem: nothing was checked.
func CheckComments(comments []Comment, opt Options) []string {
	if len(comments) == 0 {
		return []string{"no comment was read: the ledger check checked nothing"}
	}
	var problems []string
	var all []string
	type span struct {
		id    int64
		start int // 1-based line of the comment's first line in all
		lead  int // blank lines removed before the comment's first line
	}
	var spans []span
	line := 1
	for _, c := range comments {
		body, lead := trimBlankLines(strings.ReplaceAll(c.Body, "\r\n", "\n"))
		first := body
		if i := strings.Index(body, "\n"); i >= 0 {
			first = body[:i]
		}
		switch n := entry.TopLevelHeadings(body); {
		case !entry.IsHeading(first):
			problems = append(problems, fmt.Sprintf("comment %d: not an entry: a ledger comment is one entry and starts with its heading, `### TYPE · task ID · actor`", c.ID))
		case n != 1:
			problems = append(problems, fmt.Sprintf("comment %d holds %d entries; a ledger comment holds exactly one", c.ID, n))
		}
		// GitHub ends a comment's fences with the comment. In the joined
		// text a fence left open would run on into the next comment and
		// hide its entry, so it is closed here.
		if closer := entry.UnclosedFence(body); closer != "" {
			// The closer would make the fence look closed, and so quoted,
			// to the near-miss rule. A fence the comment leaves open quotes
			// nothing, so its near-miss headings are found here first, in
			// the comment as posted (PX46-10).
			for _, p := range entry.NearMisses(body) {
				if m := lineRe.FindStringSubmatch(p); m != nil {
					n, _ := strconv.Atoi(m[1])
					problems = append(problems, fmt.Sprintf("comment %d, line %d: %s", c.ID, n+lead, m[2]))
				}
			}
			body += "\n" + closer
		}
		spans = append(spans, span{c.ID, line, lead})
		all = append(all, body)
		line += strings.Count(body, "\n") + 2 // the body, then one blank line
	}
	// Every entry rule, across the whole ledger: a citation, a Supersedes
	// or a duplicate entry ID can join two comments.
	for _, p := range entry.Check(strings.Join(all, "\n\n")+"\n", entry.Options{AllowExternalCites: opt.AllowExternalCites, Protocol: opt.Protocol}) {
		m := lineRe.FindStringSubmatch(p)
		if m == nil {
			problems = append(problems, p)
			continue
		}
		n, _ := strconv.Atoi(m[1])
		k := sort.Search(len(spans), func(i int) bool { return spans[i].start > n }) - 1
		if k < 0 {
			k = 0
		}
		problems = append(problems, fmt.Sprintf("comment %d, line %d: %s", spans[k].id, n-spans[k].start+1+spans[k].lead, m[2]))
	}
	// The comment pass and the joined pass can find the same problem, at
	// the same comment and line: it is reported once (PX46-14).
	seen := map[string]bool{}
	var out []string
	for _, p := range problems {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
