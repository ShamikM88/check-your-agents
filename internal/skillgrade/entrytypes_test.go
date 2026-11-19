package skillgrade

import (
	"path/filepath"
	"strings"
	"testing"
)

// The cold-reader test for #4: a fresh session, given only docs/protocol.md
// and the seven scenarios, names one entry type per scenario. The reply is
// graded against testdata/protocol/entry-type-key.txt, the key PR #14
// committed, instead of by `diff`.

func entryKey(t *testing.T) []byte {
	t.Helper()
	b := read(t, filepath.Join("..", "protocol", "entry-type-key.txt"))
	return []byte(b)
}

const goodTypes = "CLAIM\nRELEASE\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n"

func gradeTypes(t *testing.T, reply string) []string {
	t.Helper()
	p, err := Grade("entry-types", entryKey(t), reply)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGrade_EntryTypes_GoodReplies(t *testing.T) {
	for name, reply := range map[string]string{
		"seven plain lines":      goodTypes,
		"in a code block":        "```\n" + goodTypes + "```\n",
		"numbered":               "1. CLAIM\n2. RELEASE\n3. STATUS\n4. OUTCOME\n5. CHECK\n6. CORRECTION\n7. DECISION\n",
		"bold, with blank lines": "**CLAIM**\n\n**RELEASE**\n\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n",
		"Windows line endings":   strings.ReplaceAll(goodTypes, "\n", "\r\n"),
	} {
		if p := gradeTypes(t, reply); len(p) != 0 {
			t.Errorf("%s: expected a pass, got %v", name, p)
		}
	}
}

func TestGrade_EntryTypes_FailingReplies(t *testing.T) {
	for name, c := range map[string]struct {
		reply, want string
	}{
		"a wrong type":          {strings.Replace(goodTypes, "CHECK", "STATUS", 1), "scenario 5"},
		"a missing answer":      {strings.Replace(goodTypes, "DECISION\n", "", 1), "7 answers"},
		"an extra answer":       {goodTypes + "CLAIM\n", "7 answers"},
		"prose around the list": {"Here are my answers:\n" + goodTypes, "7 answers"},
		"lower case":            {strings.ToLower(goodTypes), "scenario 1"},
		"two types on a line":   {strings.Replace(goodTypes, "CLAIM\n", "CLAIM or STATUS\n", 1), "scenario 1"},
		"out of order":          {"RELEASE\nCLAIM\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n", "scenario 1"},
	} {
		if p := gradeTypes(t, c.reply); len(p) == 0 || !strings.Contains(strings.Join(p, "\n"), c.want) {
			t.Errorf("%s: expected a problem containing %q, got %v", name, c.want, p)
		}
	}
}

func TestGrade_EntryTypes_BadKey(t *testing.T) {
	// CG49-2: the reason is the key's own line, not an unknown kind.
	if _, err := Grade("entry-types", []byte("CLAIM\nMAYBE\n"), goodTypes); err == nil || !strings.Contains(err.Error(), `"MAYBE" is not an entry type`) {
		t.Errorf("a key with an unknown entry type must be refused for that line, got %v", err)
	}
}
