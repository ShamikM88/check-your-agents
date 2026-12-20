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
//
// Under protocol 0.2, E10 and E11 apply too, and E2 and E9 accept an Entry ID
// suffix (v02.go, #67).
package entry

import (
	"fmt"
	"regexp"
	"strings"
	"time"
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
	// Protocol is the ledger protocol version to check against. The empty
	// value means protocol 0.1: read it with Protocol.Effective. Under 0.2,
	// E10 and E11 apply and E2 and E9 accept an Entry ID suffix (#67).
	Protocol Protocol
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
	Line   int               // 1-based line of the heading in the file
	Type   string            // the heading's TYPE
	TaskID string            // the heading's task ID
	Actor  string            // the heading's actor
	Fields map[string]string // label -> value, first occurrence wins
	// FieldLine gives, for each field in Fields, the 0-based line of Text
	// it was read from: the entry's own field, not a quoted copy (#124).
	FieldLine  map[string]int
	Assertions []Assertion
	Text       string // the full entry text, heading included
}

var (
	headingRe = regexp.MustCompile(`^### (CLAIM|RELEASE|STATUS|OUTCOME|CHECK|CORRECTION|DECISION) · (.+) · (.+)$`)
	// candidateHeadingRe recognises a heading shaped like an entry whose TYPE
	// is not one of the seven, so Check can report it instead of silently
	// skipping it. The protocol's template placeholder line
	// ("### TYPE · <task ID> · <actor>"), whose TYPE is the word TYPE, is
	// excluded.
	candidateHeadingRe = regexp.MustCompile(`^### ([A-Z][A-Za-z0-9_-]{1,30}) · (.+) · (.+)$`)
	anyHeading         = regexp.MustCompile(`^#{1,6} `)
	// nearHeadingRe matches a heading that names an entry type first and is
	// laid out like an entry heading, but not in the template's form: two or
	// four hashes, or hyphens in place of the middle dots. Such an entry is
	// not parsed, so it is reported (E1) instead of being skipped.
	nearHeadingRe = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]*(CLAIM|RELEASE|STATUS|OUTCOME|CHECK|CORRECTION|DECISION)\b(.*)$`)
	nearRestRe    = regexp.MustCompile(`^\s*[·\-–—|:]\s*\S.*\s[·\-–—|:]\s*\S`)
	personRe      = regexp.MustCompile(`\*\*Person:\*\*\s*([^,*]*)`)
	// commitIDRe matches a value that starts with a commit ID: 7 to 40
	// hexadecimal characters, followed by the end of the value or anything
	// that is not a further hexadecimal character or letter or digit. The ID
	// may be wrapped in one pair of backticks, so a commit ID written as code
	// passes; an unclosed backtick does not.
	commitIDRe      = regexp.MustCompile("^(?:`[0-9a-fA-F]{7,40}`|[0-9a-fA-F]{7,40})(?:[^0-9A-Za-z]|$)")
	fieldRe         = regexp.MustCompile(`^- \*\*([^*]+):\*\* ?(.*)$`)
	entryIDRe       = regexp.MustCompile(`[A-Z]{2}-[0-9]{8}T[0-9]{6}Z`)
	entryIDFullRe   = regexp.MustCompile(`^[A-Z]{2}-[0-9]{8}T[0-9]{6}Z$`)
	taskIDRe        = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[0-9]+|ledger:[a-z0-9-]+)$`)
	numRe           = regexp.MustCompile(`^(\d+)\. (.*)$`)
	levelRe         = regexp.MustCompile(`^\s+- \*\*Level:\*\* ?(.*)$`)
	evidenceRe      = regexp.MustCompile(`^\s+- \*\*Evidence:\*\* ?(.*)$`)
	assertionsRe    = regexp.MustCompile(`^\*\*Assertions\*\*`)
	openDecisionsRe = regexp.MustCompile(`^\*\*Open decisions\*\*`)
	fenceRe         = regexp.MustCompile("^(```|~~~)")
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
	// 0.2 fields (#67). Under 0.1 no rule reads them, so a 0.1 ledger is
	// checked as before.
	"Check in by": true, "Covers": true,
}

