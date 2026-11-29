package frozen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The PRD is a snapshot of the plan as agreed, and says so before its first
// section, with a link to where the current scope is (#41, PR #100).
func TestPRDSaysItIsASnapshot(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "prd.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	head := text
	if i := strings.Index(text, "\n## "); i >= 0 {
		head = text[:i]
	}
	for _, want := range []string{"**A snapshot.**", "Apart from Appendix A", "[README](../README.md)"} {
		if !strings.Contains(head, want) {
			t.Errorf("docs/prd.md does not say %q before its first section", want)
		}
	}
}
