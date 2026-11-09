// Package words counts the words of the paste-in block.
package words

// CheckFile reads path, takes the first fenced code block and counts its
// whitespace-separated tokens. It returns a human-readable message and whether
// the check passed. A missing file is reported as skipped and passes, because
// docs/paste-in-block.md does not exist until #6 lands.
func CheckFile(path string) (string, bool) {
	return "", false // TODO: implement (build commit)
}
