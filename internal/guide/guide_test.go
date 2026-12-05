package guide

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// root is the repository root, for the test that checks the committed page.
var repoRoot = filepath.Join("..", "..")

// fixtureRoot builds a small repository: the real PRD, one evidence file and
// the given results files (name to JSON text).
func fixtureRoot(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	prd, err := os.ReadFile(filepath.Join(repoRoot, "docs", "prd-0.2.md"))
	if err != nil {
		t.Fatal(err)
	}
	write := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/prd-0.2.md", string(prd))
	// A run graded pass must point at an entry that passes the entries
	// check, so the evidence holds one synthetic CLAIM.
	write("results/evidence.md", "# Evidence\n\n## run-a\n\n"+
		"### CLAIM · example/app#12 · ChatGPT (example-model-3)\n\n"+
		"- **Entry ID:** CG-20261119T101500Z\n"+
		"- **Task ID:** example/app#12\n"+
		"- **Type:** CLAIM\n"+
		"- **Actor:** ChatGPT, model example-model-3 (self-declared)\n"+
		"- **Scope:** fix the date parser\n"+
		"- **Base commit:** a1b2c3d\n")
	for name, body := range files {
		write("results/"+name, body)
	}
	return root
}

// row is one run in a results file.
func row(test, product, model, level string, run int, grade string) string {
	note := ""
	independence := "independent"
	if strings.HasPrefix(product, "Claude") {
		independence = "lower independence: a session other than the builder's"
	}
	if grade == "fail" {
		note = `"note": "synthetic failure",`
	}
	return fmt.Sprintf(`{"test": %q, "date": "2026-11-19", "product": %q, "model": %q,
 "independence": %q, "levels_tested": [%q], "run": %d, "grade": %q, %s
 "checks": ["entries"], "scratch_ledger": "https://github.com/example/sandbox/issues/%d",
 "entry_ids": ["CG-20261119T101500Z"], "evidence": ["results/evidence.md#run-a"]}`,
		test, product, model, independence, level, run, grade, note, run)
}

func file(rows ...string) string {
	return `{"format": 1, "item": "R2", "issue": "example/repo#6", "runs": [` + strings.Join(rows, ",") + `]}`
}

func generate(t *testing.T, files map[string]string) string {
	t.Helper()
	page, err := Generate(fixtureRoot(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func TestGuide_CellsCountGradedRuns(t *testing.T) {
	page := generate(t, map[string]string{"a.json": file(
		row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass"),
		row("cold run", "ChatGPT", "model-a", "Protocol compatible", 2, "fail"),
		row("cold run", "Claude", "model-b", "Protocol compatible", 1, "pass"),
		row("scripted sequence", "Claude Code", "model-c", "Skill compatible", 1, "fail"),
	)})
	for _, want := range []string{
		"| ChatGPT (model-a) | mixed (1 of 2 runs passed) | not tested | not tested | not tested |",
		"| Claude (model-b) | passed (1 of 1 runs passed) | not tested | not tested | not tested |",
		"| Claude Code (model-c) | not tested | failed (0 of 1 runs passed) | not tested | not tested |",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks row %q\n%s", want, page)
		}
	}
}

func TestGuide_LevelsInThePRDsWords(t *testing.T) {
	page := generate(t, map[string]string{"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass"))})
	for _, want := range []string{
		"| Protocol compatible | Can follow the plain-text instructions and produce valid entries |",
		"| Skill compatible | Can load and run the `SKILL.md` format |",
		"| Repository integrated | Can read the repository and retrieve evidence |",
		"| Ledger integrated | Can read and post to the GitHub ledger |",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks the PRD's wording %q", want)
		}
	}
}

func TestGuide_FixedSections(t *testing.T) {
	page := generate(t, map[string]string{"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass"))})
	for _, want := range []string{
		"## Results from the earlier protocol",
		"## Not tested in 0.1",
		"Gemini", "Cursor", "GitHub Copilot", "Codex",
		"## Adjacent tools",
		"Multi-Agent Ledger", "MAC",
		"## Every graded run",
		"[results/evidence.md#run-a](../results/evidence.md#run-a)",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

func TestGuide_Deterministic(t *testing.T) {
	files := map[string]string{
		"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass")),
		"b.json": file(row("scripted sequence", "Claude Code", "model-c", "Skill compatible", 1, "pass")),
	}
	first := generate(t, files)
	for i := 0; i < 10; i++ {
		if got := generate(t, files); got != first {
			t.Fatal("two generations differ")
		}
	}
}

