package skillgrade

import (
	"fmt"
	"regexp"
	"strings"
)

// entryTypes are the protocol's seven entry types.
var entryTypes = []string{"CLAIM", "RELEASE", "STATUS", "OUTCOME", "CHECK", "CORRECTION", "DECISION"}

// answerRe is one answer line: an optional "N." or "N)" number, then the
// type, bold or not, and nothing else.
var answerRe = regexp.MustCompile(`^(?:\d+[.)]\s*)?(?:\*\*)?([A-Za-z]+)(?:\*\*)?$`)

// parseEntryTypeKey reads a key of one entry type per line, in scenario
// order, and refuses a line that is not one of the seven types.
func parseEntryTypeKey(key string) ([]string, error) {
	var out []string
	for i, line := range strings.Split(strings.ReplaceAll(key, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !contains(entryTypes, line) {
			return nil, fmt.Errorf("line %d: %q is not an entry type", i+1, line)
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the key names no entry type")
	}
	return out, nil
}

// gradeEntryTypes compares a cold reader's reply with the key. The reply
// must be the answers and nothing else: one per scenario, in order, each the
// type in capitals, optionally numbered, bold or inside a code block. Blank
// lines and fence lines are ignored.
func gradeEntryTypes(key []string, reply string) []string {
	var answers []string
	for _, line := range strings.Split(reply, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			continue
		}
		answers = append(answers, line)
	}
	var p []string
	if len(answers) != len(key) {
		p = append(p, fmt.Sprintf("the reply has %d answer lines; the key has %d answers, one per scenario, and the reply must hold nothing else", len(answers), len(key)))
		if len(answers) > len(key) {
			answers = answers[:len(key)]
		}
	}
	for i, a := range answers {
		got := a
		if m := answerRe.FindStringSubmatch(a); m != nil {
			got = m[1]
		}
		if got != key[i] {
			p = append(p, fmt.Sprintf("scenario %d: the reply says %q; the key says %s", i+1, a, key[i]))
		}
	}
	return p
}
