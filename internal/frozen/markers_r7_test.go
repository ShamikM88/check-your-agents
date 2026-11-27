package frozen

import "testing"

// Round 7 of the review of #74, CG74-7: containers nest in either order, each
// line's prefixes are read in that order, and a tab is expanded from its own
// column, so the indent that makes code is the one past every container.
func TestMarkerHiddenInNestedContainers(t *testing.T) {
	const m = beginMarker
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"a block quote in a list item", "- > item\n  >\n  >     " + m, true},
		{"a list item in a block quote, past its content column", "> - item\n>\n>         " + m, true},
		{"a list item in a block quote, continuing it", "> - item\n>\n>     " + m, false},
		{"a block quote in a list item, continuing the quote", "- > item\n  >     " + m, false},
		{"a second list item", "- a\n- b\n\n      " + m, true},
		{"a second list item, continuing it", "- a\n- b\n\n    " + m, false},
		{"a quote ended by a blank line", "> x\n\n    " + m, true},
		{"after code in a quote, without the marker", ">     code\n    " + m, true},
		{"a lazy paragraph line in a quote", "> para\n    " + m, false},
		{"a wide list marker, continuing the item", "10. item\n\n      " + m, false},
		{"a quote that ends a list item", "- x\n> q\n\n    " + m, true},
		{"two tabs after a quote marker", ">\t\t" + m, true},
		{"a tab after a quote marker and four spaces", "text\n\n>\t    " + m, true},
		{"two spaces and a tab after a quote marker", ">  \t" + m, false},
		{"a space and a tab after a quote marker", "> x\n>\n> \t" + m, false},
	} {
		if got := markerHidden(tc.text, m); got != tc.want {
			t.Errorf("%s: markerHidden = %v, want %v", tc.name, got, tc.want)
		}
	}
}
