package frozen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// At 0.3 planning the PRD that holds the protocol's Appendix A was frozen as
// docs/prd-0.2.md, and docs/prd.md became a short 0.3 PRD that points to
// docs/protocol.md instead of carrying a copy (maintainer, 2026-12-05).

func readRepo(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func TestFrozenPRDHoldsAppendixA(t *testing.T) {
	if PRDPath != "docs/prd-0.2.md" {
		t.Fatalf("PRDPath = %q, want docs/prd-0.2.md", PRDPath)
	}
	if _, ok := ExtractSection(readRepo(t, PRDPath), "## Appendix A", "## Appendix B"); !ok {
		t.Fatalf("%s has no Appendix A", PRDPath)
	}
}

func TestCurrentPRDHasNoProtocolCopy(t *testing.T) {
	prd := readRepo(t, "docs/prd.md")
	if strings.Contains(prd, "Appendix A") {
		t.Fatal("docs/prd.md mentions Appendix A; the 0.3 PRD points to protocol.md instead of carrying a copy")
	}
	for _, link := range []string{"](protocol.md)", "](prd-0.2.md)", "](../README.md)"} {
		if !strings.Contains(prd, link) {
			t.Errorf("docs/prd.md has no link %q", link)
		}
	}
	if !strings.Contains(prd, "> **A snapshot.**") {
		t.Error("docs/prd.md has no snapshot note")
	}
}

// The two protected lines that name the frozen PRD are the wording the
// maintainer approved word for word on 2026-12-05.
func TestApprovedPRDFreezeLines(t *testing.T) {
	cases := map[string]string{
		"docs/protocol.md": "The text between the two markers below is Appendix A of [`docs/prd-0.2.md`](prd-0.2.md), the frozen PRD for 0.1 and 0.2, copied exactly.",
		"AGENTS.md":        "- `LICENSE` and the protocol text (Appendix A of `docs/prd-0.2.md`, `docs/protocol.md`, and the 0.1 text in",
	}
	for path, line := range cases {
		text := readRepo(t, path)
		if !strings.Contains(strings.Join(strings.Fields(text), " "), line) {
			t.Errorf("%s does not carry the approved line %q", path, line)
		}
	}
}