func TestGuide_InvalidResultsAreNotUsed(t *testing.T) {
	root := fixtureRoot(t, map[string]string{"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass")) + " trailing"})
	if _, err := Generate(root); err == nil {
		t.Fatal("expected an error: a results file that fails the results check must not feed the page")
	}
}

func TestGuide_CheckComparesTheCommittedPage(t *testing.T) {
	root := fixtureRoot(t, map[string]string{"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "fail"))})
	page := filepath.Join(root, "docs", "compatibility.md")

	if p, err := Check(root); err != nil || len(p) == 0 {
		t.Fatalf("a missing page must be a problem, got %v, %v", p, err)
	}
	if err := Write(root); err != nil {
		t.Fatal(err)
	}
	if p, err := Check(root); err != nil || len(p) != 0 {
		t.Fatalf("a freshly written page must pass, got %v, %v", p, err)
	}

	b, _ := os.ReadFile(page)
	edited := strings.Replace(string(b), "failed (0 of 1 runs passed)", "passed (1 of 1 runs passed)", 1)
	if edited == string(b) {
		t.Fatal("test setup: the cell was not found")
	}
	os.WriteFile(page, []byte(edited), 0o644)
	p, _ := Check(root)
	if len(p) == 0 || !strings.Contains(strings.Join(p, "\n"), "does not match") {
		t.Fatalf("a hand-typed pass must be caught, got %v", p)
	}
}

func TestGuide_EvidenceLinksMustBeRecorded(t *testing.T) {
	root := fixtureRoot(t, map[string]string{"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass"))})
	if err := Write(root); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(root, "docs", "compatibility.md")
	b, _ := os.ReadFile(page)
	os.WriteFile(page, append(b, []byte("\nSee [results/invented.md#x](../results/invented.md).\n")...), 0o644)
	p, _ := Check(root)
	if !strings.Contains(strings.Join(p, "\n"), "not recorded in a results file") {
		t.Fatalf("an unrecorded evidence link must be reported, got %v", p)
	}
}

// The committed page matches what the committed results files generate.
func TestGuide_CommittedPage(t *testing.T) {
	p, err := Check(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 0 {
		t.Fatalf("docs/compatibility.md is not up to date: %v", p)
	}
}

// Review of PR #29 (CG29-1, PX29-2, PX29-1, CG29-2).

// A run's note says what a bare "pass" hides (an earlier skill revision, a
// partial re-run), so the page must show it.
func TestGuide_RunNotesAreShown(t *testing.T) {
	withNote := strings.Replace(row("scripted sequence", "Claude Code", "model-c", "Skill compatible", 1, "pass"),
		`"checks"`, `"note": "a partial re-run of one case, on an earlier skill revision", "checks"`, 1)
	page := generate(t, map[string]string{"a.json": file(withNote,
		row("scripted sequence", "Claude Code", "model-c", "Skill compatible", 2, "fail"))})
	for _, want := range []string{
		"## Notes on graded runs",
		"a partial re-run of one case, on an earlier skill revision",
		"synthetic failure",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q\n%s", want, page)
		}
	}
}

// The earlier-protocol section must not promise a guarantee the generator
// does not have: the results schema has no field that marks such a run.
func TestGuide_EarlierProtocolSectionIsHonest(t *testing.T) {
	page := generate(t, map[string]string{"a.json": file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass"))})
	if strings.Contains(page, "never count") {
		t.Error("the page promises the generator never counts earlier-protocol results, which nothing enforces")
	}
	if !strings.Contains(page, "no field") {
		t.Error("the page should say the results format has no field for earlier-protocol results yet")
	}
}

// A results file that is valid JSON but fails the results check (an unknown
// field here) must not feed the page. Trailing text would be rejected by
// json.Unmarshal alone, so this one only the results check catches.
func TestGuide_ResultsCheckIsEnforced(t *testing.T) {
	bad := strings.Replace(file(row("cold run", "ChatGPT", "model-a", "Protocol compatible", 1, "pass")), `"item": "R2"`, `"item": "R2", "surprise": true`, 1)
	root := fixtureRoot(t, map[string]string{"a.json": bad})
	var m map[string]any
	if err := json.Unmarshal([]byte(bad), &m); err != nil {
		t.Fatalf("test setup: the file must be valid JSON: %v", err)
	}
	_, err := Generate(root)
	if err == nil || !strings.Contains(err.Error(), "results check") {
		t.Fatalf("expected the results check to refuse the file, got %v", err)
	}
}
