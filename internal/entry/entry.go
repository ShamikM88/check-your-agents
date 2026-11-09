// Package entry parses and checks protocol 0.1 ledger entries written in the
// kit's entry template (docs/protocol.md, "Entry template").
//
// An entry starts at a heading of the form
//
//	### TYPE · <task ID> · <actor>
//
// where TYPE is one of the seven entry types. Headings are recognised inside
// fenced Markdown blocks too, so the examples in docs/protocol.md are checked.
// Fields are lines of the form "- **Label:** value". Assertions are a numbered
// list with "- **Level:**" and "- **Evidence:**" sub-items.
//
// Rule IDs used in problems:
//
//	E2 entry-ID form      E5 common required fields  E8 exported copies
//	E3 task-ID form       E6 fields required per type E9 citations resolve
//	E4 heading vs Type    E7 assertions
package entry

import (
	"fmt"
	"regexp"
	"strings"
)

// Options controls how strict Check is.
type Options struct {
	// Exported requires the Source URI and Time fields that an exported copy
	// of a ledger carries (a posted comment does not).
	Exported bool
	// AllowExternalCites lets Cites name entry IDs that are not in the file.
	AllowExternalCites bool
}

// Assertion is one numbered assertion of an OUTCOME (or STATUS).
type Assertion struct {
	N        int    // 1-based number of the assertion
	Text     string // the factual statement
	Level    string // reported or evidenced
	Evidence string // the evidence line, evidenced assertions only
}

// Entry is one parsed ledger entry.
type Entry struct {
	Line       int               // 1-based line of the heading in the file
	Type       string            // the heading's TYPE
	TaskID     string            // the heading's task ID
	Actor      string            // the heading's actor
	Fields     map[string]string // label -> value, first occurrence wins
	Assertions []Assertion
	Text       string // the full entry text, heading included
}

var (
	headingRe = regexp.MustCompile(`^### (CLAIM|RELEASE|STATUS|OUTCOME|CHECK|CORRECTION|DECISION) · (.+) · (.+)$`)
	anyHeading = regexp.MustCompile(`^#{1,6} `)
	fieldRe    = regexp.MustCompile(`^- \*\*([^*]+):\*\* ?(.*)$`)
	entryIDRe  = regexp.MustCompile(`[A-Z]{2}-[0-9]{8}T[0-9]{6}Z`)
	entryIDFullRe = regexp.MustCompile(`^[A-Z]{2}-[0-9]{8}T[0-9]{6}Z$`)
	taskIDRe   = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[0-9]+|ledger:[a-z0-9-]+)$`)
	numRe      = regexp.MustCompile(`^(\d+)\. (.*)$`)
	levelRe    = regexp.MustCompile(`^\s+- \*\*Level:\*\* ?(.*)$`)
	evidenceRe = regexp.MustCompile(`^\s+- \*\*Evidence:\*\* ?(.*)$`)
	assertionsRe = regexp.MustCompile(`^\*\*Assertions\*\*`)
	openDecisionsRe = regexp.MustCompile(`^\*\*Open decisions\*\*`)
	fenceRe    = regexp.MustCompile("^(```|~~~)")
)

// knownLabels are the field labels of the entry template. A "- **Label:**"
// line with any other label is ignored, not an error: the template is a
// convention, and files such as docs/protocol.md carry template-shaped prose.
var knownLabels = map[string]bool{
	"Entry ID": true, "Task ID": true, "Type": true, "Actor": true,
	"Cites": true, "Scope": true, "Base commit": true, "Supersedes": true,
	"Note": true, "Head commit": true, "Result": true, "Method": true,
	"Original": true, "Corrected": true, "Why": true, "Evidence": true,
	"Decision": true, "Person": true, "Posted by": true, "Reason": true,
	"Source URI": true, "Time": true,
}

// Parse returns every entry found in md, in file order.
func Parse(md string) []Entry {
	lines := strings.Split(md, "\n")
	var entries []Entry
	inFence := false
	var i int
	for i = 0; i < len(lines); i++ {
		if fenceRe.MatchString(lines[i]) {
			inFence = !inFence
			continue
		}
		m := headingRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		start := i
		end := len(lines)
		if inFence {
			// The entry ends at the closing fence line.
			for j := i + 1; j < len(lines); j++ {
				if fenceRe.MatchString(lines[j]) {
					end = j
					break
				}
			}
		} else {
			// The entry ends at the next entry heading, the next heading of
			// any level, or the end of the file.
			for j := i + 1; j < len(lines); j++ {
				if headingRe.MatchString(lines[j]) || anyHeading.MatchString(lines[j]) {
					end = j
					break
				}
			}
		}
		entries = append(entries, parseEntry(lines[start:end], start+1))
		i = end - 1
		if end <= i {
			i = start // defensive: never rewind before the heading
		}
	}
	return entries
}

