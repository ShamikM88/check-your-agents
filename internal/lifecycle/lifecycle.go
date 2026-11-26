// Package lifecycle computes the state of every claim in an exported ledger
// and compares it with an expected-state file, format 1 or format 2.
//
// The input is an exported ledger: every entry carries a Time. Entries whose
// Time is after the expected file's as_of time are ignored, so the state is
// computed as of that time. A missing or invalid Time, an invalid as_of or a
// malformed stale_interval is an input error, reported as a problem; nothing
// defaults to fresh.
//
// Claim states: open, released (the holder's RELEASE), closed (the holder's
// OUTCOME), superseded (a later CLAIM names it in Supersedes) or stale (still
// open, with no entry from its holder within the stale interval before the
// as-of time). Precedence: superseded, then released, then closed, then
// stale, then open.
//
// Stale results: assertions "<entry ID>#<n>" whose OUTCOME head commit is
// older than a later entry's head commit for the same task, and that no CHECK
// carries forward. A CHECK carries a result forward only with a verdict of
// the form "carried forward: <reason>" (the protocol's template); it carries
// forward only the assertions it names ("assertion N of <entry ID>"), and
// every assertion of the cited OUTCOME when it names none.
//
// Decisions: each DECISION maps to the finding IDs (owner/repo#N:prefix-n)
// its text mentions.
package lifecycle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Expected is the expected-state file, format v1 or format 2.
//
// Format 1 carries the first six fields only. Format 2 adds the last
// three, so that every protocol test case the reference ledger shows
// has an expected state: mixed evidence (assertion_levels), a CHECK
// that contradicts an assertion (checks, whose unchanged list names
// the entries the disagreement leaves as they were) and a rotation
// (rotation). A format 1 file behaves exactly as before: the format 2
// fields are ignored.
type Expected struct {
	Format          int                          `json:"format"`
	AsOf            string                       `json:"as_of"`
	StaleInterval   string                       `json:"stale_interval"`
	Claims          map[string]string            `json:"claims"`
	StaleResults    []string                     `json:"stale_results"`
	Decisions       map[string][]string          `json:"decisions"`
	AssertionLevels map[string]map[string]string `json:"assertion_levels,omitempty"`
	Checks          map[string]CheckExpectation  `json:"checks,omitempty"`
	Rotation        *Rotation                    `json:"rotation,omitempty"`
}

// CheckExpectation is one CHECK's expected state in a format 2 file.
type CheckExpectation struct {
	// Verdicts maps "<OUTCOME entry ID>#<assertion number>" to the
	// verdict word the CHECK's Method Verdict states: supported or
	// contradicted. A carried-forward verdict is not stated here; it is
	// expressed by stale_results, as in format 1.
	Verdicts map[string]string `json:"verdicts"`
	// Unchanged lists the entry IDs the CHECK's disagreement leaves as
	// they were. Every OUTCOME a CHECK contradicts must be listed here.
	Unchanged []string `json:"unchanged"`
}

// Rotation is the expected rotation in a format 2 file.
type Rotation struct {
	// Marker is the STATUS that closes part 1 (the ledger's own task).
	Marker string `json:"marker"`
	// Carried lists each open claim of part 1 that appears in part 2
	// with its original task ID and entry ID.
	Carried []CarryOver `json:"carried"`
}

// CarryOver is one open claim carried from part 1 to part 2.
type CarryOver struct {
	// Claim is the claim's entry ID, unchanged by the move.
	Claim string `json:"claim"`
	// Task is the claim's task ID, unchanged by the move.
	Task string `json:"task"`
	// By is the entry ID of the part-2 carry-over entry (a STATUS that
	// cites the claim).
	By string `json:"by"`
}

var (
	entryIDRe   = regexp.MustCompile(`[A-Z]{2}-[0-9]{8}T[0-9]{6}Z`)
	findingIDRe = regexp.MustCompile(`[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[0-9]+:[A-Z]{2}-[0-9]+`)
	// carriedForwardRe matches a Verdict that begins with the carry-forward
	// form "carried forward: <reason>" (the reason is non-empty). It is
	// applied only to the Method field's Verdict part, never to the whole
	// entry text, so a Note cannot inject a verdict (CG16-19).
	carriedForwardRe = regexp.MustCompile(`^\s*carried forward:\s*\S`)
	// assertionRefRe matches "assertion N of <entry ID>".
	assertionRefRe = regexp.MustCompile(`assertion (\d+) of ([A-Z]{2}-[0-9]{8}T[0-9]{6}Z)`)
	// verdictRe matches the supported and contradicted forms a CHECK's
	// Verdict can state per assertion: "assertion N (of <entry ID>)?
	// supported|contradicted". Like the carry-forward form, it is applied
	// only to the Method field's Verdict part. A carried-forward verdict
	// matches neither word and is not restated in a format 2 file; it is
	// expressed by the stale results, as in format 1.
	verdictRe = regexp.MustCompile(`assertion (\d+)(?: of ([A-Z]{2}-[0-9]{8}T[0-9]{6}Z))? (supported|contradicted)\b`)
	// bareVerdictRe matches a Verdict that is only the word the protocol's
	// template gives, "supported" or "contradicted".
	bareVerdictRe = regexp.MustCompile(`^\s*(supported|contradicted)\b`)
	// assertionWordRe finds every mention of an assertion in a Verdict.
	assertionWordRe = regexp.MustCompile(`(?i)\bassertions?\b`)
)

