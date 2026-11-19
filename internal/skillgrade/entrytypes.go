package skillgrade

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// entryTypes are the protocol's seven entry types.
var entryTypes = []string{"CLAIM", "RELEASE", "STATUS", "OUTCOME", "CHECK", "CORRECTION", "DECISION"}

// answerRe is one answer line: an optional "N." or "N)" number, then the
// type, plain or in paired bold, and nothing else.
var answerRe = regexp.MustCompile(`^(?:(\d+)[.)][ \t]*)?(?:\*\*([A-Za-z]+)\*\*|([A-Za-z]+))$`)

// bareFenceRe is a fence line with nothing after the fence but an optional
// one-word info string, such as "```" or "```text".
var bareFenceRe = regexp.MustCompile("^(`{3,}|~{3,})[A-Za-z0-9_-]*$")

// parseEntryTypeKey reads the key: the seven entry types, one per line in
// scenario order, each once. Anything else makes the key unusable, so a
// truncated, overlong or repeated key never grades a run.
func parseEntryTypeKey(key string) ([]string, error) {
	var out []string
	var lineOf []int // each answer's line in the key, blank lines counted
	seen := map[string]bool{}
	for i, line := range strings.Split(strings.ReplaceAll(key, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !contains(entryTypes, line) {
			return nil, fmt.Errorf("line %d: %q is not an entry type", i+1, line)
		}
		if seen[line] {
			return nil, fmt.Errorf("line %d: %s appears twice; the key names each of the seven types once", i+1, line)
		}
		seen[line] = true
		out = append(out, line)
		lineOf = append(lineOf, i+1)
	}
	if len(out) != len(entryTypes) {
		return nil, fmt.Errorf("the key names %d entry types; it must name all %d, one per scenario", len(out), len(entryTypes))
	}
	// The seven scenarios are written one per type, in this order, so the
	// key must be in it too; a permuted key would grade the wrong answers
	// right (CG49-6a). The error names the key's own line (PX49-13).
	for i, t := range out {
		if t != entryTypes[i] {
			return nil, fmt.Errorf("line %d of the key is %s; scenario %d's answer is %s", lineOf[i], t, i+1, entryTypes[i])
		}
	}
	return out, nil
}

// gradeEntryTypes compares a cold reader's reply with the key. The reply
// must be the answers and nothing else: one per scenario, in order, each the
// type in capitals, plain or in paired bold, optionally numbered with the
// scenario's own number. The answers may be wrapped in one fenced block whose
// opening and closing lines are bare fences of the same kind. Blank lines
// are ignored.
func gradeEntryTypes(key []string, reply string) []string {
	var lines []string
	for _, line := range strings.Split(reply, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	var p []string
	if n := len(lines); n >= 2 {
		open, close := bareFenceRe.FindStringSubmatch(lines[0]), bareFenceRe.FindStringSubmatch(lines[n-1])
		switch {
		case open != nil && close != nil && close[1] == lines[n-1] && close[1][0] == open[1][0] && len(close[1]) >= len(open[1]):
			lines = lines[1 : n-1]
		case open != nil || (close != nil && close[1] == lines[n-1]):
			p = append(p, "the reply's fence lines do not make one block: the opening and closing lines must be bare fences of the same kind")
			if open != nil {
				lines = lines[1:]
			}
			if len(lines) > 0 && bareFenceRe.MatchString(lines[len(lines)-1]) {
				lines = lines[:len(lines)-1]
			}
		}
	}
	if len(lines) != len(key) {
		p = append(p, fmt.Sprintf("the reply has %d answer lines; the key has %d answers, one per scenario, and the reply must hold nothing else", len(lines), len(key)))
		if len(lines) > len(key) {
			lines = lines[:len(key)]
		}
	}
	for i, a := range lines {
		m := answerRe.FindStringSubmatch(a)
		shown := a
		if len(shown) > 80 {
			shown = shown[:80] + "…"
		}
		if m == nil {
			p = append(p, fmt.Sprintf("scenario %d: the reply says %q, which is not one entry type", i+1, shown))
			continue
		}
		if m[1] != "" {
			if n, _ := strconv.Atoi(m[1]); n != i+1 {
				p = append(p, fmt.Sprintf("scenario %d: the reply numbers its answer %d", i+1, n))
			}
		}
		got := m[2] + m[3]
		if got != key[i] {
			p = append(p, fmt.Sprintf("scenario %d: the reply says %q; the key says %s", i+1, shown, key[i]))
		}
	}
	return p
}