// fenceOpen reports whether line opens a fenced code block, and with which
// character and run length. A fence is indented at most three spaces, is
// three or more backticks or tildes, and a backtick fence's info string has
// no backtick.
func fenceOpen(line string) (ch byte, n int, ok bool) {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 || t == "" || (t[0] != '`' && t[0] != '~') {
		return 0, 0, false
	}
	ch = t[0]
	for n < len(t) && t[n] == ch {
		n++
	}
	if n < 3 || (ch == '`' && strings.Contains(t[n:], "`")) {
		return 0, 0, false
	}
	return ch, n, true
}

// fenceCloses reports whether line closes a fence opened with ch and n: the
// same character, at least as long, indented at most three spaces, and
// nothing but spaces after it.
func fenceCloses(line string, ch byte, n int) bool {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 || t == "" || t[0] != ch {
		return false
	}
	run := 0
	for run < len(t) && t[run] == ch {
		run++
	}
	return run >= n && strings.TrimSpace(t[run:]) == ""
}

// entryEnd returns the line index where the entry that starts at lines[i]
// ends: the next entry heading or heading of any level, or the end of the
// file. A heading inside a fenced code block that belongs to the entry
// (wording it quotes, say) does not end it. A fence that is never closed
// cannot hide the entries after it, so the search then starts again
// ignoring fences, as it did before fences were tracked.
func entryEnd(lines []string, i int) int {
	var open bool
	var ch byte
	var n int
	for j := i + 1; j < len(lines); j++ {
		if open {
			if fenceCloses(lines[j], ch, n) {
				open = false
			}
			continue
		}
		if c, k, ok := fenceOpen(lines[j]); ok {
			open, ch, n = true, c, k
			continue
		}
		if headingRe.MatchString(lines[j]) || anyHeading.MatchString(lines[j]) {
			return j
		}
	}
	if open {
		for j := i + 1; j < len(lines); j++ {
			if headingRe.MatchString(lines[j]) || anyHeading.MatchString(lines[j]) {
				return j
			}
		}
	}
	return len(lines)
}

// Parse returns every entry found in md, in file order. Inside a fenced
// block, an entry ends at the closing fence or at the next entry heading,
// so a block that holds several entries yields every one of them.
func Parse(md string) []Entry {
	lines := strings.Split(md, "\n")
	var entries []Entry
	inFence := false
	var fch byte
	var fn int
	for i := 0; i < len(lines); i++ {
		if inFence {
			if fenceCloses(lines[i], fch, fn) {
				inFence = false
				continue
			}
		} else if c, k, ok := fenceOpen(lines[i]); ok {
			inFence, fch, fn = true, c, k
			continue
		}
		// A heading shaped like an entry with an unknown TYPE is parsed too,
		// so Check can report the unknown type (E1). The template
		// placeholder line, whose TYPE is the word TYPE, is not an entry.
		if !isEntryHeading(lines[i]) {
			continue
		}
		start := i
		end := len(lines)
		if inFence {
			for j := i + 1; j < len(lines); j++ {
				if fenceCloses(lines[j], fch, fn) || isEntryHeading(lines[j]) {
					end = j
					break
				}
			}
		} else {
			// The entry ends at the next entry heading, the next heading of
			// any level, or the end of the file. A heading inside a fenced
			// code block that belongs to the entry (wording it quotes, say)
			// does not end it: only a heading outside any fence does.
			end = entryEnd(lines, i)
		}
		entries = append(entries, parseEntry(lines[start:end], start+1))
		if end > i+1 {
			i = end - 1
		}
	}
	return entries
}

// isEntryHeading reports whether line starts an entry: the template's
// heading, or one of its shape with an unknown TYPE (reported as E1).
func isEntryHeading(line string) bool {
	if headingRe.MatchString(line) {
		return true
	}
	return candidateHeadingRe.MatchString(line) && !isTemplateLine(line)
}

// IsHeading reports whether line is an entry heading in the template's form:
// `### TYPE · task ID · actor` with one of the seven types.
func IsHeading(line string) bool {
	return headingRe.MatchString(line)
}

// TopLevelHeadings counts the entry headings in md that are outside any
// fenced block: the entries a comment posts, not the ones it quotes.
func TopLevelHeadings(md string) int {
	n := 0
	inFence := false
	var fch byte
	var fn int
	for _, line := range strings.Split(md, "\n") {
		if inFence {
			if fenceCloses(line, fch, fn) {
				inFence = false
			}
			continue
		}
		if c, k, ok := fenceOpen(line); ok {
			inFence, fch, fn = true, c, k
			continue
		}
		if isEntryHeading(line) {
			n++
		}
	}
	return n
}

