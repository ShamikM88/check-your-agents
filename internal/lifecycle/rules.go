package lifecycle

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// rules holds what the lifecycle check reads differently under protocol 0.2
// (#68). The zero value and rulesFor of 0.1 read a ledger exactly as before.
type rules struct {
	v02 bool
	// assertionRef matches "assertion N of <entry ID>".
	assertionRef *regexp.Regexp
	// verdict matches "assertion N (of <entry ID>)? supported|contradicted".
	verdict *regexp.Regexp
}

var (
	// carryRefRe finds every assertion a carry-forward names: `assertion N`,
	// `assertions N and M` or `assertion N and assertion M`, in any letter
	// case, then `of` and a token, which carryRefs02 reads (PX72-19, PX72-26).
	carryRefRe = regexp.MustCompile(`(?i)\bassertions?\s+([0-9]+(?:\s*(?:,\s*and|,|and)\s*(?:assertions?\s+)?[0-9]+)*)\s+of\s+(\S+)`)
	carryNumRe = regexp.MustCompile(`[0-9]+`)
	// carryIDRe reads a well-formed entry ID at the start of a token, ending
	// where no suffix or other ID character follows (PX72-24).
	carryIDRe = regexp.MustCompile(`^(` + entry.EntryIDPattern02 + `)(?:$|[^-0-9A-Za-z])`)
	// idShapeRe is what an attempt at an entry ID looks like: two capital
	// letters, a dash and a digit. A token without it names no assertion (the
	// maintainer's decision of 2026-11-27 on PX72-24, option C).
	idShapeRe = regexp.MustCompile(`^[A-Z]{2}-[0-9]`)
	// The ID must end where no suffix or other ID character follows, so
	// `…Z-1` is not read as `…Z` (PX72-3).
	assertionRef02Re = regexp.MustCompile(`assertion (\d+) of (` + entry.EntryIDPattern02 + `)(?:$|[^-0-9A-Za-z])`)
	verdict02Re      = regexp.MustCompile(`assertion (\d+)(?: of (` + entry.EntryIDPattern02 + `))? (supported|contradicted)\b`)
	// shortFindingIDRe is D10's short form, `prefixPR-n` (`CG36-12`), valid
	// for a finding in the ledger's own repository.
	shortFindingIDRe = regexp.MustCompile(`\b[A-Z]{2}[0-9]+-[0-9]+\b`)
)

func rulesFor(p entry.Protocol) rules {
	if p.Effective() == entry.Protocol02 {
		return rules{v02: true, assertionRef: assertionRef02Re, verdict: verdict02Re}
	}
	return rules{assertionRef: assertionRefRe, verdict: verdictRe}
}

// cites reports whether a Cites or Supersedes value names id. Under 0.1 it
// is the substring test the check has always used; under 0.2 IDs are
// compared whole, so `…Z-2` never stands for `…Z` (D11).
func (r rules) cites(value, id string) bool {
	if !r.v02 {
		return strings.Contains(value, id)
	}
	for _, tok := range strings.FieldsFunc(value, func(c rune) bool { return c == ',' || c == ';' }) {
		if strings.TrimSpace(tok) == id {
			return true
		}
	}
	return false
}

// findingIDs returns the finding IDs an entry's text mentions: the full
// form, and under 0.2 the short form too (D10).
func (r rules) findingIDs(text string) []string {
	ids := findingIDRe.FindAllString(text, -1)
	if r.v02 {
		ids = append(ids, shortFindingIDRe.FindAllString(text, -1)...)
	}
	return ids
}

// isClose reports whether a DECISION's value is close, exactly as E6 reads
// it: `Close` is not a valid value, so it closes nothing (PX72-7).
func isClose(e entry.Entry) bool {
	return strings.TrimSpace(strings.SplitN(strings.TrimSpace(e.Fields["Decision"]), ",", 2)[0]) == "close"
}

// closesByDecision reports whether, under 0.2, a DECISION close after the
// claim cites it (D3).
func (r rules) closesByDecision(kept []entry.Entry, ci int, id string) bool {
	if !r.v02 {
		return false
	}
	for _, o := range kept[ci+1:] {
		if o.Type == "DECISION" && isClose(o) && r.cites(field(o, "Cites"), id) {
			return true
		}
	}
	return false
}