func field(e entry.Entry, name string) string { return e.Fields[name] }

// verdictOf returns the text of a CHECK's Method field after
// "**Verdict:**". The carry-forward form and the assertion references are
// read only from here, so free text elsewhere in the entry (a Note, say)
// cannot inject a verdict.
func verdictOf(e entry.Entry) string {
	m := strings.TrimSpace(field(e, "Method"))
	i := strings.Index(m, "**Verdict:**")
	if i < 0 {
		return ""
	}
	return m[i+len("**Verdict:**"):]
}

func entryTime(e entry.Entry) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(field(e, "Time")))
	return t, err == nil
}

// after reports whether the line appears later in the file than the claim.
type indexed struct {
	pos int
	e   entry.Entry
}

// State is a ledger's computed state as of a time: the claim states,
// the stale results, the finding IDs each DECISION covers, and the
// parts a format 2 expected-state file compares. Problems carries the
// computed-input problems the format 2 sections report (a CHECK verdict
// that cannot be attributed to an OUTCOME, say); a format 1 comparison
// ignores them, so its behaviour is unchanged.
type State struct {
	Claims          map[string]string
	StaleResults    []string
	Decisions       map[string][]string
	AssertionLevels map[string]map[string]string // OUTCOME entry ID -> assertion number -> level
	CheckVerdicts   map[string]map[string]string // CHECK entry ID -> "<OUTCOME>#<n>" -> supported|contradicted
	Problems        []string
	Kept            []indexed // entries at or before as_of, in file order
}

func (s *State) entryByID(id string) (indexed, bool) {
	for _, k := range s.Kept {
		if field(k.e, "Entry ID") == id {
			return k, true
		}
	}
	return indexed{}, false
}

