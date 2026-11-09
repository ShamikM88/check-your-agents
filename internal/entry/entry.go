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
package entry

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

// Parse returns every entry found in md, in file order.
func Parse(md string) []Entry {
	return nil // TODO: implement (build commit)
}

// Check parses md and returns one problem string per rule violation. An empty
// slice means the file passes.
func Check(md string, opt Options) []string {
	return nil // TODO: implement (build commit)
}
