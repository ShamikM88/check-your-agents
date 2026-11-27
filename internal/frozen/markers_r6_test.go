package frozen

import "testing"

// Round 6 of the review of #74, PX74-14, CG74-6 and PX74-15: a marker in an
// indented code block is hidden wherever CommonMark starts one, and a marker
// that only continues a paragraph or a list item is not.
func TestMarkerHiddenInIndentedCode(t *testing.T) {
	const m = beginMarker
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"after a blank line", "text\n\n    " + m, true},
		{"on the first line", "    " + m, true},
		{"after a heading", "# Title\n    " + m, true},
		{"after a thematic break", "---\n    " + m, true},
		{"after a starred thematic break", "* * *\n    " + m, true},
		{"after a closing fence", "```\nx\n```\n    " + m, true},
		{"in a block quote", "> x\n>\n>     " + m, true},
		{"spaces then a tab", "text\n\n  \t" + m, true},
		{"after another code line", "    x\n    " + m, true},
		{"after code and a blank line", "    x\n\n    " + m, true},
		{"in a list item, past its content column", "- item\n\n        " + m, true},
		{"after a list has ended", "- item\n\nback\n\n    " + m, true},
		{"after a fence holding a list marker", "```\n- item\n```\n\n    " + m, true},
		{"after a comment holding a list marker", "<!--\n- item\n-->\n\n    " + m, true},
		{"continuing a paragraph", "text\n    " + m, false},
		{"continuing a list item", "- item\n\n    " + m, false},
		{"continuing a list item after a lazy line", "- item\nlazy\n\n    " + m, false},
		{"continuing a quoted paragraph", "> text\n>     " + m, false},
		{"three spaces", "text\n\n   " + m, false},
	} {
		if got := markerHidden(tc.text, m); got != tc.want {
			t.Errorf("%s: markerHidden = %v, want %v", tc.name, got, tc.want)
		}
	}
}
