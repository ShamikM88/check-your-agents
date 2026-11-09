// Package frozen checks that the normative block of docs/protocol.md still
// matches Appendix A of docs/prd.md byte for byte after normalisation.
package frozen

// ExtractMarkers returns the text between "<!-- normative:begin -->" and
// "<!-- normative:end -->" (marker lines excluded), and whether both markers
// were found.
func ExtractMarkers(text string) (string, bool) {
	return "", false // TODO: implement (build commit)
}

// ExtractSection returns the text between the line starting with startHeading
// and the next line starting with endHeading (heading lines excluded), and
// whether both were found.
func ExtractSection(text, startHeading, endHeading string) (string, bool) {
	return "", false // TODO: implement (build commit)
}

// Normalise converts line endings to LF, strips trailing whitespace from each
// line, and removes leading and trailing blank lines.
func Normalise(s string) string {
	return "" // TODO: implement (build commit)
}

// CheckFiles compares the two normalised blocks and returns a problem per
// difference found. An empty slice means the copy is still exact.
func CheckFiles(protocolPath, prdPath string) ([]string, error) {
	return nil, nil // TODO: implement (build commit)
}
