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
	proto, prd := readDoc(t, "protocol.md"), readDoc(t, "prd-0.2.md")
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

// PX74-1: a pinned block hidden inside an HTML comment, with other text
// shown after it, does not pass, on the kept 0.1 page or on the pair.
func TestPinnedBlockHiddenInACommentFails(t *testing.T) {
	hide := func(text string) string {
		i := strings.Index(text, "<!-- normative:begin -->")
		j := strings.Index(text, "<!-- normative:end -->") + len("<!-- normative:end -->")
		return text[:i] + "<!--\n" + text[i:j] + "\n-->\n\nSomething else entirely.\n" + text[j:]
	}
	kept := hide(strings.ReplaceAll(readDoc(t, "protocol-0.1.md"), "\r\n", "\n"))
	if problems, err := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", kept), Protocol01SHA256); err != nil || len(problems) == 0 {
		t.Errorf("kept page: want a problem, got %v %v", err, problems)
	}
	proto := hide(strings.ReplaceAll(readDoc(t, "protocol.md"), "\r\n", "\n"))
	if problems, err := CheckPinned(writeTemp(t, "protocol.md", proto), writeTemp(t, "prd.md", readDoc(t, "prd-0.2.md")), CurrentSHA256); err != nil || len(problems) == 0 {
		t.Errorf("pair: want a problem, got %v %v", err, problems)
	}
	// The kept page needs its end marker exactly once too.
	noEnd := strings.Replace(strings.ReplaceAll(readDoc(t, "protocol-0.1.md"), "\r\n", "\n"), "<!-- normative:end -->", "", 1)
	if problems, _ := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", noEnd), Protocol01SHA256); len(problems) == 0 {
		t.Error("kept page without its end marker: want a problem")
	}
}

// PX74-6: a block in a fence is hidden too; PX74-7: a comment that closes on
// the marker's line, before the marker, does not hide it.
func TestPinnedBlockInAFenceAndAClosedComment(t *testing.T) {
	text := strings.ReplaceAll(readDoc(t, "protocol-0.1.md"), "\r\n", "\n")
	i := strings.Index(text, "<!-- normative:begin -->")
	j := strings.Index(text, "<!-- normative:end -->") + len("<!-- normative:end -->")
	fenced := text[:i] + "````markdown\n" + text[i:j] + "\n````\n\nSomething else entirely.\n" + text[j:]
	if problems, _ := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", fenced), Protocol01SHA256); len(problems) == 0 {
		t.Error("a pinned block in a fence: want a problem")
	}
	closed := text[:i] + "<!-- a note\n-->" + text[i:]
	if problems, err := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", closed), Protocol01SHA256); err != nil || len(problems) != 0 {
		t.Errorf("a comment closed before the marker on its line: want no problem, got %v %v", err, problems)
	}
}

// PX74-10, CG74-3: on the marker's own line, a comment that closes before the
// marker does not hide it, and one that opens before it does.
func TestPinnedMarkerSameLineComments(t *testing.T) {
	text := strings.ReplaceAll(readDoc(t, "protocol-0.1.md"), "\r\n", "\n")
	i := strings.Index(text, "<!-- normative:begin -->")
	closed := text[:i] + "<!-- a note --> " + text[i:]
	if problems, err := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", closed), Protocol01SHA256); err != nil || len(problems) != 0 {
		t.Errorf("a comment closed before the marker on its line: want no problem, got %v %v", err, problems)
	}
	opened := text[:i] + "<!-- a note " + text[i:]
	if problems, _ := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", opened), Protocol01SHA256); len(problems) == 0 {
		t.Error("a comment opened before the marker on its line: want a problem")
	}
}

// PX74-13: a marker in an indented code block is hidden: four spaces or a tab
// after a blank line, outside a list. Four spaces that continue a paragraph
// are not code, so the marker there is not hidden.
func TestPinnedMarkerInIndentedCode(t *testing.T) {
	text := strings.ReplaceAll(readDoc(t, "protocol-0.1.md"), "\r\n", "\n")
	i := strings.Index(text, "<!-- normative:begin -->")
	for name, indent := range map[string]string{"spaces": "\n    ", "a tab": "\n\t"} {
		code := text[:i] + indent + text[i:]
		if problems, _ := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", code), Protocol01SHA256); len(problems) == 0 {
			t.Errorf("a marker in code indented by %s: want a problem", name)
		}
	}
	para := text[:i] + "\nA paragraph line.\n    " + text[i:]
	if problems, err := CheckPinnedMarkers(writeTemp(t, "protocol-0.1.md", para), Protocol01SHA256); err != nil || len(problems) != 0 {
		t.Errorf("a marker that continues a paragraph: want no problem, got %v %v", err, problems)
	}
}
