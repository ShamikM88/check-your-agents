package frozen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #65: the current protocol is 0.2, pinned; the 0.1 text is kept in
// docs/protocol-0.1.md and stays pinned by its own hash.

func readDoc(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestProtocol01IsKeptAndPinned(t *testing.T) {
	problems, err := CheckPinnedMarkers(filepath.Join("..", "..", "docs", "protocol-0.1.md"), Protocol01SHA256)
	if err != nil || len(problems) != 0 {
		t.Fatalf("docs/protocol-0.1.md: want the 0.1 pin, got %v %v", err, problems)
	}
	if Protocol02SHA256 == Protocol01SHA256 {
		t.Fatal("the 0.2 pin must differ from the 0.1 pin")
	}
}

// changeOneCharacter changes the first "claim" inside the normative text to
// "Claim": one character, inside the hashed block.
func changeOneCharacter(t *testing.T, text, after string) string {
	t.Helper()
	i := strings.Index(text, after)
	if i < 0 {
		t.Fatalf("no %q in the text", after)
	}
	j := strings.Index(text[i:], "claim")
	if j < 0 {
		t.Fatal("no claim after the start of the normative text")
	}
	return text[:i+j] + "C" + text[i+j+1:]
}

func TestProtocol02OneCharacterChangeFails(t *testing.T) {
	proto, prd := readDoc(t, "protocol.md"), readDoc(t, "prd.md")
	for _, tc := range []struct{ name, proto, prd string }{
		{"protocol.md", changeOneCharacter(t, proto, "<!-- normative:begin -->"), prd},
		{"prd.md", proto, changeOneCharacter(t, prd, "## Appendix A: protocol")},
		{"both copies", changeOneCharacter(t, proto, "<!-- normative:begin -->"), changeOneCharacter(t, prd, "## Appendix A: protocol")},
	} {
		problems, err := CheckPinned(writeTemp(t, "protocol.md", tc.proto), writeTemp(t, "prd.md", tc.prd), CurrentSHA256)
		if err != nil || len(problems) == 0 {
			t.Errorf("%s changed by one character: want a problem, got %v %v", tc.name, err, problems)
		}
	}
	kept := changeOneCharacter(t, readDoc(t, "protocol-0.1.md"), "<!-- normative:begin -->")
	if problems, err := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", kept), Protocol01SHA256); err != nil || len(problems) == 0 {
		t.Errorf("protocol-0.1.md changed by one character: want a problem, got %v %v", err, problems)
	}
}
