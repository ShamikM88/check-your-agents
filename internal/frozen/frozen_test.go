package frozen

import (
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "frozen")

func TestFrozen_ExtractMarkers(t *testing.T) {
	text := "before\n<!-- normative:begin -->\ninside\n<!-- normative:end -->\nafter"
	got, ok := ExtractMarkers(text)
	if !ok {
		t.Fatal("markers not found")
	}
	if got != "inside" {
		t.Errorf("got %q, want %q", got, "inside")
	}
	if _, ok := ExtractMarkers("no markers here"); ok {
		t.Error("expected markers to be missing")
	}
}

func TestFrozen_ExtractSection(t *testing.T) {
	text := "## Appendix A: protocol\n\nbody\n\n## Appendix B: other\nmore"
	got, ok := ExtractSection(text, "## Appendix A", "## Appendix B")
	if !ok {
		t.Fatal("headings not found")
	}
	if got != "body" {
		t.Errorf("got %q, want %q", got, "body")
	}
}

func TestFrozen_Normalisation(t *testing.T) {
	got := Normalise("  a  \r\n\r\nb\r\n\r\n")
	if got != "  a\n\nb" {
		t.Errorf("got %q, want %q", got, "  a\n\nb")
	}
}

func TestFrozen_Match(t *testing.T) {
	problems, err := CheckFiles(filepath.Join(dir, "protocol-ok.md"), filepath.Join(dir, "prd-ok.md"))
	if err != nil {
		t.Fatalf("CheckFiles: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("expected the pair to match after normalisation, got %v", problems)
	}
}

func TestFrozen_Mismatch(t *testing.T) {
	problems, err := CheckFiles(filepath.Join(dir, "protocol-bad.md"), filepath.Join(dir, "prd-ok.md"))
	if err != nil {
		t.Fatalf("CheckFiles: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("expected a problem when the normative text has drifted")
	}
}

// TestFrozen_Repo checks the repository's own files: docs/protocol.md's
// normative block must still be Appendix A of docs/prd.md.
func TestFrozen_Repo(t *testing.T) {
	problems, err := CheckFiles(filepath.Join("..", "..", "docs", "protocol.md"), filepath.Join("..", "..", "docs", "prd.md"))
	if err != nil {
		t.Fatalf("CheckFiles: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("the frozen protocol has drifted from Appendix A:\n%s", strings.Join(problems, "\n"))
	}
}
