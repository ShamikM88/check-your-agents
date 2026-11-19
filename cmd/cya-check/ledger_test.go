package main

import (
	"strings"
	"testing"
)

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

// PX46-3: the snapshot's comments are checked in ID order, which is the
// order they were posted. Here the later comment, 702, is listed first; the
// duplicate entry ID is the later one's, so 702 is the one reported.
func TestEntriesCommand_CommentsInIDOrder(t *testing.T) {
	problems, err := runEntries([]string{"--comments", "../../testdata/ledger/comments-unsorted.json", "--issue", "9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "comment 702") {
		t.Fatalf("expected one duplicate-ID problem naming comment 702, got %v", problems)
	}
}