// quotedLines marks the lines of every closed fenced block that holds no
// entry heading, fence lines included. Those lines quote text; any other
// fenced block, and a fence that never closes, quotes nothing.
func quotedLines(lines []string) []bool {
	quoted := make([]bool, len(lines))
	for i := 0; i < len(lines); i++ {
		ch, n, ok := fenceOpen(lines[i])
		if !ok {
			continue
		}
		end := -1
		holdsEntry := false
		for j := i + 1; j < len(lines); j++ {
			if fenceCloses(lines[j], ch, n) {
				end = j
				break
			}
			if headingRe.MatchString(lines[j]) {
				holdsEntry = true
			}
		}
		if end < 0 {
			return quoted
		}
		if !holdsEntry {
			for j := i; j <= end; j++ {
				quoted[j] = true
			}
		}
		i = end
	}
	return quoted
}

// UnclosedFence returns the line that would close a fenced block md leaves
// open at its end, or "" when every fence in md is closed.
func UnclosedFence(md string) string {
	inFence := false
	var fch byte
	var fn int
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if inFence {
			if fenceCloses(line, fch, fn) {
				inFence = false
			}
			continue
		}
		if c, k, ok := fenceOpen(line); ok {
			inFence, fch, fn = true, c, k
		}
	}
	if !inFence {
		return ""
	}
	return strings.Repeat(string(fch), fn)
}

