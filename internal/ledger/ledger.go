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
	// value means protocol 0.1: read it with Protocol.Effective (#66). Under
	// 0.2 the entry rules change as entry.Check says, and a duplicated Entry
	// ID that a CORRECTION repairs is an advisory (#67).
	Protocol entry.Protocol
	// Repository ("owner/repo") and Issue name the ledger, when known: under
	// 0.2 a CORRECTION's comment links must point at this ledger (PX71-12).
	Repository string
	Issue      int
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
	return CheckCommentsReport(comments, opt).Problems
}

// Report is what CheckCommentsReport finds: the problems, which fail the
// check, and the advisories, which are reported and do not.
type Report struct {
	Problems   []string
	Advisories []string
	// Repaired holds each Entry ID whose sharing comments a CORRECTION names
	// (0.2 only): the earliest comment keeps the ID, and the later ones are
	// the duplicates D11 leaves standing (RV72-1).
	Repaired map[string]bool
}

// CheckCommentsReport is CheckComments with its advisories. Under protocol
// 0.2, two or more comments that share an Entry ID are an advisory, not a
// problem, once a CORRECTION names every one of them by link (D11, #67).
func CheckCommentsReport(comments []Comment, opt Options) Report {
	problems := checkComments(comments, opt)
	if opt.Protocol.Effective() != entry.Protocol02 {
		return Report{Problems: problems}
	}
	return correctedDuplicates(comments, problems, opt)
}

// commentLinkRe matches a link to a GitHub issue comment: the full URL,
// not a bare `#issuecomment-N` in prose or code, since D11 asks for the
// comments to be named by link (CG71-1).
var commentLinkRe = regexp.MustCompile(`https://github\.com/([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)/issues/([0-9]+)#issuecomment-([0-9]+)\b`)

// correctedDuplicates moves to the advisories each E2 duplicate problem of a
// comment whose Entry ID every sharing comment of which a CORRECTION names by
// link. The CORRECTION counts only when it was posted after every comment of
// the pair and its own comment has no problem (PX71-3).
func correctedDuplicates(comments []Comment, problems []string, opt Options) Report {
	failing := map[int64]bool{}
	for _, p := range problems {
		var c int64
		if _, err := fmt.Sscanf(p, "comment %d", &c); err == nil && !strings.Contains(p, "is used by more than one entry") {
			failing[c] = true
		}
	}
	byEntryID := map[string][]int64{}
	type corr struct {
		id    int64
		links map[int64]bool
	}
	var corrections []corr
	for _, c := range comments {
		es := entry.Parse(normalizeNewlines(c.Body))
		if len(es) == 0 {
			continue
		}
		e := es[0]
		if id := strings.TrimSpace(e.Fields["Entry ID"]); id != "" {
			byEntryID[id] = append(byEntryID[id], c.ID)
		}
		if e.Type == "CORRECTION" {
			links := map[int64]bool{}
			for _, m := range commentLinkRe.FindAllStringSubmatch(visibleText(e.Text), -1) {
				if !onThisLedger(m[1], m[2], m[3], opt) {
					continue
				}
				if n, err := strconv.ParseInt(m[4], 10, 64); err == nil {
					links[n] = true
				}
			}
			corrections = append(corrections, corr{c.ID, links})
		}
	}
	repaired := map[int64]string{} // comment -> the advisory's suffix
	repairedIDs := map[string]bool{}
	for id, ids := range byEntryID {
		if len(ids) < 2 {
			continue
		}
		if !hasSuffixedRepost(byEntryID, id) {
			continue // D11's repair reposts the later entry with a suffix (PX71-13)
		}
		for _, k := range corrections {
			if failing[k.id] {
				continue
			}
			all := true
			for _, c := range ids {
				// Comment IDs grow with time, so a later comment has a
				// larger ID.
				if !k.links[c] || c >= k.id {
					all = false
				}
			}
			if all {
				repairedIDs[id] = true
				for _, c := range ids {
					repaired[c] = fmt.Sprintf("%s is shared by comments %s, and the CORRECTION in comment %d names them all", id, joinIDs(ids), k.id)
				}
				break
			}
		}
	}
	r := Report{Repaired: repairedIDs}
	for _, p := range problems {
		if strings.Contains(p, "E2: entry ID ") && strings.Contains(p, "is used by more than one entry") {
			var c int64
			if _, err := fmt.Sscanf(p, "comment %d,", &c); err == nil {
				if why, ok := repaired[c]; ok {
					r.Advisories = append(r.Advisories, fmt.Sprintf("comment %d: advisory: entry ID %s", c, why))
					continue
				}
			}
		}
		r.Problems = append(r.Problems, p)
	}
	return r
}

// normalizeNewlines turns CRLF line ends into LF, as the comment pass does.
func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func joinIDs(ids []int64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, " and ")
}

func checkComments(comments []Comment, opt Options) []string {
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

var (
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	codeSpanRe    = regexp.MustCompile("`[^`\n]*`")
)

// visibleText removes what a reader does not see as a link: HTML comments,
// fenced blocks and code spans (PX71-11).
func visibleText(s string) string {
	s = htmlCommentRe.ReplaceAllString(s, "")
	var kept []string
	fence := ""
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimLeft(line, " ")
		if fence != "" {
			if strings.HasPrefix(t, fence) && strings.TrimSpace(strings.TrimLeft(t, fence[:1])) == "" {
				fence = ""
			}
			continue
		}
		if len(line)-len(t) <= 3 && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			n := len(t) - len(strings.TrimLeft(t, t[:1]))
			fence = strings.Repeat(t[:1], n)
			continue
		}
		kept = append(kept, line)
	}
	return codeSpanRe.ReplaceAllString(strings.Join(kept, "\n"), "")
}

// onThisLedger reports whether a comment link points at the ledger, when the
// ledger is known (PX71-12).
func onThisLedger(owner, repo, issue string, opt Options) bool {
	if opt.Repository != "" && !strings.EqualFold(owner+"/"+repo, opt.Repository) {
		return false
	}
	if opt.Issue != 0 && issue != strconv.Itoa(opt.Issue) {
		return false
	}
	return true
}

// hasSuffixedRepost reports whether an entry carries the shared ID with a
// suffix, as D11's repair posts it (PX71-13).
func hasSuffixedRepost(byEntryID map[string][]int64, id string) bool {
	for other := range byEntryID {
		if strings.HasPrefix(other, id+"-") && entry.WellFormedID(other, entry.Protocol02) {
			return true
		}
	}
	return false
}