// computeCheckVerdicts reads each CHECK's supported and contradicted
// verdicts from the Method field's Verdict part only — the same trust
// boundary as the carry-forward logic, so free text elsewhere in the
// entry cannot inject a verdict. Without an explicit "of <entry ID>",
// an assertion is attributed to the single OUTCOME among the CHECK's
// Cites; a verdict that cannot be attributed, or that names an
// assertion the OUTCOME does not have, is a problem.
func computeCheckVerdicts(kept []indexed, r rules) (map[string]map[string]string, []string) {
	verdicts := map[string]map[string]string{}
	var problems []string
	byID := map[string]indexed{}
	for _, k := range kept {
		byID[field(k.e, "Entry ID")] = k
	}
	for _, ch := range kept {
		if ch.e.Type != "CHECK" {
			continue
		}
		id := field(ch.e, "Entry ID")
		v := verdictOf(ch.e)
		if v == "" {
			continue
		}
		// The entries a verdict can speak for: the cited OUTCOMEs, and under
		// 0.2 every cited OUTCOME and STATUS that holds assertions (D7).
		citedOutcomes := func() []string {
			var cited []string
			seen := map[string]bool{}
			for _, tok := range strings.FieldsFunc(field(ch.e, "Cites"), func(c rune) bool { return c == ',' || c == ';' }) {
				tok = strings.TrimSpace(tok)
				o, ok := byID[tok]
				if !ok {
					continue
				}
				if r.v02 {
					// As E11 reads it: an OUTCOME or STATUS that holds
					// assertions, each counted once (RV71-2).
					if entry.AssertionHolder(o.e) && !seen[tok] {
						seen[tok] = true
						cited = append(cited, tok)
					}
				} else if o.e.Type == "OUTCOME" {
					cited = append(cited, tok)
				}
			}
			return cited
		}
		holderWord := "OUTCOME"
		if r.v02 {
			holderWord = "OUTCOME or STATUS that holds assertions"
		}
		matches := r.verdict.FindAllStringSubmatch(v, -1)
		if len(matches) == 0 {
			if carriedForwardRe.MatchString(v) {
				continue
			}
			bare := bareVerdictRe.FindStringSubmatch(v)
			if bare == nil {
				problems = append(problems, fmt.Sprintf("check %s: its verdict is not in a recognised form (assertion N [of <entry ID>] supported|contradicted, a bare supported|contradicted, or carried forward: <reason>)", id))
				continue
			}
			// A bare verdict is the whole verdict, not a prefix: a mention of
			// an assertion after it is a clause that is not in a recognised
			// form, and must not be accepted behind the bare word.
			if assertionWordRe.MatchString(v) {
				problems = append(problems, fmt.Sprintf("check %s: part of its verdict is not in a recognised form (a bare verdict cannot be followed by a clause about an assertion)", id))
				continue
			}
			// Under 0.2 a bare verdict speaks for every assertion of every
			// cited OUTCOME and STATUS, or for the assertions its Covers
			// names (D7).
			if r.v02 {
				problems = append(problems, bareVerdict02(ch.e, id, bare[1], citedOutcomes(), byID, verdicts)...)
				continue
			}
			// A bare verdict speaks for every assertion of the one OUTCOME
			// the CHECK cites, as a carry-forward does.
			cited := citedOutcomes()
			if len(cited) != 1 {
				problems = append(problems, fmt.Sprintf("check %s: its verdict is %s, but its Cites do not name exactly one OUTCOME, so the verdict cannot be attributed", id, bare[1]))
				continue
			}
			if verdicts[id] == nil {
				verdicts[id] = map[string]string{}
			}
			for _, a := range byID[cited[0]].e.Assertions {
				verdicts[id][fmt.Sprintf("%s#%d", cited[0], a.N)] = bare[1]
			}
			continue
		}
		// One recognised clause must not vouch for the rest of the field:
		// every mention of an assertion in the Verdict must belong to a
		// recognised clause, so a malformed clause next to a valid one is
		// reported and cannot be silently ignored.
		if len(assertionWordRe.FindAllString(v, -1)) > len(matches) {
			problems = append(problems, fmt.Sprintf("check %s: part of its verdict is not in a recognised form (every mention of an assertion must read assertion N [of <entry ID>] supported|contradicted)", id))
		}
		for _, m := range matches {
			n, _ := strconv.Atoi(m[1])
			outcomeID := m[2]
			if outcomeID == "" {
				cited := citedOutcomes()
				if len(cited) == 1 {
					outcomeID = cited[0]
				} else {
					problems = append(problems, fmt.Sprintf("check %s: its verdict names assertion %d but its Cites do not name exactly one %s, so the verdict cannot be attributed", id, n, holderWord))
					continue
				}
			}
			o, ok := byID[outcomeID]
			if !ok && r.v02 && citesToken(field(ch.e, "Cites"), outcomeID) {
				// Cited, but on another ledger: it cannot be read here, as
				// for Covers (CG72-2).
				continue
			}
			if !ok || (o.e.Type != "OUTCOME" && !(r.v02 && entry.AssertionHolder(o.e))) {
				problems = append(problems, fmt.Sprintf("check %s: its verdict names %s, which is not an %s in the ledger", id, outcomeID, holderWord))
				continue
			}
			has := false
			for _, a := range o.e.Assertions {
				if a.N == n {
					has = true
				}
			}
			if !has {
				problems = append(problems, fmt.Sprintf("check %s: its verdict names assertion %d of %s, which has %d assertions", id, n, outcomeID, len(o.e.Assertions)))
				continue
			}
			if r.v02 {
				// Covers limits the verdict to the assertions it names (D7):
				// a verdict on one it leaves out is a problem (PX72-4).
				if covered, ok := coveredSet(ch.e, citedOutcomes()); ok && !covered[fmt.Sprintf("%s#%d", outcomeID, n)] {
					problems = append(problems, fmt.Sprintf("check %s: its verdict names assertion %d of %s, which its Covers leaves out", id, n, outcomeID))
					continue
				}
			}
			if verdicts[id] == nil {
				verdicts[id] = map[string]string{}
			}
			verdicts[id][fmt.Sprintf("%s#%d", outcomeID, n)] = m[3]
		}
	}
	return verdicts, problems
}

// Compute returns the state of every claim, the stale results, and the
// finding IDs each DECISION covers, all as of the as_of time. Entries whose
// Time is after as_of are ignored. It returns an error when the input is
// malformed: an invalid as_of, a malformed stale_interval, or an entry whose
// Time is missing or invalid (an exported ledger carries Time on every
// entry).
func Compute(entries []entry.Entry, asOf, staleInterval string) (map[string]string, []string, map[string][]string, error) {
	st, err := ComputeState(entries, asOf, staleInterval)
	if err != nil {
		return nil, nil, nil, err
	}
	return st.Claims, st.StaleResults, st.Decisions, nil
}