func parseEntry(lines []string, lineNo int) Entry {
	e := Entry{Line: lineNo, Fields: map[string]string{}, FieldLine: map[string]int{}}
	parts := strings.SplitN(lines[0], " · ", 3)
	if len(parts) == 3 {
		e.Type = strings.TrimPrefix(parts[0], "### ")
		e.TaskID = strings.TrimSpace(parts[1])
		e.Actor = strings.TrimSpace(parts[2])
	}

	inAssertions := false
	var current *Assertion
	itemCol := 0 // the content column of the current assertion's list item
	// A fenced block inside an entry quotes text: a field or a Level line
	// written in it is not the entry's own (PX44-9).
	inFence := false
	var fch byte
	var fn int
	fenceOff := 0 // the column a fence inside an assertion's item is read from
	for i, line := range lines[1:] {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if inFence {
			closer := line
			if fenceOff > 0 && indent >= fenceOff {
				closer = line[fenceOff:]
			}
			if fenceCloses(closer, fch, fn) {
				inFence = false
			}
			continue
		}
		// A fence inside an assertion's item is indented from the item's
		// text, so it is read from that column (PX46-17).
		off := 0
		if current != nil && indent >= itemCol {
			off = itemCol
		}
		if c, k, ok := fenceOpen(line[off:]); ok {
			inFence, fch, fn, fenceOff = true, c, k, off
			// A fence that starts left of the assertion's text is outside
			// its list item and ends it (PX46-16); one indented to the text
			// is inside the item.
			if current != nil && indent < itemCol {
				current = nil
			}
			continue
		}
		if fm := fieldRe.FindStringSubmatch(line); fm != nil && !inAssertions {
			label := strings.TrimSpace(fm[1])
			if knownLabels[label] {
				if _, dup := e.Fields[label]; !dup {
					e.Fields[label] = strings.TrimSpace(fm[2])
					e.FieldLine[label] = i + 1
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
			// The column of the text after "N." and its spaces, every space
			// counted (PX46-17); five or more start indented code, so the
			// text then starts one space after the marker.
			spaces := 1 + len(nm[2]) - len(strings.TrimLeft(nm[2], " "))
			if spaces > 4 {
				spaces = 1
			}
			itemCol = len(nm[1]) + 1 + spaces
			continue
		}
		if current == nil {
			continue
		}
		if lm := levelRe.FindStringSubmatch(line); lm != nil {
			current.Level = strings.ToLower(strings.TrimSpace(lm[1]))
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
// is rejected. The suffix itself is validated by enumValue.
func exactEnumValue(value string, options []string) bool {
	return enumValue(value, options, nil)
}

// enumValue reports whether value is one of the options, optionally
// followed by ", " and the entry's documented suffix fields — and nothing
// else. Result takes no suffix (allowedFields nil, so any suffix is
// rejected); Decision may carry only its Person, Posted by and Reason
// fields, and Method only its Verdict field, as the entry template packs
// them into the same value.
func enumValue(value string, options []string, allowedFields []string) bool {
	v := strings.TrimSpace(value)
	for _, o := range options {
		if v == o {
			return true
		}
		if !strings.HasPrefix(v, o+", ") {
			continue
		}
		if len(allowedFields) == 0 {
			return false // this enum takes no suffix
		}
		return validSuffixFields(strings.TrimSpace(v[len(o)+2:]), allowedFields)
	}
	return false
}

// boldLabelRe matches a packed suffix field label, "**Field:**".
var boldLabelRe = regexp.MustCompile(`\*\*([^*]+):\*\*`)

// validSuffixFields reports whether rest is a sequence of "**Field:**
// value" segments drawn from allowedFields, in the template's order, each
// field at most once, separated by commas. The last field's value runs to
// the end of the string and may contain ordinary bold text; no other
// field label may appear anywhere in the suffix.
func validSuffixFields(rest string, allowedFields []string) bool {
	rest = strings.TrimSpace(rest)
	if rest == "" || !strings.HasPrefix(rest, "**") {
		return false
	}
	// Every documented label occurrence, in the order they appear.
	labels := make([]string, len(allowedFields))
	for i, f := range allowedFields {
		labels[i] = "**" + f + ":**"
	}
	type seg struct{ start, end, idx int }
	var segs []seg
	pos := 0
	for {
		bestAt, bestLen, bestIdx := -1, 0, 0
		for k, lab := range labels {
			if p := strings.Index(rest[pos:], lab); p >= 0 && (bestAt < 0 || p+pos < bestAt) {
				bestAt, bestLen, bestIdx = p+pos, len(lab), k
			}
		}
		if bestAt < 0 {
			break
		}
		segs = append(segs, seg{bestAt, bestAt + bestLen, bestIdx})
		pos = bestAt + bestLen
	}
	if len(segs) == 0 || segs[0].start != 0 {
		return false
	}
	next := 0
	for n, s := range segs {
		if s.idx < next {
			return false // out of template order, or repeated
		}
		next = s.idx + 1
		var value string
		if n+1 < len(segs) {
			value = rest[s.end:segs[n+1].start]
			// The fields must be comma-separated.
			if v := strings.TrimSpace(value); !strings.HasSuffix(v, ",") {
				return false
			}
		} else {
			value = rest[s.end:]
		}
		value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), ","))
		if value == "" {
			return false // a label with no value
		}
		// Only the documented fields may appear in the suffix; the
		// values tile the whole string, so a foreign field label
		// anywhere shows up inside one of them.
		if boldLabelRe.MatchString(value) {
			return false
		}
	}
	return true
}

// actorMatches reports whether the heading's actor and the Actor field name
// the same actor. The heading carries the short form "Product (model)"; the
// field carries "Product, model ... (self-declared)". The field must begin
// with the heading's product name followed by a word boundary (a
// non-alphanumeric character or the end of the value), so "PM" does not
// match "PMX, a person". When the heading names a model ("Product
// (model)", but not the person form "PM (a person)"), the field must
// declare the same model, not merely the same product.
func actorMatches(headingActor, actorField string) bool {
	product, model := splitHeadingActor(headingActor)
	if product == "" {
		return false
	}
	v := strings.TrimSpace(actorField)
	if v == product {
		// The field names only the product; it declares no model, so
		// it cannot match a heading that names one.
		return model == ""
	}
	if len(v) <= len(product) || !strings.HasPrefix(v, product) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(v[len(product):])
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return false
	}
	if model == "" {
		return true // the heading names no model
	}
	return sameModel(model, fieldModel(v[len(product):]))
}

// sameModel reports whether two names mean the same model (#51). E4 is
// there to catch a heading and an Actor field that name different models,
// not two ways of writing one: letter case, spaces, dots and dashes do not
// matter, one side may leave out the maker's leading word (`Sonnet 5.5`
// against `claude-sonnet-5-5`), and one side may add a variant's name as a
// separate word (`GPT-6.2` against `GPT-6.2 Sol`). A different model or
// version still differs: `GPT-6` against `GPT-6.2`, `Sonnet 5.5` against
// `Opus 5.5`, `GPT-4` against `GPT-4o`. Any other character must match.
// Two limits are accepted (decisions on #51): a wrong maker's word, and a
// variant word that is really another family, pass.
func sameModel(a, b string) bool {
	ta, tb := modelTokens(a), modelTokens(b)
	if extends(ta, tb) || extends(tb, ta) {
		return true
	}
	// One side may leave out the maker's leading word, as long as a word,
	// the model family, starts what is left on both sides (CU52-1, CG52-1,
	// PX52-1); a variant word or a letter after the version is not the
	// family (PX52-7).
	for _, p := range [][2][]modelToken{{ta, tb}, {tb, ta}} {
		long, other := p[0], p[1]
		if len(long) > 1 && len(other) > 0 && long[0].word() && long[1].word() && other[0].word() && (extends(long[1:], other) || extends(other, long[1:])) {
			return true
		}
	}
	// Letters split by a space, dot or dash: the whole names, without those,
	// are the same (PX52-3, decision on #51).
	return len(ta) > 0 && strings.EqualFold(joined(ta), joined(tb))
}

// modelToken is one run of letters, of digits, or one other character, and
// whether a space, dot or dash came before it.
type modelToken struct {
	text  string
	kind  int // 1 letters, 2 digits, 3 any other character
	apart bool
}

func (t modelToken) word() bool { return t.kind == 1 }

// modelTokens splits a model name at spaces, dots and dashes (a tab, a dot,
// or any character in the Unicode category Zs or Pd), and between
// runs of letters and of digits. Any other character is a token of its own,
// so it must match as written (CG52-2, PX52-4).
func modelTokens(s string) []modelToken {
	var out []modelToken
	var cur []rune
	kind, apart := 0, true
	flush := func() {
		if len(cur) > 0 {
			out = append(out, modelToken{string(cur), kind, apart})
			cur, apart = nil, false
		}
	}
	for _, r := range s {
		k := 3
		switch {
		case r == '\t' || r == '.' || unicode.Is(unicode.Zs, r) || unicode.Is(unicode.Pd, r):
			// Unicode categories Zs and Pd, a non-breaking space or
			// hyphen included (PX52-10); not a format character such as
			// a zero-width space, nor a minus sign or a line separator
			// (PX52-14, a documented limit).
			flush()
			kind, apart = 0, true
			continue
		case unicode.IsLetter(r):
			k = 1
		case r >= '0' && r <= '9':
			k = 2
		}
		if k != kind || k == 3 {
			flush()
		}
		kind = k
		cur = append(cur, r)
	}
	flush()
	return out
}

// extends reports whether long is short followed only by words, each apart
// from what comes before it, such as a variant's name. A following number is
// another version, and letters attached to a version are another model
// (`GPT-4o`), not a variant (PX52-2).
func extends(long, short []modelToken) bool {
	if len(short) == 0 || len(long) < len(short) {
		return false
	}
	for i := range short {
		if long[i].kind != short[i].kind || !strings.EqualFold(long[i].text, short[i].text) {
			return false
		}
	}
	for _, t := range long[len(short):] {
		if !t.word() || !t.apart {
			return false
		}
	}
	// A variant names a model, so there must be one before it: a letter or
	// a digit, not punctuation alone (PX52-13).
	if len(long) > len(short) {
		for _, t := range short {
			if t.kind == 1 || t.kind == 2 {
				return true
			}
		}
		return false
	}
	return true
}

// hasWord reports whether a run of tokens holds a word.
func hasWord(ts []modelToken) bool {
	for _, t := range ts {
		if t.word() {
			return true
		}
	}
	return false
}

// joined returns the tokens' text with nothing between them.
func joined(ts []modelToken) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.text)
	}
	return b.String()
}

