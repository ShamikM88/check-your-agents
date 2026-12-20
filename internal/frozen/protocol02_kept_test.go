package frozen

import (
	"path/filepath"
	"testing"
)

// #124: protocol 0.2 is kept, frozen, in docs/protocol-0.2.md for ledgers
// that state 0.2. Its normative block still matches Appendix A of the 0.2 PRD
// and the 0.2 pin.
func TestProtocol02KeptAndPinned(t *testing.T) {
	problems, err := CheckPinned(filepath.Join("..", "..", "docs", "protocol-0.2.md"), filepath.Join("..", "..", filepath.FromSlash(PRDPath)), Protocol02SHA256)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %v", problems)
	}
}
