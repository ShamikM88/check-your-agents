package words

import (
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "words")

func TestWords_Under300(t *testing.T) {
	msg, ok := CheckFile(filepath.Join(dir, "under-299.md"))
	if !ok {
		t.Fatalf("expected 299 words to pass, got: %s", msg)
	}
}

func TestWords_Exactly300(t *testing.T) {
	msg, ok := CheckFile(filepath.Join(dir, "exactly-300.md"))
	if ok {
		t.Fatal("expected 300 words to fail (the limit is under 300)")
	}
	if !strings.Contains(msg, "300") {
		t.Errorf("expected the message to state the count, got: %s", msg)
	}
}

func TestWords_Absent(t *testing.T) {
	msg, ok := CheckFile(filepath.Join(dir, "does-not-exist.md"))
	if !ok {
		t.Fatalf("expected a missing file to be skipped and pass, got: %s", msg)
	}
	if !strings.Contains(msg, "skipped") {
		t.Errorf("expected the message to say skipped, got: %s", msg)
	}
}

// The block on docs/paste-in-block.md is opened with four backticks so that
// it can hold a three-backtick fence. The count used to stop at the first
// line starting with three backticks, so words after an inner fence were
// not counted (#40, CL-19).
func TestWords_InnerFenceDoesNotEndTheBlock(t *testing.T) {
	msg, ok := CheckFile(filepath.Join(dir, "inner-fence.md"))
	// CU48-1: the failure must be the word count, not a missing block.
	if ok || !strings.Contains(msg, "which is not under 300") {
		t.Fatalf("expected the 400 words after the inner fence to be counted, got: %s", msg)
	}
}

// PX48-3: a fence line with text after it does not close the block, so
// the words after it are counted.
func TestWords_TextAfterAFenceDoesNotCloseTheBlock(t *testing.T) {
	msg, ok := CheckFile(filepath.Join(dir, "text-after-fence.md"))
	if ok || !strings.Contains(msg, "which is not under 300") {
		t.Fatalf("expected the 400 words after the fence-like line to be counted, got: %s", msg)
	}
}
