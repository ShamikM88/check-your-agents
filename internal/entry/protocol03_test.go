package entry

import "testing"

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
