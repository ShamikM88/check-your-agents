package entry

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// templatePlaceholder matches a template placeholder such as <why it changed>.
var templatePlaceholder = regexp.MustCompile(`<[^>]*>`)

// TestEntryTemplate_CorrectionLinesPassWhenFilledIn fills in the CORRECTION
// lines of the entry template in docs/protocol.md exactly as printed, and
// expects the entries check to accept them with no problem at all (#20,
// item 5; CG18-1, CG19-1; PX63-12). It builds one CORRECTION entry and
// allows external cites, so E9's check that a cited ID is in the same file is
// skipped (its form and self-citation checks still run), and it does not test
// the template's other entry types (PX63-25, CG63-7).
func TestEntryTemplate_CorrectionLinesPassWhenFilledIn(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "protocol.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.ReplaceAll(string(b), "\r\n", "\n")
	start := strings.Index(doc, "## Entry template")
	if start < 0 {
		t.Fatal(`docs/protocol.md has no "## Entry template" section`)
	}
	section := doc[start:]
	if end := strings.Index(section[1:], "\n## "); end >= 0 {
		section = section[:end+1]
	}
	var fields []string
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimRight(line, " ")
		if !strings.HasPrefix(line, "- **") || !strings.HasSuffix(line, "(CORRECTION)") {
			continue
		}
		line = strings.TrimSpace(strings.TrimSuffix(line, "(CORRECTION)"))
		fields = append(fields, templatePlaceholder.ReplaceAllString(line, "synthetic text"))
	}
	if len(fields) == 0 {
		t.Fatal("the entry template has no CORRECTION line")
	}
	md := "### CORRECTION · example/app#12 · Claude Code (example-model-1)\n\n" +
		"- **Entry ID:** CL-20261107T230500Z\n" +
		"- **Task ID:** example/app#12\n" +
		"- **Type:** CORRECTION\n" +
		"- **Actor:** Claude Code, model example-model-1 (self-declared)\n" +
		"- **Cites:** CG-20261107T225500Z\n" +
		strings.Join(fields, "\n") + "\n"
	for _, label := range []string{"Original", "Corrected", "Why", "Evidence"} {
		found := false
		for _, f := range fields {
			if strings.HasPrefix(f, "- **"+label+":**") {
				found = true
			}
		}
		if !found {
			t.Errorf("the template has no CORRECTION line for **%s:**", label)
		}
	}
	for _, p := range Check(md, Options{AllowExternalCites: true}) {
		t.Errorf("the template's CORRECTION lines, filled in as printed, fail the entries check: %s\nlines:\n%s", p, strings.Join(fields, "\n"))
	}
}
