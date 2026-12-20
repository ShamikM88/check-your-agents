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
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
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
// When the ledger's repository and issue are known, an evidence link to a
// comment that is not on the ledger is a problem too (E7, #109).
func CheckCommentsReport(comments []Comment, opt Options) Report {
	problems := checkComments(comments, opt)
	if !opt.Protocol.Has02Rules() {
		return Report{Problems: problems}
	}
	// The link problems go in first, so that a repost whose evidence links a
	// missing comment does not count as a passing repost for D11.
	links := evidenceLinks(comments, opt)
	r := correctedDuplicates(comments, append(problems, links.Problems...), opt)
	r.Advisories = append(r.Advisories, links.Advisories...)
	if opt.Protocol.Effective() == entry.Protocol03 {
		r = correctedMalformed(comments, r, opt)
	}
	return r
}

// commentLinkRe matches a link to a GitHub issue comment: the full URL,
// not a bare `#issuecomment-N` in prose or code, since D11 asks for the
// comments to be named by link (CG71-1). The scheme and host match in any
// letter case, and `http` too, as GitHub links them (PX71-22).
var commentLinkRe = regexp.MustCompile(`^(?i:https?://github\.com)/([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)/issues/([0-9]+)#issuecomment-([0-9]+)$`)

// duplicateRe matches the E2 problem for an Entry ID shared by two comments,
// whole, so a problem that only quotes its words is not taken for it
// (PX71-23).
var duplicateRe = regexp.MustCompile(`^comment [0-9]+, line [0-9]+: E2: entry ID \S+ is used by more than one entry \(first at line [0-9]+\)$`)

// correctedDuplicates moves to the advisories each E2 duplicate problem of a
// comment whose Entry ID every sharing comment of which a CORRECTION names by
// link. The CORRECTION counts only when it was posted after every comment of
// the pair and its own comment has no problem (PX71-3).
func correctedDuplicates(comments []Comment, problems []string, opt Options) Report {
	failing := map[int64]bool{}
	for _, p := range problems {
		var c int64
		if _, err := fmt.Sscanf(p, "comment %d", &c); err == nil && !duplicateRe.MatchString(p) {
			failing[c] = true
		}
	}
	byEntryID := map[string][]int64{}
	types := map[int64]string{} // comment -> its entry's type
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
			types[c.ID] = e.Type
		}
		if e.Type == "CORRECTION" {
			links := map[int64]bool{}
			for _, dest := range renderedLinks(e.Text) {
				m := commentLinkRe.FindStringSubmatch(dest)
				if m == nil || !onThisLedger(m[1], m[2], m[3], opt) {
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
		if !hasRepost(byEntryID, types, id, ids, failing) {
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
		if duplicateRe.MatchString(p) {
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

// markdown renders links as goldmark does: CommonMark, with bare URLs turned
// into links by its Linkify extension.
var markdown = goldmark.New(goldmark.WithExtensions(extension.Linkify))

// maxCorrectionParse is how much of a CORRECTION the parser reads: its parse
// time grows quadratically on hostile text, and a real CORRECTION is far
// shorter (PX71-25, the maintainer's decision of 2026-11-27).
const maxCorrectionParse = 16 << 10

// lastBlankLineRe finds a blank line: a line end, then only spaces or tabs,
// then a line end.
var lastBlankLineRe = regexp.MustCompile(`\n[ \t\r]*\n`)

// renderedLinks returns the destination of every link goldmark renders in md:
// a Markdown link, an autolink or a bare URL, with escapes and entities
// resolved as in the rendered page. Text in code, HTML comments and raw HTML
// is not a link (the maintainer's decisions of 2026-11-26 on CG71-5 and
// PX71-16, and of 2026-11-27 on PX71-22 and CG71-6). Only the first
// maxCorrectionParse bytes are read, cut back to the last blank line in them:
// no inline construct crosses a blank line, so none is left unclosed and no
// URL is cut short (PX71-27). With no blank line there, nothing is read.
func renderedLinks(md string) []string {
	if len(md) > maxCorrectionParse {
		md = md[:maxCorrectionParse]
		cut := 0
		if m := lastBlankLineRe.FindAllStringIndex(md, -1); m != nil {
			cut = m[len(m)-1][0]
		}
		md = md[:cut]
	}
	src := []byte(md)
	var out []string
	_ = ast.Walk(markdown.Parser().Parse(text.NewReader(src)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch l := n.(type) {
		case *ast.Link:
			out = append(out, string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(l.Destination)))))
		case *ast.AutoLink:
			out = append(out, string(l.URL(src)))
		}
		return ast.WalkContinue, nil
	})
	return out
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

// hasRepost reports whether D11's repost exists for the duplicated id: an
// entry with the same base ID and the lowest suffix not already on the ledger
// when it was posted (the base of `X-2` is `X`, so its repost is `X-3`),
// posted after every duplicate, whose own ID no other comment shares, that is
// not a CORRECTION and whose comment passes (PX71-13, PX71-17, PX71-18,
// PX71-26).
func hasRepost(byEntryID map[string][]int64, types map[int64]string, id string, dups []int64, failing map[int64]bool) bool {
	base := id
	if m := suffixRe.FindStringSubmatch(id); m != nil {
		base = m[1]
	}
	latest := int64(0)
	for _, c := range dups {
		if c > latest {
			latest = c
		}
	}
	for other, cs := range byEntryID {
		if other == id || len(cs) != 1 || !strings.HasPrefix(other, base+"-") || !entry.WellFormedID(other, entry.Protocol02) {
			continue
		}
		c := cs[0]
		if c <= latest || types[c] == "CORRECTION" || failing[c] {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(other, base+"-"))
		if err != nil {
			continue
		}
		// Every lower suffix was already on the ledger: comment IDs grow with
		// time, so an earlier comment has a smaller ID.
		lowest := true
		for k := 2; k < n && lowest; k++ {
			lowest = false
			for _, e := range byEntryID[fmt.Sprintf("%s-%d", base, k)] {
				if e < c {
					lowest = true
				}
			}
		}
		if lowest {
			return true
		}
	}
	return false
}

var suffixRe = regexp.MustCompile(`^(.*Z)-[0-9]+$`)
