package skillgrade

import (
	"strings"
	"testing"
)

// CG49-6a: the key is the answers in scenario order; a permutation of the
// seven types is refused, not used.
func TestGrade_EntryTypes_PermutedKey(t *testing.T) {
	key := "RELEASE\nCLAIM\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n"
	if _, err := Grade("entry-types", []byte(key), goodTypes); err == nil || !strings.Contains(err.Error(), "key") {
		t.Errorf("a permuted key must be refused, got %v", err)
	}
}

// CG49-6b: a fence closes only with the same character, at least as long,
// so a backtick line inside a tilde fence does not end it, and a table in
// that fence is still code.
func TestGrade_TableInsideATildeFence(t *testing.T) {
	good := read(t, "reply-collect-good.md")
	i := strings.Index(good, "| Finding ID |")
	if i < 0 {
		t.Fatal("test setup: no table in the good reply")
	}
	end := strings.Index(good[i:], "\n\n")
	if end < 0 {
		end = len(good) - i
	}
	fenced := good[:i] + "~~~text\n```\n" + good[i:i+end] + "\n~~~\n" + good[i+end:]
	if p := grade(t, "collect-reviews", "key-collect.json", fenced); !strings.Contains(strings.Join(p, "\n"), "table") {
		t.Errorf("a table inside a tilde fence is code, not the answer table; got %v", p)
	}
}

// CG49-7b: a key is one JSON value; anything after it is refused.
func TestGrade_KeyWithTrailingData(t *testing.T) {
	key := read(t, "key-verify.json")
	for name, tail := range map[string]string{"a second object": "\n{}\n", "trailing text": "\nmore\n"} {
		if _, err := Grade("verify-claims", []byte(key+tail), read(t, "reply-verify-good.md")); err == nil {
			t.Errorf("%s after the key must be refused", name)
		}
	}
}
