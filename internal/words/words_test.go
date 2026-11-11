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