// splitHeadingActor splits the heading's "Product (model)" into its product
// and model. The person form "PM (a person)" has no model; anything else in
// parentheses is the model.
func splitHeadingActor(headingActor string) (product, model string) {
	product = strings.TrimSpace(headingActor)
	if i := strings.Index(headingActor, " ("); i >= 0 {
		product = strings.TrimSpace(headingActor[:i])
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(headingActor[i+2:]), ")"))
		if inner != "" && !strings.EqualFold(inner, "a person") {
			model = inner
		}
	}
	return product, model
}

// ActorProductModel parses the exact product and declared model from an Actor field.
func ActorProductModel(actorField string) (product, model string) {
	v := strings.TrimSpace(actorField)
	product, rest := v, ""
	if i := strings.Index(v, ","); i >= 0 {
		product, rest = v[:i], v[i:]
	}
	// The product ends where a parenthesised note such as "(GPT-6.2 Sol)"
	// or "(self-declared)" begins, as in a heading's actor.
	if i := strings.Index(product, " ("); i >= 0 {
		product = product[:i]
	}
	return strings.TrimSpace(product), fieldModel(rest)
}

// SameActorProduct compares exact declared product names; prefixes are not matches.
func SameActorProduct(a, b string) bool {
	pa, _ := ActorProductModel(a)
	pb, _ := ActorProductModel(b)
	return pa != "" && pa == pb
}

