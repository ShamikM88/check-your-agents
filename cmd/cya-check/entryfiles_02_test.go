package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// docs/protocol.md holds the protocol 0.2 text, so `all` checks its example
// entries under the 0.2 rules: a malformed Check in by, which 0.1 does not
// read, is a problem there (#66; the maintainer's decision of 2026-11-27).
func TestCheckEntryFiles_ProtocolPageIsReadAs02(t *testing.T) {
	const dot = "·"
	claim := "### CLAIM " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
		"- **Entry ID:** PX-20261112T080000Z\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** CLAIM\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Scope:** add a changelog template\n" +
		"- **Base commit:** a1b2c3d\n" +
		"- **Check in by:** tomorrow-ish\n"
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "protocol.md"), []byte(claim), 0o644); err != nil {
		t.Fatal(err)
	}
	problems, err := checkEntryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "E10") {
		t.Errorf("want one E10 problem for the malformed Check in by, got %q", problems)
	}
}
