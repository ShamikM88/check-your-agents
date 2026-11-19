package skillgrade

import (
	"strings"
	"testing"
)

// PX49-13: a permuted key's error names the key's own line, blank lines
// counted, and the scenario it answers.
func TestGrade_EntryTypes_PermutedKeyLineNumber(t *testing.T) {
	key := "\nRELEASE\nCLAIM\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n"
	_, err := Grade("entry-types", []byte(key), goodTypes)
	if err == nil || !strings.Contains(err.Error(), "line 2 of the key is RELEASE") {
		t.Errorf("expected the error to name line 2 of the key, got %v", err)
	}
}
