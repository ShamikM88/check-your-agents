package entry

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The protocol 0.2 entry rules (#67). Each applies only when a ledger is read
// as 0.2; a 0.1 ledger is checked as before.
//
//	E10 Check in by (D1)   E11 Covers (D7)
//
// D11's Entry ID suffix changes E2 and E9 under 0.2.

// EntryIDPattern02 is the 0.2 Entry ID form: the 0.1 form, optionally followed
// by a suffix of -2 or more (D11). -1 and a leading zero are not suffixes.
//
// The longer alternative comes first: Go takes the first alternative that
// matches, so `[2-9]` first would stop `-20` at `-2` where nothing follows
// the ID (RV71-1).
const EntryIDPattern02 = `[A-Z]{2}-[0-9]{8}T[0-9]{6}Z(?:-(?:[1-9][0-9]+|[2-9]))?`

var (
	entryID02FullRe = regexp.MustCompile(`^` + EntryIDPattern02 + `$`)
	checkInTimeRe   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	checkInDurRe    = regexp.MustCompile(`^([1-9][0-9]*) (minutes?|hours?|days?)$`)
	coverItemRe     = regexp.MustCompile(`^assertions? ([1-9][0-9]*(?:(?:, and |, | and )[1-9][0-9]*)*)(?: of (` + EntryIDPattern02 + `))?`)
	coverSepRe      = regexp.MustCompile(`^(?:, and |, | and )`)
	coverNumSepRe   = regexp.MustCompile(`, and |, | and `)
)

// WellFormedID reports whether id is a well-formed Entry ID under protocol p:
// the 0.1 form, or under 0.2 that form with a suffix of -2 or more.
func WellFormedID(id string, p Protocol) bool {
	if p.Effective() == Protocol02 {
		return entryID02FullRe.MatchString(id)
	}
	return entryIDFullRe.MatchString(id)
}

// IDTime returns the UTC time an Entry ID names, suffix or not.
func IDTime(id string) (time.Time, bool) {
	if len(id) < 18 || !entryID02FullRe.MatchString(id) {
		return time.Time{}, false
	}
	t, err := time.Parse("20060102T150405", id[3:18])
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// CheckInByDeadline reads a Check in by value (D1): a UTC time such as
// 2026-11-24T18:00:00Z, or a whole positive number of minutes, hours or days
// counted from the entry's Entry ID time. A time before the entry's own
// time is refused. Nothing may follow the value.
func CheckInByDeadline(value, entryID string) (time.Time, error) {
	return CheckInByDeadlineFrom(value, entryID, time.Time{})
}

// CheckInByDeadlineFrom is CheckInByDeadline with the entry's posting time:
// when posted is not zero, a duration counts from it, not from the Entry ID
// time, which can be earlier (the maintainer's decision of 2026-11-26 on
// PX72-8). A UTC time is still refused when it is before the Entry ID time.
func CheckInByDeadlineFrom(value, entryID string, posted time.Time) (time.Time, error) {
	v := strings.TrimSpace(value)
	own, haveOwn := IDTime(strings.TrimSpace(entryID))
	switch {
	case checkInTimeRe.MatchString(v):
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, fmt.Errorf("Check in by %q is not a real date and time", v)
		}
		if haveOwn && t.Before(own) {
			return time.Time{}, fmt.Errorf("Check in by %s is before the entry's own time, %s", v, own.Format(time.RFC3339))
		}
		return t.UTC(), nil
	case checkInDurRe.MatchString(v):
		m := checkInDurRe.FindStringSubmatch(v)
		n, err := strconv.Atoi(m[1])
		unit := map[string]time.Duration{"minute": time.Minute, "hour": time.Hour, "day": 24 * time.Hour}[strings.TrimSuffix(m[2], "s")]
		// No upper limit applies (the maintainer's decision of 2026-11-26),
		// only what a duration can hold (PX71-10).
		if err != nil || int64(n) > math.MaxInt64/int64(unit) {
			return time.Time{}, fmt.Errorf("Check in by %q is too long a duration to compute", v)
		}
		// `1 hours` and `2 hour` do not read as written (PX71-15).
		if plural := strings.HasSuffix(m[2], "s"); plural != (n != 1) {
			return time.Time{}, fmt.Errorf("Check in by %q is not a UTC time (2026-11-24T18:00:00Z) or a whole positive number of minutes, hours or days (90 minutes, 1 hour)", v)
		}
		if !posted.IsZero() {
			return posted.UTC().Add(time.Duration(n) * unit), nil
		}
		if !haveOwn {
			return time.Time{}, fmt.Errorf("Check in by %q is a duration, and the Entry ID gives no time to count it from", v)
		}
		return own.Add(time.Duration(n) * unit), nil
	}
	return time.Time{}, fmt.Errorf("Check in by %q is not a UTC time (2026-11-24T18:00:00Z) or a whole positive number of minutes, hours or days (90 minutes, 6 hours)", v)
}

// CoverRef is one assertion a CHECK's Covers names: its number, and the entry
// it belongs to when the Covers names one.
type CoverRef struct {
	N     int
	Entry string
}

// ParseCovers reads a Covers value (D7): one or more items separated by
// ", ", " and " or ", and", each `assertion N` or `assertions N, M and K`,
// optionally followed by ` of <entry ID>`, which applies to every number in
// that item. Anything else is refused.
func ParseCovers(value string) ([]CoverRef, bool) {
	rest := strings.TrimSpace(value)
	if rest == "" {
		return nil, false
	}
	var out []CoverRef
	seen := map[CoverRef]bool{}
	for {
		m := coverItemRe.FindStringSubmatch(rest)
		if m == nil {
			return nil, false
		}
		nums := coverNumSepRe.Split(m[1], -1)
		// `assertion 1 and 3` names two: the plural is required (PX71-6).
		if len(nums) > 1 && !strings.HasPrefix(m[0], "assertions ") {
			return nil, false
		}
		for _, s := range nums {
			n, err := strconv.Atoi(s)
			if err != nil {
				return nil, false
			}
			r := CoverRef{N: n, Entry: m[2]}
			if seen[r] {
				return nil, false // an assertion named twice (PX71-6)
			}
			seen[r] = true
			out = append(out, r)
		}
		rest = rest[len(m[0]):]
		if rest == "" {
			return out, true
		}
		sep := coverSepRe.FindString(rest)
		if sep == "" {
			return nil, false
		}
		rest = rest[len(sep):]
	}
}

// AssertionHolder reports whether e holds assertions a CHECK can cover: an
// OUTCOME or STATUS with at least one assertion.
func AssertionHolder(e Entry) bool {
	return (e.Type == "OUTCOME" || e.Type == "STATUS") && len(e.Assertions) > 0
}

// checkV02 returns the 0.2-only problems of entry e (E10, E11). byID holds the
// file's entries by ID.
func checkV02(e Entry, byID map[string]Entry, at func(string, ...any)) {
	if v, ok := e.Fields["Check in by"]; ok {
		if e.Type != "CLAIM" && e.Type != "STATUS" {
			at("E10: Check in by is allowed only on a CLAIM or STATUS, not on a %s", e.Type)
		} else if _, err := CheckInByDeadline(v, e.Fields["Entry ID"]); err != nil {
			at("E10: %v", err)
		}
	}
	v, ok := e.Fields["Covers"]
	if !ok {
		return
	}
	if e.Type != "CHECK" {
		at("E11: Covers is allowed only on a CHECK, not on a %s", e.Type)
		return
	}
	refs, ok := ParseCovers(v)
	if !ok {
		at("E11: Covers %q is not a list of assertions (`assertions 1 and 3`, `assertion 2 of <entry ID>`)", strings.TrimSpace(v))
		return
	}
	cited := map[string]bool{}
	var holders []string
	allInFile := true
	for _, tok := range splitIDs(e.Fields["Cites"]) {
		if cited[tok] {
			continue // an entry cited twice is one entry (RV71-2)
		}
		cited[tok] = true
		if _, in := byID[tok]; !in {
			allInFile = false
		}
		if c, in := byID[tok]; in && AssertionHolder(c) {
			holders = append(holders, tok)
		}
	}
	resolved := map[string]bool{}
	for _, r := range refs {
		target := r.Entry
		if target == "" {
			if len(holders) > 1 {
				at("E11: the CHECK cites several entries that hold assertions (%s), so Covers names each assertion with its entry (`assertion %d of <entry ID>`)", strings.Join(holders, ", "), r.N)
				continue
			}
			if len(holders) == 0 {
				if allInFile {
					// Every cited entry is here and none holds assertions,
					// so the number names nothing (PX71-2).
					at("E11: Covers names assertion %d, but the CHECK cites no entry that holds assertions", r.N)
				}
				continue // a cited entry is on another ledger: its numbers cannot be checked here
			}
			target = holders[0]
		} else if !cited[target] {
			at("E11: Covers names assertion %d of %s, but the CHECK does not cite %s", r.N, target, target)
			continue
		}
		key := fmt.Sprintf("%s#%d", target, r.N)
		if resolved[key] {
			at("E11: Covers names assertion %d of %s twice", r.N, target)
			continue
		}
		resolved[key] = true
		c, in := byID[target]
		if !in {
			continue
		}
		found := false
		for _, a := range c.Assertions {
			if a.N == r.N {
				found = true
			}
		}
		if !found {
			at("E11: Covers names assertion %d, but %s has no assertion %d", r.N, target, r.N)
		}
	}
}
