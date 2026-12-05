package ledger

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// entryTypeWordRe finds an entry type named in an assertion's text: the type
// in capitals, as a whole word.
var entryTypeWordRe = regexp.MustCompile(`\b(CLAIM|RELEASE|STATUS|OUTCOME|CHECK|CORRECTION|DECISION)\b`)

// evidenceLinks checks the evidence links of a 0.2 ledger whose repository
// and issue are known (#109). Protocol 0.2 calls an assertion evidenced when
// "a record a reader can open is linked". A link to a comment on this ledger
// that is not among its comments opens nothing, so it is a problem (E7), in an
// evidenced assertion's Evidence and in a CORRECTION's Evidence. Links
// anywhere else (other issues, CI runs, commits) are not checked: that needs
// the network. An evidenced assertion whose text names exactly one entry type
// but links a comment holding another type is an advisory: whether a record
// supports an assertion is a CHECK's judgement (the maintainer's decision of
// 2026-12-05 on #109).
func evidenceLinks(comments []Comment, opt Options) Report {
	var r Report
	if opt.Repository == "" || opt.Issue == 0 {
		return r
	}
	types := map[int64]string{} // comment on this ledger -> its entry's type
	parsed := map[int64]entry.Entry{}
	for _, c := range comments {
		types[c.ID] = ""
		if es := entry.Parse(normalizeNewlines(c.Body)); len(es) > 0 {
			types[c.ID] = es[0].Type
			parsed[c.ID] = es[0]
		}
	}
	// linked returns the comments on this ledger that text links, in order,
	// each once.
	linked := func(text string) []int64 {
		var out []int64
		seen := map[int64]bool{}
		for _, dest := range renderedLinks(text) {
			m := commentLinkRe.FindStringSubmatch(dest)
			if m == nil || !onThisLedger(m[1], m[2], m[3], opt) {
				continue
			}
			if n, err := strconv.ParseInt(m[4], 10, 64); err == nil && !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
		return out
	}
	for _, c := range comments {
		e, ok := parsed[c.ID]
		if !ok {
			continue
		}
		for _, a := range e.Assertions {
			if !strings.EqualFold(strings.TrimSpace(a.Level), "evidenced") {
				continue
			}
			named := namedTypes(a.Text)
			for _, n := range linked(a.Evidence) {
				t, onLedger := types[n]
				switch {
				case !onLedger:
					r.Problems = append(r.Problems, fmt.Sprintf("comment %d: E7: assertion %d is evidenced by comment %d, which is not on this ledger", c.ID, a.N, n))
				case len(named) == 1 && t != "" && t != named[0]:
					r.Advisories = append(r.Advisories, fmt.Sprintf("comment %d: advisory: assertion %d names %s, but its evidence links %s (comment %d)", c.ID, a.N, article(named[0]), article(t), n))
				}
			}
		}
		if e.Type == "CORRECTION" {
			for _, n := range linked(e.Fields["Evidence"]) {
				if _, onLedger := types[n]; !onLedger {
					r.Problems = append(r.Problems, fmt.Sprintf("comment %d: E7: the CORRECTION's Evidence links comment %d, which is not on this ledger", c.ID, n))
				}
			}
		}
	}
	return r
}

// evidenceKindRe matches the advisory evidenceLinks gives for a link to a
// comment of another entry type than the assertion names.
var evidenceKindRe = regexp.MustCompile(`^comment [0-9]+: advisory: assertion [0-9]+ names an? [A-Z]+, but its evidence links an? [A-Z]+ \(comment [0-9]+\)$`)

// IsEvidenceKindAdvisory reports whether adv is that advisory, so that the
// lifecycle audit can tell it from a corrected duplicate ID (#109).
func IsEvidenceKindAdvisory(adv string) bool {
	return evidenceKindRe.MatchString(adv)
}

// namedTypes returns the distinct entry types text names, sorted.
func namedTypes(text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range entryTypeWordRe.FindAllString(text, -1) {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

// article puts "a" or "an" before an entry type.
func article(t string) string {
	if strings.ContainsRune("AEIOU", rune(t[0])) {
		return "an " + t
	}
	return "a " + t
}
