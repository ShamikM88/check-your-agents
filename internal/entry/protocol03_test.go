package entry

import (
	"os"
	"strings"
	"testing"
)

// #124: protocol 0.3 is a version the checks know, and it keeps the 0.2
// Entry ID form.
func TestProtocol03(t *testing.T) {
	p, err := ParseProtocol("0.3")
	if err != nil || p != Protocol03 {
		t.Fatalf("ParseProtocol(0.3) = %q, %v", p, err)
	}
	if !WellFormedID("PX-20261112T090000Z-2", Protocol03) {
		t.Error("0.3 should accept a suffixed Entry ID, as 0.2 does")
	}
	if WellFormedID("PX-20261112T0900Z", Protocol03) {
		t.Error("0.3 should refuse an Entry ID without seconds")
	}
	if _, err := ParseProtocol("0.4"); err == nil {
		t.Error("0.4 is not a protocol version yet")
	}
}

// CG133-3 (round 2): the check-suite page says which versions a ledger may
// declare, and 0.3 is one of them.
func TestChecksPageNamesProtocol03(t *testing.T) {
	b, err := os.ReadFile("../../docs/checks.md")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(b)), " ")
	if strings.Contains(text, "Only `0.1` and `0.2` are accepted") {
		t.Error("docs/checks.md still says only 0.1 and 0.2 are accepted")
	}
	if !strings.Contains(text, "Only `0.1`, `0.2` and `0.3` are accepted") {
		t.Error("docs/checks.md does not say 0.1, 0.2 and 0.3 are accepted")
	}
}