// deadline returns the check-in deadline the holder's latest entry sets, if
// any (D1): under 0.2 that entry's Check in by replaces the ledger's
// interval, and an entry without the field returns the claim to it.
func (r rules) deadline(latest entry.Entry) (time.Time, bool) {
	if !r.v02 {
		return time.Time{}, false
	}
	v, ok := latest.Fields["Check in by"]
	// E10 allows the field only on a CLAIM or STATUS (RV72-3).
	if !ok || (latest.Type != "CLAIM" && latest.Type != "STATUS") {
		return time.Time{}, false
	}
	// A duration counts from the entry's posting time, its Time, when it
	// has one (the maintainer's decision of 2026-11-26 on PX72-8).
	posted, _ := entryTime(latest)
	t, err := entry.CheckInByDeadlineFrom(v, field(latest, "Entry ID"), posted)
	return t, err == nil
}

// bareVerdict02 attributes a CHECK's bare verdict under 0.2 (D7): to every
// assertion of every cited OUTCOME and STATUS that holds assertions, or,
// when the CHECK has a Covers, to the assertions it names. It records the
// verdicts and returns the problems.
func bareVerdict02(ch entry.Entry, id, word string, holders []string, byID map[string]indexed, allIDs map[string]bool, verdicts map[string]map[string]string) []string {
	var problems []string
	set := func(ref string) {
		if verdicts[id] == nil {
			verdicts[id] = map[string]string{}
		}
		verdicts[id][ref] = word
	}
	covers, hasCovers := ch.Fields["Covers"]
	if !hasCovers {
		if len(holders) == 0 {
			return []string{fmt.Sprintf("check %s: its verdict is %s, but its Cites name no OUTCOME or STATUS that holds assertions, so the verdict cannot be attributed", id, word)}
		}
		for _, h := range holders {
			for _, a := range byID[h].e.Assertions {
				set(fmt.Sprintf("%s#%d", h, a.N))
			}
		}
		return nil
	}
	refs, ok := entry.ParseCovers(covers)
	if !ok {
		return []string{fmt.Sprintf("check %s: its Covers %q is not a list of assertions, so the verdict cannot be attributed", id, strings.TrimSpace(covers))}
	}
	isHolder := map[string]bool{}
	for _, h := range holders {
		isHolder[h] = true
	}
	for _, ref := range refs {
		target := ref.Entry
		if target == "" {
			if len(holders) != 1 {
				problems = append(problems, fmt.Sprintf("check %s: its Covers names assertion %d without its entry, but its Cites do not name exactly one OUTCOME or STATUS that holds assertions, so the verdict cannot be attributed", id, ref.N))
				continue
			}
			target = holders[0]
		}
		if !isHolder[target] {
			if _, in := byID[target]; !in && !allIDs[target] && citesToken(ch.Fields["Cites"], target) {
				continue // cited, but on another ledger: it cannot be read here (PX72-5)
			}
			problems = append(problems, fmt.Sprintf("check %s: its Covers names %s, which it does not cite as an OUTCOME or STATUS that holds assertions", id, target))
			continue
		}
		has := false
		for _, a := range byID[target].e.Assertions {
			if a.N == ref.N {
				has = true
			}
		}
		if !has {
			problems = append(problems, fmt.Sprintf("check %s: its Covers names assertion %d of %s, which has %d assertions", id, ref.N, target, len(byID[target].e.Assertions)))
			continue
		}
		set(fmt.Sprintf("%s#%d", target, ref.N))
	}
	return problems
}

// lastEntryBefore returns the Entry ID of the task's last entry before the
// marker, or "" when it has none.
func lastEntryBefore(state *State, task string, markerPos int) string {
	last := ""
	for _, k := range state.Kept {
		if k.pos < markerPos && field(k.e, "Task ID") == task {
			last = field(k.e, "Entry ID")
		}
	}
	return last
}

// citesToken reports whether a Cites value names id as a whole token.
func citesToken(value, id string) bool {
	for _, tok := range strings.FieldsFunc(value, func(c rune) bool { return c == ',' || c == ';' }) {
		if strings.TrimSpace(tok) == id {
			return true
		}
	}
	return false
}

// coveredSet returns, under 0.2, the assertions a CHECK's Covers names, as
// "<entry ID>#<n>", with an unqualified number read against the one cited
// entry that holds assertions; ok is false when the CHECK has no Covers or
// it cannot be read.
func coveredSet(ch entry.Entry, holders []string) (map[string]bool, bool) {
	v, has := ch.Fields["Covers"]
	if !has {
		return nil, false
	}
	refs, ok := entry.ParseCovers(v)
	if !ok {
		return nil, false
	}
	set := map[string]bool{}
	for _, r := range refs {
		target := r.Entry
		if target == "" {
			if len(holders) != 1 {
				continue
			}
			target = holders[0]
		}
		set[fmt.Sprintf("%s#%d", target, r.N)] = true
	}
	return set, true
}

// carryRef is one assertion a carry-forward names, and the text that named it.
type carryRef struct {
	n     int
	entry string
	text  string
}

