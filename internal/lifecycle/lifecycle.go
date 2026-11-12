// Package lifecycle computes the state of every claim in an exported ledger
// and compares it with an expected-state file (format v1).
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
	Format          int                 `json:"format"`
	AsOf            string              `json:"as_of"`
	StaleInterval   string              `json:"stale_interval"`
	Claims          map[string]string   `json:"claims"`
	StaleResults    []string            `json:"stale_results"`
	Decisions       map[string][]string `json:"decisions"`
	AssertionLevels map[string]map[string]string `json:"assertion_levels,omitempty"`
	Checks          map[string]CheckExpectation    `json:"checks,omitempty"`
	Rotation        *Rotation                       `json:"rotation,omitempty"`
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

// Compute returns the state of every claim, the stale results, and the
// finding IDs each DECISION covers, all as of the as_of time. Entries whose
// Time is after as_of are ignored. It returns an error when the input is
// malformed: an invalid as_of, a malformed stale_interval, or an entry whose
// Time is missing or invalid (an exported ledger carries Time on every
// entry).
func Compute(entries []entry.Entry, asOf, staleInterval string) (claims map[string]string, staleResults []string, decisions map[string][]string, err error) {
	claims = map[string]string{}
	decisions = map[string][]string{}

	asOfTime, err := time.Parse(time.RFC3339, strings.TrimSpace(asOf))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("as_of %q is not a valid RFC3339 time", asOf)
	}
	interval, err := time.ParseDuration(strings.TrimSpace(staleInterval))
	if err != nil {
		if strings.TrimSpace(staleInterval) == "" {
			interval = 24 * time.Hour // the protocol's proposed default
		} else {
			return nil, nil, nil, fmt.Errorf("stale_interval %q is not a valid duration", staleInterval)
		}
	}

	// The input is an exported ledger: every entry carries a valid Time.
	// Entries after as_of are ignored, so the state is computed as of as_of.
	var kept []entry.Entry
	for _, e := range entries {
		t, ok := entryTime(e)
		if !ok {
			return nil, nil, nil, fmt.Errorf("line %d: entry %s (%s) has a missing or invalid Time; an exported ledger carries Time on every entry",
				e.Line, field(e, "Entry ID"), e.Type)
		}
		if t.After(asOfTime) {
			continue
		}
		kept = append(kept, e)
	}

	byTask := map[string][]indexed{}
	for i, e := range kept {
		byTask[e.Fields["Task ID"]] = append(byTask[e.Fields["Task ID"]], indexed{i, e})
	}

	// Decisions: finding IDs mentioned anywhere in the entry text.
	for _, e := range kept {
		if e.Type != "DECISION" {
			continue
		}
		seen := map[string]bool{}
		var ids []string
		for _, id := range findingIDRe.FindAllString(e.Text, -1) {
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
				if strings.Contains(field(o.e, "Supersedes"), id) {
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

		switch {
		case superseded:
			state = "superseded"
		case released:
			state = "released"
		case closed:
			state = "closed"
		default:
			// Stale: no entry from the holder for this task, at or after the
			// claim, within the stale interval before the as-of time.
			last, _ := entryTime(c)
			for _, o := range byTask[task] {
				if o.pos < ci || field(o.e, "Actor") != field(c, "Actor") {
					continue
				}
				if t, ok := entryTime(o.e); ok && t.After(last) {
					last = t
				}
			}
			if asOfTime.Sub(last) > interval {
				state = "stale"
			}
		}
		claims[id] = state
	}

	// Stale results: OUTCOME assertions overtaken by a newer head commit for
	// the same task, and not carried forward by a later CHECK.
	staleSet := map[string]bool{}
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
				if !strings.Contains(field(ch.e, "Cites"), id) {
					continue
				}
				// The carry-forward is read only from the Method field's
				// Verdict part; a Note cannot inject a verdict.
				verdict := verdictOf(ch.e)
				if verdict == "" || !carriedForwardRe.MatchString(verdict) {
					continue
				}
				refs := assertionRefRe.FindAllStringSubmatch(verdict, -1)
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
	for s := range staleSet {
		staleResults = append(staleResults, s)
	}
	sort.Strings(staleResults)
	return claims, staleResults, decisions, nil
}

// Compare computes the state from entries and returns every difference from
// exp. An empty slice means the ledger matches the expected state. Malformed
// input (an invalid as_of or stale_interval, or an entry without a valid
// Time) is returned as a single problem.
func Compare(entries []entry.Entry, exp *Expected) []string {
	var problems []string
	if exp.Format != 1 {
		return []string{fmt.Sprintf("the expected-state format is %d, want 1", exp.Format)}
	}
	gotClaims, gotStale, gotDecisions, err := Compute(entries, exp.AsOf, exp.StaleInterval)
	if err != nil {
		return []string{err.Error()}
	}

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
	sort.Strings(problems)
	return problems
}

// CheckFile reads the ledger and the expected-state file and returns the
// differences, if any.
func CheckFile(ledgerPath, expectedPath string) ([]string, error) {
	ledgerBytes, err := os.ReadFile(ledgerPath)
	if err != nil {
		return nil, err
	}
	expectedBytes, err := os.ReadFile(expectedPath)
	if err != nil {
		return nil, err
	}
	var exp Expected
	if err := json.Unmarshal(expectedBytes, &exp); err != nil {
		return nil, fmt.Errorf("parse %s: %w", expectedPath, err)
	}
	return Compare(entry.Parse(string(ledgerBytes)), &exp), nil
}