// SameActorModel compares declared models with the existing #51 sameModel rule.
func SameActorModel(a, b string) bool {
	_, ma := ActorProductModel(a)
	_, mb := ActorProductModel(b)
	if ma == "" || mb == "" {
		return ma == mb
	}
	return sameModel(ma, mb)
}

// SameActorHolder compares exact products and #51-equivalent models.
func SameActorHolder(a, b string) bool {
	return SameActorProduct(a, b) && SameActorModel(a, b)
}

// fieldModel returns the model the Actor field declares right after the
// product name ("model X" in "Product, model X (self-declared)"), or "" when
// it declares none.
func fieldModel(afterProduct string) string {
	// The model is declared right after the product, as ", model X"; a
	// "model" later in the field, or in another word, declares none
	// (PX52-6).
	t := strings.TrimSpace(afterProduct)
	if !strings.HasPrefix(t, ",") {
		return ""
	}
	t = strings.TrimSpace(t[1:])
	if !strings.HasPrefix(t, "model ") {
		return ""
	}
	m := strings.TrimSpace(t[len("model "):])
	// The model runs to the first "(" or ",", so a model name may hold
	// spaces, such as "Claude Opus 5.5" (#51).
	if j := strings.IndexAny(m, "(,"); j >= 0 {
		m = m[:j]
	}
	return strings.TrimSpace(m)
}