// carryRefs02 reads the assertions a carry-forward's verdict names. The
// token after `of` is read past Markdown wrapping (backticks, emphasis,
// quotes, brackets), and its entry ID ends at the first character that is not
// part of one, so `…Z!` and `…Z's` name `…Z` (PX72-24, CG72-4). A token that
// does not look like an entry ID names no assertion. One that looks like an
// ID but is not well formed (`…Z-1`, a short time), or a number that cannot
// be read (PX72-25), is malformed: it names nothing the check can read, and
// the reason says which (PX72-28). Each malformed reference is listed once,
// whatever wrapping or punctuation surrounds its token and whatever the case
// of the word "assertion" (PX72-26, PX72-29).
// malformedRef is a carry-forward reference the check cannot read, with the
// reason.
type malformedRef struct{ text, why string }

func carryRefs02(verdict string) (refs []carryRef, malformed []malformedRef) {
	seen := map[string]bool{}
	for _, m := range carryRefRe.FindAllStringSubmatch(verdict, -1) {
		token := strings.TrimLeft(m[2], "`*_([\"'“‘")
		if !idShapeRe.MatchString(token) {
			continue
		}
		digits := carryNumRe.FindAllString(m[1], -1)
		bad := func(why string) {
			key := strings.Join(digits, ",") + "|" + strings.TrimRight(token, ".,;:!?)]}`*_\"'”’")
			if !seen[key] {
				seen[key] = true
				malformed = append(malformed, malformedRef{m[0], why})
			}
		}
		id := carryIDRe.FindStringSubmatch(token)
		if id == nil {
			bad("which is not a well-formed entry ID")
			continue
		}
		var ns []int
		for _, d := range digits {
			n, err := strconv.Atoi(d)
			if err != nil {
				ns = nil
				break
			}
			ns = append(ns, n)
		}
		if ns == nil {
			bad("which has an assertion number that cannot be read")
			continue
		}
		for _, n := range ns {
			refs = append(refs, carryRef{n, id[1], m[0]})
		}
	}
	return refs, malformed
}

// carried02 returns the assertions of OUTCOME e (Entry ID id) that a 0.2
// carry-forward CHECK carries: what its Covers names when it has one; else
// what its verdict names; nothing when it names assertions only by malformed
// IDs; and every assertion when it names none (D7 (a)).
func carried02(ch entry.Entry, verdict string, e entry.Entry, id string) map[int]bool {
	out := map[int]bool{}
	if covered, ok := coveredSet(ch, []string{id}); ok {
		for _, a := range e.Assertions {
			if covered[fmt.Sprintf("%s#%d", id, a.N)] {
				out[a.N] = true
			}
		}
		return out
	}
	refs, malformed := carryRefs02(verdict)
	if len(refs) == 0 && len(malformed) == 0 {
		for _, a := range e.Assertions {
			out[a.N] = true
		}
		return out
	}
	for _, r := range refs {
		if r.entry == id {
			out[r.n] = true
		}
	}
	return out
}

// carryForwardProblems02 returns, once per carry-forward CHECK whether or not
// anything it cites is overtaken (PX72-20): each assertion named by a
// malformed ID (PX72-3, CG72-3), and each reference its Covers leaves out
// (PX72-16).
func carryForwardProblems02(kept []indexed) []string {
	var problems []string
	byID := map[string]indexed{}
	for _, k := range kept {
		byID[field(k.e, "Entry ID")] = k
	}
	for _, ch := range kept {
		if ch.e.Type != "CHECK" {
			continue
		}
		verdict := verdictOf(ch.e)
		if verdict == "" || !carriedForwardRe.MatchString(verdict) {
			continue
		}
		id := field(ch.e, "Entry ID")
		refs, malformed := carryRefs02(verdict)
		for _, m := range malformed {
			problems = append(problems, fmt.Sprintf("check %s: its carry-forward names %q, %s, so it carries nothing for it", id, m.text, m.why))
		}
		var holders []string
		for _, tok := range strings.FieldsFunc(field(ch.e, "Cites"), func(c rune) bool { return c == ',' || c == ';' }) {
			if o, ok := byID[strings.TrimSpace(tok)]; ok && entry.AssertionHolder(o.e) {
				holders = append(holders, strings.TrimSpace(tok))
			}
		}
		if covered, ok := coveredSet(ch.e, holders); ok {
			for _, r := range refs {
				if !covered[fmt.Sprintf("%s#%d", r.entry, r.n)] {
					problems = append(problems, fmt.Sprintf("check %s: its carry-forward names assertion %d of %s, which its Covers leaves out", id, r.n, r.entry))
				}
			}
		}
	}
	return problems
}
