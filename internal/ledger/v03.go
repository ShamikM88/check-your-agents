package ledger

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// malformedRe matches the E2 problem for an Entry ID that is not in the
// Entry ID form, whole, so a problem that only quotes its words is not taken
// for it.
var malformedRe = regexp.MustCompile(`^comment ([0-9]+), line [0-9]+: E2: entry ID "([^"]*)" does not match \S.*$`)

// malformedAdvisoryRe matches the advisory correctedMalformed writes.
var malformedAdvisoryRe = regexp.MustCompile(`^comment [0-9]+: advisory: entry ID .* is malformed, and the CORRECTION in comment [0-9]+ names it and cites its repost `)

// IsMalformedIDAdvisory reports whether adv is the advisory for a malformed
// Entry ID that a CORRECTION repairs (#124), so that the audit can give it
// its own code.
func IsMalformedIDAdvisory(adv string) bool { return malformedAdvisoryRe.MatchString(adv) }

// correctedMalformed applies protocol 0.3's rule for an entry whose own Entry
// ID is malformed (#124): its author posts the entry again under a
// well-formed ID, and a CORRECTION cites the new entry and names the
// malformed comment by link. The malformed comment then moves from the
// problems to the advisories. The CORRECTION counts only when it was posted
// after the malformed comment and its own comment has no problem, and the
// entry it cites was posted after the malformed one, as for duplicates
// (PX71-3).
func correctedMalformed(comments []Comment, r Report, opt Options) Report {
	malformed := map[int64]string{} // comment -> its malformed Entry ID
	failing := map[int64]bool{}
	for _, p := range r.Problems {
		if m := malformedRe.FindStringSubmatch(p); m != nil {
			if c, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				malformed[c] = m[2]
				continue
			}
		}
		var c int64
		if _, err := fmt.Sscanf(p, "comment %d", &c); err == nil {
			failing[c] = true
		}
	}
	if len(malformed) == 0 {
		return r
	}
	byEntryID := map[string][]int64{}
	shape := map[int64]string{} // comment -> its entry without the Entry ID
	type corr struct {
		id    int64
		links map[int64]bool
		cites []string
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
		shape[c.ID] = withoutEntryID(e)
		if e.Type != "CORRECTION" {
			continue
		}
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
		var cites []string
		for _, t := range strings.FieldsFunc(e.Fields["Cites"], func(r rune) bool { return r == ',' || r == ';' }) {
			cites = append(cites, strings.TrimSpace(t))
		}
		corrections = append(corrections, corr{c.ID, links, cites})
	}
	repaired := map[int64]string{} // comment -> the advisory
	for c, id := range malformed {
		for _, k := range corrections {
			// Comment IDs grow with time, so a later comment has a larger ID.
			if failing[k.id] || malformed[k.id] != "" || k.id <= c || !k.links[c] {
				continue
			}
			repost := ""
			for _, cite := range k.cites {
				cs := byEntryID[cite]
				// The repost is the same entry posted again: it matches the
				// malformed one in everything but its Entry ID (CG133-1).
				if len(cs) == 1 && cs[0] > c && !failing[cs[0]] && entry.WellFormedID(cite, entry.Protocol03) && shape[cs[0]] != "" && shape[cs[0]] == shape[c] {
					repost = cite
					break
				}
			}
			if repost != "" {
				repaired[c] = fmt.Sprintf("comment %d: advisory: entry ID %s is malformed, and the CORRECTION in comment %d names it and cites its repost %s", c, id, k.id, repost)
				break
			}
		}
	}
	out := Report{Repaired: r.Repaired, Advisories: r.Advisories}
	for _, p := range r.Problems {
		if m := malformedRe.FindStringSubmatch(p); m != nil {
			if c, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				if adv, ok := repaired[c]; ok {
					out.Advisories = append(out.Advisories, adv)
					continue
				}
			}
		}
		out.Problems = append(out.Problems, p)
	}
	return out
}

// withoutEntryID returns an entry's text without the line its own Entry ID
// field was read from, with each run of spaces made one and blank lines
// dropped, so that two posts of one entry compare equal whatever their IDs
// and spacing (D3 A, 2026-12-20). A line shaped like the field inside a
// fence is quoted text and stays in (CG133-1, round 2).
func withoutEntryID(e entry.Entry) string {
	skip, ok := e.FieldLine["Entry ID"]
	if !ok {
		skip = -1
	}
	var out []string
	for i, l := range strings.Split(normalizeNewlines(e.Text), "\n") {
		if i == skip {
			continue
		}
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}
