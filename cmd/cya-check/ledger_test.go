package main

import "testing"

// Issue #38: the plain-text comments of the timed first run passed the
// entries check because it found nothing to check.
func TestEntriesCommand_Comments(t *testing.T) {
	ok, err := runEntries([]string{"--comments", "../../testdata/ledger/comments-ok.json", "--issue", "9"})
	if err != nil || len(ok) != 0 {
		t.Fatalf("expected the two entries on issue 9 to pass, got %v %v", ok, err)
	}
	plain, err := runEntries([]string{"--comments", "../../testdata/ledger/comments-plain-text.json", "--issue", "9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != 3 {
		t.Fatalf("expected each of the three plain-text comments to be reported, got %v", plain)
	}
	if _, err := runEntries([]string{"--comments", "../../testdata/ledger/comments-ok.json"}); err == nil {
		t.Error("--comments without --issue must be a usage error")
	}
	none, err := runEntries([]string{"--comments", "../../testdata/ledger/comments-ok.json", "--issue", "12"})
	if err != nil || len(none) == 0 {
		t.Errorf("an issue with no comment in the snapshot must be reported, got %v %v", none, err)
	}
}
