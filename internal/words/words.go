// Package words counts the words of the paste-in block: the first fenced
// code block in docs/paste-in-block.md, counted as whitespace-separated
// tokens, which must be under 300.
package words

import (
	"fmt"
	"os"
	"strings"
)

// CheckFile reads path, takes the first fenced code block and counts its
// whitespace-separated tokens. It returns a human-readable message and whether
// the check passed. A missing file is reported as skipped and passes, because
// docs/paste-in-block.md does not exist until #6 lands.
func CheckFile(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "skipped: file absent", true
		}
		return fmt.Sprintf("words: %v", err), false
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	// The block opens with three or more backticks or tildes, and closes
	// only at a line of the same character, at least as long, with nothing
	// after it: a four-backtick block can hold a three-backtick fence.
	run := func(line string) (byte, int) {
		if line == "" || (line[0] != '`' && line[0] != '~') {
			return 0, 0
		}
		n := 0
		for n < len(line) && line[n] == line[0] {
			n++
		}
		return line[0], n
	}
	start, ch, width := -1, byte(0), 0
	for i, line := range lines {
		if c, n := run(line); n >= 3 {
			start, ch, width = i+1, c, n
			break
		}
	}
	if start < 0 {
		return fmt.Sprintf("words: %s has no fenced code block", path), false
	}
	var block []string
	for _, line := range lines[start:] {
		if c, n := run(line); c == ch && n >= width && strings.TrimSpace(line[n:]) == "" {
			break
		}
		block = append(block, line)
	}
	count := len(strings.Fields(strings.Join(block, " ")))
	if count < 300 {
		return fmt.Sprintf("the paste-in block has %d words, under the limit of 300", count), true
	}
	return fmt.Sprintf("the paste-in block has %d words, which is not under 300", count), false
}
