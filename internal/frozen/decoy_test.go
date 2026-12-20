package frozen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The pin must protect the only Appendix A and the only normative block,
// not the first of several. Each case starts from the repository's own
// files, keeps an unchanged copy first, and edits a second copy.

func repoFiles(t *testing.T) (proto, prd string) {
	t.Helper()
	p, err := os.ReadFile(filepath.Join("..", "..", "docs", "protocol-0.2.md"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(PRDPath)))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(p), "\r\n", "\n"), strings.ReplaceAll(string(d), "\r\n", "\n")
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFrozen_Pinned_DecoyAppendixFirst(t *testing.T) {
	proto, prd := repoFiles(t)
	block, ok := ExtractSection(prd, "## Appendix A", "## Appendix B")
	if !ok {
		t.Fatal("docs/prd-0.2.md has no Appendix A")
	}
	i := strings.Index(prd, "## Appendix A")
	// An unchanged decoy before the real appendices, then the real
	// Appendix A edited.
	decoy := "## Appendix A: protocol\n\n" + block + "\n\n## Appendix B: decoy\n\n"
	real := strings.Replace(prd[i:], "CLAIM", "CLAIMED", 1)
	path := writeTemp(t, "prd.md", prd[:i]+decoy+real)
	problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), path, Protocol02SHA256)
	if err != nil {
		t.Fatal(err)
	}
	// CU43-1: the problem must be the duplicate Appendix A heading itself.
	if !strings.Contains(strings.Join(problems, "\n"), `"## Appendix A" appears 2 times`) {
		t.Fatalf("a second Appendix A heading must be reported as such: the pin would read the decoy; got %v", problems)
	}
}

func TestFrozen_Pinned_SecondMarkerPair(t *testing.T) {
	proto, prd := repoFiles(t)
	block, ok := ExtractMarkers(proto)
	if !ok {
		t.Fatal("docs/protocol.md has no normative markers")
	}
	i := strings.Index(proto, "<!-- normative:begin -->")
	decoy := "<!-- normative:begin -->\n" + block + "\n<!-- normative:end -->\n\n"
	real := strings.Replace(proto[i:], "CLAIM", "CLAIMED", 1)
	path := writeTemp(t, "protocol.md", proto[:i]+decoy+real)
	problems, err := CheckPinned(path, writeTemp(t, "prd.md", prd), Protocol02SHA256)
	if err != nil {
		t.Fatal(err)
	}
	// CU43-1: the problem must be the duplicate begin marker itself.
	if !strings.Contains(strings.Join(problems, "\n"), `"<!-- normative:begin -->" appears 2 times`) {
		t.Fatalf("a second normative marker pair must be reported as such: the comparison would read the decoy; got %v", problems)
	}
}
