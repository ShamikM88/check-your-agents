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
//	E1 heading TYPE        E5 common required fields  E8 exported copies
//	E2 entry-ID form       E6 fields required per type E9 citations resolve
//	E3 task-ID form        E7 assertions
//	E4 heading vs fields
package entry

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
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
	// candidateHeadingRe recognises a heading shaped like an entry whose TYPE
	// is not one of the seven, so Check can report it instead of silently
	// skipping it. The protocol's template placeholder line
	// ("### TYPE · <task ID> · <actor>") carries "<" markers and is excluded.
	candidateHeadingRe = regexp.MustCompile(`^### ([A-Z][A-Za-z0-9_-]{1,30}) · (.+) · (.+)$`)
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
			// A heading shaped like an entry with an unknown TYPE is parsed
			// too, so Check can report the unknown type (E1). The template
			// placeholder line carries "<" markers and is not an entry.
			if c := candidateHeadingRe.FindStringSubmatch(lines[i]); c != nil && !strings.Contains(lines[i], "<") {
				m = c
			} else {
				continue
			}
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

var methodValues = []string{"inspected", "reproduced"}

var knownTypes = map[string]bool{
	"CLAIM": true, "RELEASE": true, "STATUS": true, "OUTCOME": true,
	"CHECK": true, "CORRECTION": true, "DECISION": true,
}

var resultValues = []string{"completed", "abandoned", "handed off"}

// exactEnumValue reports whether value is one of the options, or starts with
// one followed by ", " (the entry template packs the documented suffix
// fields, such as "Decision: accept, **Person:** ...", into the same value).
// A value that merely starts with an allowed token, like "completedgarbage",
// is rejected.
func exactEnumValue(value string, options []string) bool {
	v := strings.TrimSpace(value)
	for _, o := range options {
		if v == o || strings.HasPrefix(v, o+", ") {
			return true
		}
	}
	return false
}

// actorMatches reports whether the heading's actor and the Actor field name
// the same actor. The heading carries the short form "Product (model)"; the
// field carries "Product, model ... (self-declared)". The field must begin
// with the heading's product name followed by a word boundary (a
// non-alphanumeric character or the end of the value), so "PM" does not
// match "PMX, a person".
func actorMatches(headingActor, actorField string) bool {
	product := strings.TrimSpace(headingActor)
	if i := strings.Index(headingActor, " ("); i >= 0 {
		product = strings.TrimSpace(headingActor[:i])
	}
	if product == "" {
		return false
	}
	v := strings.TrimSpace(actorField)
	if v == product {
		return true
	}
	if len(v) <= len(product) || !strings.HasPrefix(v, product) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(v[len(product):])
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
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

		// E1: the heading's TYPE is one of the seven entry types.
		if !knownTypes[e.Type] {
			at("E1: unknown entry type %q (want CLAIM, RELEASE, STATUS, OUTCOME, CHECK, CORRECTION or DECISION)", e.Type)
		}

		// E4: the heading's TYPE, task ID and actor match the fields.
		if v, ok := e.Fields["Type"]; ok && strings.TrimSpace(v) != e.Type {
			at("E4: heading says %s but the Type field says %q", e.Type, v)
		}
		if v, ok := e.Fields["Task ID"]; ok && e.TaskID != "" && strings.TrimSpace(v) != e.TaskID {
			at("E4: heading says task %s but the Task ID field says %q", e.TaskID, v)
		}
		if v, ok := e.Fields["Actor"]; ok && e.Actor != "" && !actorMatches(e.Actor, v) {
			at("E4: heading says actor %q but the Actor field says %q", e.Actor, v)
		}

		// E6: fields required per type, present and non-empty.
		requireNonEmpty := func(fields ...string) {
			for _, f := range fields {
				if v, ok := e.Fields[f]; !ok || strings.TrimSpace(v) == "" {
					at("E6: a %s requires %s", e.Type, f)
				}
			}
		}
		switch e.Type {
		case "CLAIM":
			requireNonEmpty("Scope", "Base commit")
		case "OUTCOME":
			requireNonEmpty("Head commit", "Result")
			if v, ok := e.Fields["Result"]; ok && !exactEnumValue(v, resultValues) {
				at("E6: Result %q is not completed, abandoned or handed off", v)
			}
			if len(e.Assertions) == 0 {
				at("E6: an OUTCOME requires at least one assertion")
			}
		case "RELEASE", "CHECK", "DECISION":
			requireNonEmpty("Cites")
		case "CORRECTION":
			requireNonEmpty("Cites", "Original", "Corrected", "Why", "Evidence")
		}
		if e.Type == "DECISION" {
			if _, ok := e.Fields["Decision"]; !ok {
				at("E6: a DECISION requires Decision")
			} else if !exactEnumValue(e.Fields["Decision"], decisionValues) {
				at("E6: Decision %q is not one of the six values", e.Fields["Decision"])
			}
		}
		if e.Type == "CHECK" {
			if _, ok := e.Fields["Method"]; !ok {
				at("E6: a CHECK requires Method")
			} else if !exactEnumValue(e.Fields["Method"], methodValues) {
				at("E6: Method %q is neither inspected nor reproduced", strings.TrimSpace(e.Fields["Method"]))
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

		// E8: exported copies carry Source URI and Time, non-empty.
		if opt.Exported {
			for _, f := range []string{"Source URI", "Time"} {
				if v, ok := e.Fields[f]; !ok || strings.TrimSpace(v) == "" {
					at("E8: an exported entry requires %s", f)
				}
			}
		}

		// E9: every Cites token is a well-formed entry ID that exists in the
		// file. A Cites value with no well-formed entry ID at all (prose,
		// say) is reported, not silently passed.
		if !opt.AllowExternalCites {
			if cites, ok := e.Fields["Cites"]; ok {
				for _, tok := range strings.FieldsFunc(cites, func(r rune) bool { return r == ',' || r == ';' }) {
					tok = strings.TrimSpace(tok)
					if tok == "" {
						continue
					}
					if !entryIDFullRe.MatchString(tok) {
						at("E9: %q in Cites is not a well-formed entry ID", tok)
						continue
					}
					if !ids[tok] {
						at("E9: cited entry ID %s is not in this file", tok)
					}
				}
			}
		}
	}
	return problems
}