func parseEntry(lines []string, lineNo int) Entry {
	e := Entry{Line: lineNo, Fields: map[string]string{}}
	parts := strings.SplitN(lines[0], " · ", 3)
	if len(parts) == 3 {
		e.Type = strings.TrimPrefix(parts[0], "### ")
		e.TaskID = strings.TrimSpace(parts[1])
		e.Actor = strings.TrimSpace(parts[2])
	}

	inAssertions := false
	var current *Assertion
	for _, line := range lines[1:] {
		if fm := fieldRe.FindStringSubmatch(line); fm != nil && !inAssertions {
			label := strings.TrimSpace(fm[1])
			if knownLabels[label] {
				if _, dup := e.Fields[label]; !dup {
					e.Fields[label] = strings.TrimSpace(fm[2])
				}
			}
			continue
		}
		if assertionsRe.MatchString(line) {
			inAssertions = true
			current = nil
			continue
		}
		if openDecisionsRe.MatchString(line) || anyHeading.MatchString(line) {
			inAssertions = false
			current = nil
			continue
		}
		if !inAssertions {
			continue
		}
		if nm := numRe.FindStringSubmatch(line); nm != nil {
			n := 0
			fmt.Sscanf(nm[1], "%d", &n)
			e.Assertions = append(e.Assertions, Assertion{N: n, Text: strings.TrimSpace(nm[2])})
			current = &e.Assertions[len(e.Assertions)-1]
			continue
		}
		if current == nil {
			continue
		}
		if lm := levelRe.FindStringSubmatch(line); lm != nil {
			current.Level = strings.TrimSpace(lm[1])
			continue
		}
		if em := evidenceRe.FindStringSubmatch(line); em != nil {
			current.Evidence = strings.TrimSpace(em[1])
			continue
		}
		if strings.TrimSpace(line) != "" {
			// Any other content ends the assertions list.
			inAssertions = false
			current = nil
		}
	}
	e.Text = strings.Join(lines, "\n")
	return e
}

var decisionValues = []string{
	"accept", "return for changes", "waive a finding",
	"reject a finding", "reassign a task", "close",
}

var resultValues = []string{"completed", "abandoned", "handed off"}

func startsWithAny(value string, options []string) bool {
	for _, o := range options {
		if strings.HasPrefix(value, o) {
			return true
		}
	}
	return false
}

// Check parses md and returns one problem string per rule violation. An empty
// slice means the file passes.
func Check(md string, opt Options) []string {
	var problems []string
	entries := Parse(md)
	ids := map[string]bool{}
	for _, e := range entries {
		if v, ok := e.Fields["Entry ID"]; ok {
			ids[v] = true
		}
	}

	for _, e := range entries {
		at := func(format string, args ...any) {
			problems = append(problems, fmt.Sprintf("line %d: ", e.Line)+fmt.Sprintf(format, args...))
		}

		// E5: the four fields every entry carries.
		for _, f := range []string{"Entry ID", "Task ID", "Type", "Actor"} {
			if v, ok := e.Fields[f]; !ok || strings.TrimSpace(v) == "" {
				at("E5: %s is required", f)
			}
		}

		// E2: entry-ID form.
		if v, ok := e.Fields["Entry ID"]; ok && !entryIDFullRe.MatchString(v) {
			at("E2: entry ID %q does not match ^[A-Z]{2}-[0-9]{8}T[0-9]{6}Z$", v)
		}

		// E3: task-ID form.
		if v, ok := e.Fields["Task ID"]; ok && !taskIDRe.MatchString(v) {
			at("E3: task ID %q is not owner/repo#N or ledger:short-name", v)
		}

		// E4: the heading's TYPE equals the Type field.
		if v, ok := e.Fields["Type"]; ok && strings.TrimSpace(v) != e.Type {
			at("E4: heading says %s but the Type field says %q", e.Type, v)
		}

		// E6: fields required per type.
		switch e.Type {
		case "CLAIM":
			for _, f := range []string{"Scope", "Base commit"} {
				if _, ok := e.Fields[f]; !ok {
					at("E6: a CLAIM requires %s", f)
				}
			}
		case "OUTCOME":
			for _, f := range []string{"Head commit", "Result"} {
				if _, ok := e.Fields[f]; !ok {
					at("E6: an OUTCOME requires %s", f)
				}
			}
			if v, ok := e.Fields["Result"]; ok && !startsWithAny(strings.TrimSpace(v), resultValues) {
				at("E6: Result %q is not completed, abandoned or handed off", v)
			}
			if len(e.Assertions) == 0 {
				at("E6: an OUTCOME requires at least one assertion")
			}
		case "RELEASE", "CHECK", "CORRECTION", "DECISION":
			if _, ok := e.Fields["Cites"]; !ok {
				at("E6: a %s requires Cites", e.Type)
			}
		}
		if e.Type == "DECISION" {
			if v, ok := e.Fields["Decision"]; !ok {
				at("E6: a DECISION requires Decision")
			} else if !startsWithAny(strings.TrimSpace(v), decisionValues) {
				at("E6: Decision %q is not one of the six values", v)
			}
		}
		if e.Type == "CHECK" {
			if v, ok := e.Fields["Method"]; !ok {
				at("E6: a CHECK requires Method")
			} else {
				m := strings.TrimSpace(v)
				if !strings.HasPrefix(m, "inspected") && !strings.HasPrefix(m, "reproduced") {
					at("E6: Method %q is neither inspected nor reproduced", m)
				}
			}
		}

		// E7: assertions.
		for _, a := range e.Assertions {
			switch {
			case a.Level == "":
				at("E7: assertion %d has no Level", a.N)
			case a.Level == "checked":
				at("E7: assertion %d is marked checked by its own author", a.N)
			case a.Level != "reported" && a.Level != "evidenced":
				at("E7: assertion %d has level %q, want reported or evidenced", a.N, a.Level)
			case a.Level == "evidenced" && strings.TrimSpace(a.Evidence) == "":
				at("E7: assertion %d is evidenced but carries no Evidence", a.N)
			}
		}

		// E8: exported copies carry Source URI and Time.
		if opt.Exported {
			for _, f := range []string{"Source URI", "Time"} {
				if _, ok := e.Fields[f]; !ok {
					at("E8: an exported entry requires %s", f)
				}
			}
		}

		// E9: cited entry IDs exist in the file.
		if !opt.AllowExternalCites {
			if cites, ok := e.Fields["Cites"]; ok {
				for _, id := range entryIDRe.FindAllString(cites, -1) {
					if !ids[id] {
						at("E9: cited entry ID %s is not in this file", id)
					}
				}
			}
		}
	}
	return problems
}
