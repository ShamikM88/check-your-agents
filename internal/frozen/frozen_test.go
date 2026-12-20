package frozen

import (
	"os"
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

// TestFrozen_Repo checks the repository's own files: the kept 0.2 text,
// docs/protocol-0.2.md, must still be Appendix A of docs/prd-0.2.md (#124).
func TestFrozen_Repo(t *testing.T) {
	problems, err := CheckFiles(filepath.Join("..", "..", "docs", "protocol-0.2.md"), filepath.Join("..", "..", filepath.FromSlash(PRDPath)))
	if err != nil {
		t.Fatalf("CheckFiles: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("the frozen protocol has drifted from Appendix A:\n%s", strings.Join(problems, "\n"))
	}
}

// TestFrozen_Pinned_Repo checks the repository's own files against their
// pins: the kept 0.2 pair against the 0.2 hash, and docs/protocol.md against
// the current protocol's, 0.3 (#65, #124).
func TestFrozen_Pinned_Repo(t *testing.T) {
	current, err := CheckPinnedMarkers(filepath.Join("..", "..", "docs", "protocol.md"), CurrentSHA256)
	if err != nil || len(current) != 0 {
		t.Fatalf("docs/protocol.md is not the pinned current protocol: %v %v", current, err)
	}
	problems, err := CheckPinned(filepath.Join("..", "..", "docs", "protocol-0.2.md"), filepath.Join("..", "..", filepath.FromSlash(PRDPath)), Protocol02SHA256)
	if err != nil {
		t.Fatalf("CheckPinned: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("the frozen protocol no longer has the pinned hash:\n%s", strings.Join(problems, "\n"))
	}
}

// TestFrozen_Pinned_BothCopiesChanged is the case the pair comparison
// cannot see: the same edit made to Appendix A and to its copy. The two
// still match each other, so only the pinned hash catches it.
func TestFrozen_Pinned_BothCopiesChanged(t *testing.T) {
	problems, err := CheckFiles(filepath.Join(dir, "protocol-ok.md"), filepath.Join(dir, "prd-ok.md"))
	if err != nil || len(problems) != 0 {
		t.Fatalf("the fixture pair must match each other first: %v %v", problems, err)
	}
	problems, err = CheckPinned(filepath.Join(dir, "protocol-ok.md"), filepath.Join(dir, "prd-ok.md"), Protocol01SHA256)
	if err != nil {
		t.Fatalf("CheckPinned: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("a pair that matches each other but is not protocol 0.1 must fail the pinned check")
	}
	if !strings.Contains(strings.Join(problems, "\n"), "maintainer") {
		t.Errorf("the message should say a protocol change needs the maintainer's approval, got %v", problems)
	}
}

func TestFrozen_Pinned_HashOfFixture(t *testing.T) {
	// The fixture pair passes when pinned to its own hash, so the check
	// is the hash and nothing else.
	data, err := os.ReadFile(filepath.Join(dir, "prd-ok.md"))
	if err != nil {
		t.Fatal(err)
	}
	block, ok := ExtractSection(strings.ReplaceAll(string(data), "\r\n", "\n"), "## Appendix A", "## Appendix B")
	if !ok {
		t.Fatal("fixture has no Appendix A")
	}
	problems, err := CheckPinned(filepath.Join(dir, "protocol-ok.md"), filepath.Join(dir, "prd-ok.md"), Hash(block))
	if err != nil || len(problems) != 0 {
		t.Fatalf("expected the fixture to pass against its own hash, got %v %v", problems, err)
	}
}
