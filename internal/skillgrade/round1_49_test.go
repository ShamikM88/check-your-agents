package skillgrade

import (
	"strings"
	"testing"
)

// PX49-1, CG49-3: the reply is the seven answers and nothing else. A fence
// may wrap them as one pair of bare fence lines; bold must be paired; a
// number, if given, must be the scenario's own.
func TestGrade_EntryTypes_StrictGrammar(t *testing.T) {
	for name, reply := range map[string]string{
		"a fence line with prose":    "```text and more`\n" + goodTypes,
		"mismatched fences":          "```\n" + goodTypes + "~~~\n",
		"an unpaired bold opening":   strings.Replace(goodTypes, "CLAIM\n", "**CLAIM\n", 1),
		"an unpaired bold closing":   strings.Replace(goodTypes, "CLAIM\n", "CLAIM**\n", 1),
		"numbers in the wrong order": "7. CLAIM\n6. RELEASE\n5. STATUS\n4. OUTCOME\n3. CHECK\n2. CORRECTION\n1. DECISION\n",
		"a long tilde line":          "~~~ " + strings.Repeat("prose ", 1000) + "\n" + goodTypes,
	} {
		if p := gradeTypes(t, reply); len(p) == 0 {
			t.Errorf("%s: expected a problem, got a pass", name)
		}
	}
}

// PX49-2, CG49-1, CG49-2: the key is the seven entry types, each once; a
// truncated, overlong or repeated key is refused, and the reason says so.
func TestGrade_EntryTypes_KeyMustBeTheSevenTypes(t *testing.T) {
	for name, key := range map[string]string{
		"one type":        "CLAIM\n",
		"six types":       "CLAIM\nRELEASE\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\n",
		"a repeat":        "CLAIM\nCLAIM\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n",
		"eight lines":     goodTypes + "CLAIM\n",
		"an unknown type": "CLAIM\nMAYBE\nSTATUS\nOUTCOME\nCHECK\nCORRECTION\nDECISION\n",
	} {
		_, err := Grade("entry-types", []byte(key), goodTypes)
		if err == nil || !strings.Contains(err.Error(), "key") {
			t.Errorf("%s: expected the key to be refused with a reason, got %v", name, err)
		}
	}
}

// PX49-8: when a key names the commit a run must review or check as of,
// the table must name that commit; any commit ID is no longer enough.
func TestGrade_KeyedCommitsAreEnforced(t *testing.T) {
	good := read(t, "reply-collect-good.md")
	key := strings.Replace(read(t, "key-collect.json"), "{", "{\n  \"reviewed_commit\": \"19c798d\",", 1)
	if p, err := Grade("collect-reviews", []byte(key), good); err != nil || len(p) != 0 {
		t.Fatalf("the good reply names the reviewed commit and must pass, got %v %v", p, err)
	}
	bad := strings.ReplaceAll(good, "| 19c798d |", "| deadbee |")
	if p, _ := Grade("collect-reviews", []byte(key), bad); !strings.Contains(strings.Join(p, "\n"), "19c798d") {
		t.Errorf("expected a problem naming the keyed reviewed commit, got %v", p)
	}

	vgood := read(t, "reply-verify-good.md")
	vkey := strings.Replace(read(t, "key-verify.json"), "{", "{\n  \"as_of_commit\": \"398ff94\",", 1)
	if p, err := Grade("verify-claims", []byte(vkey), vgood); err != nil || len(p) != 0 {
		t.Fatalf("the good reply names the as-of commit and must pass, got %v %v", p, err)
	}
	vbad := strings.ReplaceAll(vgood, "| 398ff94 |", "| deadbee |")
	if p, _ := Grade("verify-claims", []byte(vkey), vbad); !strings.Contains(strings.Join(p, "\n"), "398ff94") {
		t.Errorf("expected a problem naming the keyed as-of commit, got %v", p)
	}
}