// ComputeState computes everything an expected-state file can compare:
// the claim states, the stale results, the decisions, and the format 2
// sections (assertion levels, CHECK verdicts, and the kept entries the
// rotation comparison walks). It applies the same input rules as
// Compute and returns the same errors.
func ComputeState(entries []entry.Entry, asOf, staleInterval string) (*State, error) {
	return computeState(entries, asOf, staleInterval, rulesFor(""))
}

// ComputeStateFor is ComputeState for the given protocol version. Under
// 0.2 (#68): a DECISION close closes the claims it cites (D3), the holder's
// latest Check in by replaces the stale interval (D1), short finding IDs
// count (D10), IDs are compared whole (D11), and a CHECK's bare verdict
// covers every cited OUTCOME and STATUS, or what its Covers names (D7).
func ComputeStateFor(entries []entry.Entry, asOf, staleInterval string, p entry.Protocol) (*State, error) {
	return computeState(entries, asOf, staleInterval, rulesFor(p))
}

func computeState(entries []entry.Entry, asOf, staleInterval string, r rules) (*State, error) {
	claims := map[string]string{}
	decisions := map[string][]string{}

	asOfTime, err := time.Parse(time.RFC3339, strings.TrimSpace(asOf))
	if err != nil {
		return nil, fmt.Errorf("as_of %q is not a valid RFC3339 time", asOf)
	}
	interval, err := time.ParseDuration(strings.TrimSpace(staleInterval))
	if err != nil {
		if strings.TrimSpace(staleInterval) == "" {
			interval = 24 * time.Hour // the protocol's proposed default
		} else {
			return nil, fmt.Errorf("stale_interval %q is not a valid duration", staleInterval)
		}
	}

	// The input is an exported ledger: every entry carries a valid Time.
	// Entries after as_of are ignored, so the state is computed as of as_of.
	var kept []entry.Entry
	for _, e := range entries {
		t, ok := entryTime(e)
		if !ok {
			return nil, fmt.Errorf("line %d: entry %s (%s) has a missing or invalid Time; an exported ledger carries Time on every entry",
				e.Line, field(e, "Entry ID"), e.Type)
		}
		if t.After(asOfTime) {
			continue
		}
		kept = append(kept, e)
	}

	byTask := map[string][]indexed{}
	var keptIndexed []indexed
	for i, e := range kept {
		byTask[e.Fields["Task ID"]] = append(byTask[e.Fields["Task ID"]], indexed{i, e})
		keptIndexed = append(keptIndexed, indexed{i, e})
	}

	// Decisions: finding IDs mentioned anywhere in the entry text.
	for _, e := range kept {
		if e.Type != "DECISION" {
			continue
		}
		seen := map[string]bool{}
		var ids []string
		for _, id := range r.findingIDs(e.Text) {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		decisions[field(e, "Entry ID")] = ids
	}

	for ci, c := range kept {
		if c.Type != "CLAIM" {
			continue
		}
		id := field(c, "Entry ID")
		task := field(c, "Task ID")
		state := "open"

		superseded, released, closed := false, false, false
		for _, o := range byTask[task] {
			if o.pos <= ci {
				continue
			}
			switch o.e.Type {
			case "CLAIM":
				if r.cites(field(o.e, "Supersedes"), id) {
					superseded = true
				}
			case "RELEASE":
				if field(o.e, "Actor") == field(c, "Actor") {
					released = true
				}
			case "OUTCOME":
				if field(o.e, "Actor") == field(c, "Actor") {
					closed = true
				}
			}
		}

		if r.closesByDecision(kept, ci, id) {
			closed = true
		}

		switch {
		case superseded:
			state = "superseded"
		case released:
			state = "released"
		case closed:
			state = "closed"
		default:
			// Stale: no entry from the holder for this task, at or after the
			// claim, within the stale interval before the as-of time. Under
			// 0.2 the Check in by of the holder's latest entry, when it has
			// one, replaces the interval (D1).
			last, _ := entryTime(c)
			latest := c
			for _, o := range byTask[task] {
				if o.pos < ci || field(o.e, "Actor") != field(c, "Actor") {
					continue
				}
				if t, ok := entryTime(o.e); ok && !t.Before(last) {
					last, latest = t, o.e
				}
			}
			if d, ok := r.deadline(latest); ok {
				if asOfTime.After(d) {
					state = "stale"
				}
			} else if asOfTime.Sub(last) > interval {
				state = "stale"
			}
		}
		claims[id] = state
	}

	// Stale results: OUTCOME assertions overtaken by a newer head commit for
	// the same task, and not carried forward by a later CHECK.
	staleSet := map[string]bool{}
	var carryProblems []string
	for i, e := range kept {
		if e.Type != "OUTCOME" || len(e.Assertions) == 0 {
			continue
		}
		id := field(e, "Entry ID")
		head := strings.TrimSpace(field(e, "Head commit"))
		for _, o := range byTask[e.Fields["Task ID"]] {
			if o.pos <= i {
				continue
			}
			newHead := strings.TrimSpace(field(o.e, "Head commit"))
			if newHead == "" || newHead == head {
				continue
			}
			// A newer head commit exists for this task. Which assertions do
			// the later CHECKs that cite this OUTCOME carry forward?
			carried := map[int]bool{}
			for _, ch := range byTask[e.Fields["Task ID"]] {
				if ch.pos <= o.pos || ch.e.Type != "CHECK" {
					continue
				}
				if !r.cites(field(ch.e, "Cites"), id) {
					continue
				}
				// The carry-forward is read only from the Method field's
				// Verdict part; a Note cannot inject a verdict.
				verdict := verdictOf(ch.e)
				if verdict == "" || !carriedForwardRe.MatchString(verdict) {
					continue
				}
				// Under 0.2 a Covers limits what the carry-forward carries
				// (D7, PX72-1).
				if r.v02 {
					if covered, ok := coveredSet(ch.e, []string{id}); ok {
						for _, a := range e.Assertions {
							if covered[fmt.Sprintf("%s#%d", id, a.N)] {
								carried[a.N] = true
							}
						}
						// A reference in the verdict that Covers leaves out
						// is a problem, as for supported and contradicted
						// (PX72-16).
						for _, ref := range r.assertionRef.FindAllStringSubmatch(verdict, -1) {
							if !covered[ref[2]+"#"+ref[1]] {
								carryProblems = append(carryProblems, fmt.Sprintf("check %s: its carry-forward names assertion %s of %s, which its Covers leaves out", field(ch.e, "Entry ID"), ref[1], ref[2]))
							}
						}
						continue
					}
				}
				refs := r.assertionRef.FindAllStringSubmatch(verdict, -1)
				if len(refs) == 0 && r.v02 && unreadableRefRe.MatchString(verdict) {
					// It names an assertion by an entry ID the check cannot
					// read (`…Z-1`, say): under 0.2 it carries nothing, and
					// says so (PX72-3). A reason that only uses the word
					// "assertion" names none, so it carries all (PX72-15).
					carryProblems = append(carryProblems, fmt.Sprintf("check %s: its carry-forward names %q, which is not a well-formed entry ID, so it carries nothing", field(ch.e, "Entry ID"), unreadableRefRe.FindString(verdict)))
					continue
				}
				if len(refs) == 0 {
					// A carry-forward that names no assertion carries them all.
					for _, a := range e.Assertions {
						carried[a.N] = true
					}
					continue
				}
				for _, r := range refs {
					if r[2] != id {
						continue
					}
					n, convErr := strconv.Atoi(r[1])
					if convErr != nil {
						continue
					}
					carried[n] = true
				}
			}
			for _, a := range e.Assertions {
				if !carried[a.N] {
					staleSet[fmt.Sprintf("%s#%d", id, a.N)] = true
				}
			}
			break
		}
	}
	var staleResults []string
	for s := range staleSet {
		staleResults = append(staleResults, s)
	}
	sort.Strings(staleResults)

	// Format 2 sections: assertion levels and CHECK verdicts.
	assertionLevels := map[string]map[string]string{}
	for _, e := range kept {
		if e.Type != "OUTCOME" || len(e.Assertions) == 0 {
			continue
		}
		levels := map[string]string{}
		for _, a := range e.Assertions {
			levels[strconv.Itoa(a.N)] = a.Level
		}
		assertionLevels[field(e, "Entry ID")] = levels
	}
	checkVerdicts, verdictProblems := computeCheckVerdicts(keptIndexed, r)

	return &State{
		Claims:          claims,
		StaleResults:    staleResults,
		Decisions:       decisions,
		AssertionLevels: assertionLevels,
		CheckVerdicts:   checkVerdicts,
		Problems:        append(verdictProblems, carryProblems...),
		Kept:            keptIndexed,
	}, nil
}

// Compare computes the state from entries and returns every difference from
// exp. An empty slice means the ledger matches the expected state. Malformed
// input (an invalid as_of or stale_interval, or an entry without a valid
// Time) is returned as a single problem.
//
// A format 1 file is compared with the format 1 fields only, exactly as
// before. A format 2 file is compared with those and the format 2
// sections: assertion levels, CHECK verdicts with the entries left
// unchanged, and the rotation. Any other format value is rejected with
// a clear message.
func Compare(entries []entry.Entry, exp *Expected) []string {
	return compare(entries, exp, rulesFor(""))
}

// CompareFor is Compare for the given protocol version (#68).
func CompareFor(entries []entry.Entry, exp *Expected, p entry.Protocol) []string {
	return compare(entries, exp, rulesFor(p))
}

func compare(entries []entry.Entry, exp *Expected, r rules) []string {
	var problems []string
	if exp.Format != 1 && exp.Format != 2 {
		return []string{fmt.Sprintf("the expected-state format is %d, want 1 or 2", exp.Format)}
	}
	state, err := computeState(entries, exp.AsOf, exp.StaleInterval, r)
	if err != nil {
		return []string{err.Error()}
	}
	gotClaims, gotStale, gotDecisions := state.Claims, state.StaleResults, state.Decisions

	for id, want := range exp.Claims {
		got, ok := gotClaims[id]
		if !ok {
			problems = append(problems, fmt.Sprintf("claim %s is in the expected file but not in the ledger", id))
			continue
		}
		if got != want {
			problems = append(problems, fmt.Sprintf("claim %s: computed %s, expected %s", id, got, want))
		}
	}
	for id := range gotClaims {
		if _, ok := exp.Claims[id]; !ok {
			problems = append(problems, fmt.Sprintf("claim %s: computed %s, but the expected file says nothing", id, gotClaims[id]))
		}
	}

	gotSet := map[string]bool{}
	for _, s := range gotStale {
		gotSet[s] = true
	}
	wantSet := map[string]bool{}
	for _, s := range exp.StaleResults {
		wantSet[s] = true
		if !gotSet[s] {
			problems = append(problems, fmt.Sprintf("stale result %s is expected but not computed", s))
		}
	}
	for _, s := range gotStale {
		if !wantSet[s] {
			problems = append(problems, fmt.Sprintf("stale result %s is computed but not expected", s))
		}
	}

	for id, want := range exp.Decisions {
		got, ok := gotDecisions[id]
		if !ok {
			problems = append(problems, fmt.Sprintf("decision %s is in the expected file but not in the ledger", id))
			continue
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			problems = append(problems, fmt.Sprintf("decision %s: computed [%s], expected [%s]", id, strings.Join(got, ", "), strings.Join(want, ", ")))
		}
	}
	for id := range gotDecisions {
		if _, ok := exp.Decisions[id]; !ok {
			problems = append(problems, fmt.Sprintf("decision %s is computed but not in the expected file", id))
		}
	}

	if exp.Format == 2 {
		problems = append(problems, compareAssertionLevels(exp.AssertionLevels, state)...)
		problems = append(problems, compareChecks(exp.Checks, state)...)
		if exp.Rotation != nil {
			problems = append(problems, compareRotation(exp.Rotation, state, exp.StaleInterval, r)...)
		}
		problems = append(problems, state.Problems...)
	}
	sort.Strings(problems)
	return problems
}

// compareAssertionLevels compares each stated OUTCOME's assertion levels
// symmetrically: every OUTCOME with assertions as of as_of must be stated,
// each stated level must equal the parsed Level, and an assertion stated or
// computed on one side only is a difference.
func compareAssertionLevels(want map[string]map[string]string, state *State) []string {
	var problems []string
	for id, wantLevels := range want {
		if _, ok := state.AssertionLevels[id]; !ok {
			problems = append(problems, fmt.Sprintf("assertion levels are expected for %s, which is not an OUTCOME with assertions in the ledger", id))
			continue
		}
		got := state.AssertionLevels[id]
		for n, w := range wantLevels {
			g, ok := got[n]
			if !ok {
				problems = append(problems, fmt.Sprintf("outcome %s: assertion %s is in the expected file but not in the ledger", id, n))
				continue
			}
			if g != w {
				problems = append(problems, fmt.Sprintf("outcome %s: assertion %s: computed level %s, expected %s", id, n, g, w))
			}
		}
		for n, g := range got {
			if _, ok := wantLevels[n]; !ok {
				problems = append(problems, fmt.Sprintf("outcome %s: assertion %s has level %s, but the expected file says nothing", id, n, g))
			}
		}
	}
	for id := range state.AssertionLevels {
		if _, ok := want[id]; !ok {
			problems = append(problems, fmt.Sprintf("assertion levels of outcome %s are computed but not in the expected file", id))
		}
	}
	return problems
}

// compareChecks compares each stated CHECK's verdicts per assertion and its
// unchanged list, symmetrically: every CHECK with a supported or contradicted
// verdict as of as_of must be stated and must match, and every OUTCOME a
// CHECK contradicts must be listed in that CHECK's unchanged list. Each
// entry listed as unchanged must exist.
func compareChecks(want map[string]CheckExpectation, state *State) []string {
	var problems []string
	for id, w := range want {
		ch, ok := state.entryByID(id)
		if !ok || ch.e.Type != "CHECK" {
			problems = append(problems, fmt.Sprintf("checks: %s is in the expected file but is not a CHECK in the ledger", id))
			continue
		}
		got := state.CheckVerdicts[id]
		if got == nil {
			got = map[string]string{}
		}
		if w.Verdicts == nil {
			w.Verdicts = map[string]string{}
		}
		for ref, wantWord := range w.Verdicts {
			g, ok := got[ref]
			if !ok {
				problems = append(problems, fmt.Sprintf("check %s: verdict %s is expected but not computed", id, ref))
				continue
			}
			if g != wantWord {
				problems = append(problems, fmt.Sprintf("check %s: verdict %s: computed %s, expected %s", id, ref, g, wantWord))
			}
		}
		for ref := range got {
			if _, ok := w.Verdicts[ref]; !ok {
				problems = append(problems, fmt.Sprintf("check %s: verdict %s is computed but not expected", id, ref))
			}
		}
		unchangedSet := map[string]bool{}
		for _, u := range w.Unchanged {
			if _, ok := state.entryByID(u); !ok {
				problems = append(problems, fmt.Sprintf("check %s lists %s as unchanged, which is not in the ledger", id, u))
			}
			unchangedSet[u] = true
		}
		// Every OUTCOME the CHECK contradicts — stated or computed — must
		// be listed as unchanged: the disagreement leaves the original
		// entry as it was.
		contradicts := map[string]bool{}
		for ref, g := range got {
			if g == "contradicted" {
				contradicts[ref] = true
			}
		}
		for ref, wantWord := range w.Verdicts {
			if wantWord == "contradicted" {
				contradicts[ref] = true
			}
		}
		contradicted := map[string]bool{}
		for ref := range contradicts {
			outcomeID := ref[:strings.Index(ref, "#")]
			contradicted[outcomeID] = true
			if !unchangedSet[outcomeID] {
				problems = append(problems, fmt.Sprintf("check %s contradicts %s but does not list it as unchanged", id, outcomeID))
			}
		}
		// And the other way: only an OUTCOME the CHECK contradicts is
		// listed as unchanged.
		for _, u := range w.Unchanged {
			if _, inLedger := state.entryByID(u); inLedger && !contradicted[u] {
				problems = append(problems, fmt.Sprintf("check %s lists %s as unchanged, but it does not contradict %s", id, u, u))
			}
		}
	}
	for id := range state.CheckVerdicts {
		if _, ok := want[id]; !ok {
			problems = append(problems, fmt.Sprintf("check %s has verdicts but is not in the expected file", id))
		}
	}
	return problems
}

// compareRotation checks that each open claim of part 1 appears in part 2
// with its original task ID and entry ID. The marker is the STATUS that
// closes part 1; each carried claim must be open (or stale — a stale claim
// is still an open task) at the marker's time and appear before it, and
// its carry-over entry must be a STATUS after the marker with the same
// task ID that cites the claim. Completeness: every claim open or stale
// at the marker's time before the marker (except on the marker's own
// task) must be carried.
func compareRotation(rot *Rotation, state *State, staleInterval string, r rules) []string {
	var problems []string
	marker, ok := state.entryByID(rot.Marker)
	if !ok || marker.e.Type != "STATUS" {
		problems = append(problems, fmt.Sprintf("rotation: marker %s is not a STATUS in the ledger", rot.Marker))
		return problems
	}
	if !strings.HasPrefix(field(marker.e, "Task ID"), "ledger:") {
		problems = append(problems, fmt.Sprintf("rotation: marker %s is on task %s, not on a ledger: task (a STATUS on a work task cannot close part 1)", rot.Marker, field(marker.e, "Task ID")))
		return problems
	}
	markerTime, ok := entryTime(marker.e)
	if !ok {
		// ComputeState has already rejected entries without a valid
		// Time; this cannot be reached with a kept marker.
		problems = append(problems, fmt.Sprintf("rotation: marker %s has a missing or invalid Time", rot.Marker))
		return problems
	}
	// The state at the marker comes from the entries up to and including
	// the marker only, so a later entry whose exported Time was altered to
	// precede the marker cannot change it.
	var kept []entry.Entry
	for _, k := range state.Kept {
		if k.pos <= marker.pos {
			kept = append(kept, k.e)
		}
	}
	atMarker, err := computeState(kept, markerTime.Format(time.RFC3339), staleInterval, r)
	if err != nil {
		problems = append(problems, fmt.Sprintf("rotation: %v", err))
		return problems
	}

	carried := map[string]bool{}
	for _, c := range rot.Carried {
		carried[c.Claim] = true
		claim, ok := state.entryByID(c.Claim)
		if !ok || claim.e.Type != "CLAIM" {
			problems = append(problems, fmt.Sprintf("rotation: carried claim %s is not a CLAIM in the ledger", c.Claim))
			continue
		}
		if claim.pos >= marker.pos {
			problems = append(problems, fmt.Sprintf("rotation: carried claim %s appears after the marker", c.Claim))
			continue
		}
		if field(claim.e, "Task ID") != c.Task {
			problems = append(problems, fmt.Sprintf("rotation: claim %s has task %s, expected %s", c.Claim, field(claim.e, "Task ID"), c.Task))
		}
		st, isClaim := atMarker.Claims[c.Claim]
		if !isClaim || (st != "open" && st != "stale") {
			stateWord := "absent"
			if isClaim {
				stateWord = st
			}
			problems = append(problems, fmt.Sprintf("rotation: claim %s is not open at the marker (state %s)", c.Claim, stateWord))
		}
		by, ok := state.entryByID(c.By)
		if !ok || by.e.Type != "STATUS" {
			problems = append(problems, fmt.Sprintf("rotation: carry-over %s is not a STATUS in the ledger", c.By))
			continue
		}
		if by.pos <= marker.pos {
			problems = append(problems, fmt.Sprintf("rotation: carry-over %s does not appear after the marker", c.By))
			continue
		}
		if field(by.e, "Task ID") != c.Task {
			problems = append(problems, fmt.Sprintf("rotation: carry-over %s has task %s, expected %s", c.By, field(by.e, "Task ID"), c.Task))
		}
		if field(by.e, "Actor") != field(claim.e, "Actor") {
			problems = append(problems, fmt.Sprintf("rotation: carry-over %s is by %q, but claim %s is by %q: the actor differs", c.By, field(by.e, "Actor"), c.Claim, field(claim.e, "Actor")))
		}
		if !r.v02 {
			if !strings.Contains(field(by.e, "Cites"), c.Claim) {
				problems = append(problems, fmt.Sprintf("rotation: carry-over %s does not cite the claim %s", c.By, c.Claim))
			}
		} else {
			// Under 0.2 it cites the claim, the task's last entry before the
			// marker, or both (D5).
			last := lastEntryBefore(state, c.Task, marker.pos)
			if !r.cites(field(by.e, "Cites"), c.Claim) && (last == "" || !r.cites(field(by.e, "Cites"), last)) {
				problems = append(problems, fmt.Sprintf("rotation: carry-over %s cites neither the claim %s nor the task's last entry before the marker, %s", c.By, c.Claim, valueOrDash(last)))
			}
		}
	}
	markerTask := field(marker.e, "Task ID")
	for _, k := range state.Kept {
		if k.e.Type != "CLAIM" || k.pos >= marker.pos {
			continue
		}
		if field(k.e, "Task ID") == markerTask {
			continue // the ledger's own task is not a carried task
		}
		id := field(k.e, "Entry ID")
		st, isClaim := atMarker.Claims[id]
		if !isClaim || (st != "open" && st != "stale") {
			continue
		}
		if !carried[id] {
			problems = append(problems, fmt.Sprintf("rotation: claim %s is open at the marker but is not carried over", id))
		}
	}
	return problems
}

// FileOptions controls a comparison of a ledger with an expected-state file.
type FileOptions struct {
	// Protocol is the ledger protocol version to check against. The empty
	// value means protocol 0.1: read it with Protocol.Effective. Under 0.2 the
	// rules of ComputeStateFor apply (#68).
	Protocol entry.Protocol
}

// CheckFile reads the ledger and the expected-state file and returns the
// differences, if any, against protocol 0.1.
func CheckFile(ledgerPath, expectedPath string) ([]string, error) {
	return CheckFileWithOptions(ledgerPath, expectedPath, FileOptions{})
}

// CheckFileWithOptions reads the ledger and the expected-state file and
// returns the differences, if any, for the selected protocol version: 0.1,
// or 0.2 with the rules CompareFor applies (#68).
func CheckFileWithOptions(ledgerPath, expectedPath string, opt FileOptions) ([]string, error) {
	ledgerBytes, err := os.ReadFile(ledgerPath)
	if err != nil {
		return nil, err
	}
	expectedBytes, err := os.ReadFile(expectedPath)
	if err != nil {
		return nil, err
	}
	exp, err := ParseExpected(expectedBytes)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", expectedPath, err)
	}
	return CompareFor(entry.Parse(string(ledgerBytes)), exp, opt.Protocol), nil
}

// ParseExpected decodes an expected-state file. A format 1 file is read as
// it always was, ignoring fields it does not know. A format 2 file is
// read strictly: an unknown or misspelt section is an error, so a section
// left out by mistake cannot silently skip its comparison.
func ParseExpected(b []byte) (*Expected, error) {
	var head struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		return nil, err
	}
	var exp Expected
	if head.Format == 2 {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&exp); err != nil {
			return nil, err
		}
		return &exp, nil
	}
	if err := json.Unmarshal(b, &exp); err != nil {
		return nil, err
	}
	return &exp, nil
}
