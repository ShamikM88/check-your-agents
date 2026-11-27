package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// PX71-19: entries --comments passes --issue, so a CORRECTION that links
// another issue repairs nothing.
func TestEntriesCommentsLinksMustPointAtThisIssue(t *testing.T) {
	const other = "https://github.com/example/app/issues/9#issuecomment-"
	head := func(typ string) string { return "### " + typ + " · example/app#40 · AA (Model 1)\n\n" }
	fields := func(id, typ string) string {
		return "- **Entry ID:** " + id + "\n- **Task ID:** example/app#40\n- **Type:** " + typ + "\n- **Actor:** AA, model Model 1\n"
	}
	claim := func(id string) string {
		return head("CLAIM") + fields(id, "CLAIM") + "- **Scope:** a synthetic task\n- **Base commit:** abcdef1\n"
	}
	corr := head("CORRECTION") + fields("AA-20261120T101000Z", "CORRECTION") +
		"- **Cites:** AA-20261120T100000Z, AA-20261120T100000Z-2\n" +
		"- **Original:** " + other + "101 and " + other + "102 share an ID.\n" +
		"- **Corrected:** the later one is posted again as AA-20261120T100000Z-2.\n" +
		"- **Why:** both were posted in the same second.\n- **Evidence:** the two comments.\n"
	type c struct {
		ID    int64  `json:"id"`
		Issue int    `json:"issue"`
		Body  string `json:"body"`
	}
	data, err := json.Marshal(map[string]any{"comments": []c{
		{101, 40, claim("AA-20261120T100000Z")}, {102, 40, claim("AA-20261120T100000Z")},
		{103, 40, claim("AA-20261120T100000Z-2")}, {104, 40, corr},
	}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "comments.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	var problems []string
	captureOut(t, func() {
		problems, err = runEntries([]string{"--comments", path, "--issue", "40", "--protocol", "0.2"})
	})
	if err != nil || len(problems) == 0 {
		t.Errorf("links to another issue: want the duplicate still a problem, got %v, %v", problems, err)
	}
}
