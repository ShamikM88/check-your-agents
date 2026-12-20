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
// maintainer approved word for word on 2026-12-05; the AGENTS.md line names
// the kept 0.2 text too, in the wording approved on 2026-12-20 (#124, D2 A). Each whole line is pinned
// (CG107-2): the approved sentence in docs/protocol.md is followed on the
// same line by the start of the next, unchanged sentence.
func TestApprovedPRDFreezeLines(t *testing.T) {
	cases := []struct{ path, prefix, line string }{
		{"docs/protocol-0.2.md", "The text between the two markers below is",
			"The text between the two markers below is Appendix A of [`docs/prd-0.2.md`](prd-0.2.md), the frozen PRD for 0.1 and 0.2, copied exactly. It is the"},
		{"docs/protocol-0.1.md", "The text between the two markers below is",
			"The text between the two markers below is Appendix A of the PRD as frozen on 7 November 2026, copied exactly. That PRD is now [`docs/prd-0.2.md`](prd-0.2.md), whose Appendix A holds protocol 0.2. It is the"},
		{"AGENTS.md", "- `LICENSE` and the protocol text",
			"- `LICENSE` and the protocol text (Appendix A of `docs/prd-0.2.md`, `docs/protocol.md`, the 0.2 text in"},
	}
	for _, c := range cases {
		var found []string
		for _, l := range strings.Split(readRepo(t, c.path), "\n") {
			if strings.HasPrefix(l, c.prefix) {
				found = append(found, strings.TrimRight(l, " \t"))
			}
		}
		if len(found) != 1 || found[0] != c.line {
			t.Errorf("%s: lines starting %q = %q, want exactly %q", c.path, c.prefix, found, c.line)
		}
	}
	// The AGENTS.md sentence goes on to the next line, unchanged (CU107-2).
	agents := strings.Split(readRepo(t, "AGENTS.md"), "\n")
	const next = "  `docs/protocol-0.2.md`, and the 0.1 text in `docs/protocol-0.1.md`) change only with the maintainer's explicit approval. A change to the protocol is a versioned protocol change."
	for i, l := range agents {
		if strings.HasPrefix(l, "- `LICENSE` and the protocol text") {
			if i+1 >= len(agents) || strings.TrimRight(agents[i+1], " \t") != next {
				t.Errorf("AGENTS.md: the line after the protected-content line is not %q", next)
			}
		}
	}
}