// Check parses md and returns one problem string per rule violation. An empty
// slice means the file passes.
func Check(md string, opt Options) []string {
	var problems []string
	entries := Parse(md)
	ids := map[string]bool{}
	byID := map[string]Entry{}
	firstLine := map[string]int{}
	for _, e := range entries {
		if v, ok := e.Fields["Entry ID"]; ok {
			ids[v] = true
			if _, seen := byID[v]; !seen {
				byID[v] = e
				firstLine[v] = e.Line
			}
		}
	}

	problems = append(problems, NearMisses(md)...)
	v02 := opt.Protocol.Has02Rules()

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

		// E2: entry-ID form, a time that exists, and one entry per ID.
		if v, ok := e.Fields["Entry ID"]; ok && !WellFormedID(v, opt.Protocol) {
			if v02 {
				at("E2: entry ID %q does not match ^[A-Z]{2}-[0-9]{8}T[0-9]{6}Z$, optionally followed by a suffix of -2 or more", v)
			} else {
				at("E2: entry ID %q does not match ^[A-Z]{2}-[0-9]{8}T[0-9]{6}Z$", v)
			}
		} else if ok {
			if _, err := time.Parse("20060102T150405", v[3:18]); err != nil {
				at("E2: entry ID %q is not a real date and time", v)
			}
			if firstLine[v] != e.Line {
				at("E2: entry ID %s is used by more than one entry (first at line %d)", v, firstLine[v])
			}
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
		// A commit field must start with a commit ID; free text may follow.
		requireCommitID := func(f string) {
			if v, ok := e.Fields[f]; ok && strings.TrimSpace(v) != "" && !commitIDRe.MatchString(strings.TrimSpace(v)) {
				at("E6: %s %q does not start with a commit ID (7 to 40 hexadecimal characters)", f, strings.TrimSpace(v))
			}
		}
		switch e.Type {
		case "CLAIM":
			requireNonEmpty("Scope", "Base commit")
			requireCommitID("Base commit")
		case "OUTCOME":
			requireNonEmpty("Head commit", "Result")
			requireCommitID("Head commit")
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
			} else if !enumValue(e.Fields["Decision"], decisionValues, []string{"Person", "Posted by", "Reason"}) {
				at("E6: Decision %q is not one of the six values followed only by its Person, Posted by and Reason fields", e.Fields["Decision"])
			}
			// Only a person decides, so a DECISION names the person.
			person := strings.TrimSpace(e.Fields["Person"])
			if m := personRe.FindStringSubmatch(e.Fields["Decision"]); person == "" && m != nil {
				person = strings.TrimSpace(m[1])
			}
			if person == "" {
				at("E6: a DECISION requires Person: only a person decides, and the entry names them")
			}
		}
		if e.Type == "CHECK" {
			if _, ok := e.Fields["Method"]; !ok {
				at("E6: a CHECK requires Method")
			} else if !enumValue(e.Fields["Method"], methodValues, []string{"Verdict"}) {
				at("E6: Method %q is neither inspected nor reproduced followed only by its Verdict field", strings.TrimSpace(e.Fields["Method"]))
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

		// E7: an author cannot check its own assertion. A CHECK whose actor
		// is the actor of an OUTCOME or STATUS it cites is that author.
		if e.Type == "CHECK" {
			for _, tok := range splitIDs(e.Fields["Cites"]) {
				if c, ok := byID[tok]; ok && (c.Type == "OUTCOME" || c.Type == "STATUS") &&
					strings.EqualFold(strings.TrimSpace(c.Actor), strings.TrimSpace(e.Actor)) {
					at("E7: a CHECK of %s by its own author: an author cannot mark its own assertion as checked", tok)
				}
			}
		}

		// E9: an entry never cites itself.
		if self := strings.TrimSpace(e.Fields["Entry ID"]); self != "" {
			for _, tok := range splitIDs(e.Fields["Cites"]) {
				if tok == self {
					at("E9: entry %s cites itself", self)
				}
			}
		}

		// E9: a Supersedes names an earlier entry in the same file. With
		// external citations allowed, it may name one outside the file, but
		// it is still a well-formed entry ID, and never this entry or a
		// later one.
		self := strings.TrimSpace(e.Fields["Entry ID"])
		// A value of separators only (`,;`), with any white space between
		// them, a non-breaking space included, names no entry at all
		// (PX46-13).
		for _, f := range []string{"Cites", "Supersedes"} {
			if v, ok := e.Fields[f]; ok && v != "" && strings.TrimFunc(v, func(r rune) bool { return unicode.IsSpace(r) || r == ',' || r == ';' }) == "" {
				at("E9: %s holds no entry ID, only separators", f)
			}
		}
		for _, tok := range splitIDs(e.Fields["Supersedes"]) {
			switch {
			case !WellFormedID(tok, opt.Protocol):
				at("E9: %q in Supersedes is not a well-formed entry ID", tok)
			case tok == self:
				at("E9: Supersedes names %s, the entry itself", self)
			case ids[tok] && firstLine[tok] > e.Line:
				at("E9: Supersedes names %s, which comes after this entry", tok)
			case !ids[tok] && !opt.AllowExternalCites:
				at("E9: Supersedes names %s, which is not in this file", tok)
			}
		}

		// E10 and E11: the 0.2 fields.
		if v02 {
			checkV02(e, byID, at)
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
		// say) is reported, not silently passed. With external citations
		// allowed, a cited entry may be outside the file, but the form is
		// still checked.
		if cites, ok := e.Fields["Cites"]; ok {
			for _, tok := range strings.FieldsFunc(cites, func(r rune) bool { return r == ',' || r == ';' }) {
				tok = strings.TrimSpace(tok)
				if tok == "" {
					continue
				}
				if !WellFormedID(tok, opt.Protocol) {
					at("E9: %q in Cites is not a well-formed entry ID", tok)
					continue
				}
				if !ids[tok] && !opt.AllowExternalCites {
					at("E9: cited entry ID %s is not in this file", tok)
				}
			}
		}
	}
	return problems
}

// splitIDs splits a Cites or Supersedes value into its comma- or
// semicolon-separated tokens, trimmed, with empty ones left out.
func splitIDs(v string) []string {
	var out []string
	for _, tok := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' }) {
		if tok = strings.TrimSpace(tok); tok != "" {
			out = append(out, tok)
		}
	}
	return out
}
