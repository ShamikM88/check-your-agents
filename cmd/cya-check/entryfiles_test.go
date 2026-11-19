package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PX48-2: `all` checks each file that holds entries with that file's own
// options. A tree with one of each kind of file, all synthetic.
func TestCheckEntryFiles_ReadsEachFileWithItsOptions(t *testing.T) {
	const dot = "·"
	claim := func(id, base string) string {
		return "### CLAIM " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
			"- **Entry ID:** " + id + "\n" +
			"- **Task ID:** example/app#40\n" +
			"- **Type:** CLAIM\n" +
			"- **Actor:** PX, model example-model-4 (self-declared)\n" +
			"- **Scope:** add a changelog template\n" +
			"- **Base commit:** " + base + "\n"
	}
	status := "### STATUS " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
		"- **Entry ID:** PX-20261112T090500Z\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** STATUS\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** PX-20261112T080000Z\n" +
		"- **Note:** in progress.\n"
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# Page\n\n"+content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/protocol.md", claim("PX-20261112T090000Z", "a1b2c3d"))
	// Exported: an entry with no Source URI and Time fails E8.
	write("docs/reference-ledger.md", claim("PX-20261112T090000Z", "a1b2c3d"))
	// A skill's example may cite an entry the page does not show.
	write("skills/demo/SKILL.md", status)
	// A skill's example is still checked.
	write("skills/bad/SKILL.md", claim("PX-20261112T091000Z", "TBD"))

	problems, err := checkEntryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.ReplaceAll(strings.Join(problems, "\n"), "\\", "/")
	if !strings.Contains(all, "docs/reference-ledger.md: ") || !strings.Contains(all, "E8") {
		t.Errorf("expected the reference ledger to be checked as an export (E8), got:\n%s", all)
	}
	if !strings.Contains(all, "skills/bad/SKILL.md: ") || !strings.Contains(all, "Base commit") {
		t.Errorf("expected the skill example's TBD Base commit to be reported, got:\n%s", all)
	}
	if strings.Contains(all, "skills/demo/SKILL.md") || strings.Contains(all, "docs/protocol.md") {
		t.Errorf("expected the protocol and the external citation in a skill to pass, got:\n%s", all)
	}
}
