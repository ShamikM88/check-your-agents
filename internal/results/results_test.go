package results

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	root = filepath.Join("..", "..")
	dir  = filepath.Join(root, "testdata", "results")
)

func load(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func check(t *testing.T, m map[string]any) []string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return Check(b, root)
}

func run(m map[string]any, i int) map[string]any {
	return m["runs"].([]any)[i].(map[string]any)
}

func TestResults_ValidFile(t *testing.T) {
	p, err := CheckFile(filepath.Join(dir, "valid.json"), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 0 {
		t.Fatalf("expected the valid fixture to pass, got %v", p)
	}
}

func TestResults_ClaudeMustBeLowerIndependence(t *testing.T) {
	p, err := CheckFile(filepath.Join(dir, "invalid-claude-independent.json"), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 1 || !strings.Contains(p[0], "lower independence") {
		t.Fatalf("expected one lower-independence problem, got %v", p)
	}
}

func TestResults_Invalid(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(m map[string]any)
		want   string
	}{
		{"format", func(m map[string]any) { m["format"] = 2 }, "format"},
		{"issue", func(m map[string]any) { m["issue"] = "issue six" }, "issue"},
		{"no runs", func(m map[string]any) { m["runs"] = []any{} }, "no runs"},
		{"unknown field", func(m map[string]any) { run(m, 0)["colour"] = "red" }, "colour"},
		{"missing test", func(m map[string]any) { delete(run(m, 0), "test") }, "test"},
		{"bad date", func(m map[string]any) { run(m, 0)["date"] = "2026-02-30" }, "date"},
		{"missing product", func(m map[string]any) { run(m, 0)["product"] = " " }, "product"},
		{"missing model", func(m map[string]any) { delete(run(m, 0), "model") }, "model"},
		{"empty version", func(m map[string]any) { run(m, 0)["version"] = "" }, "version"},
		{"missing independence", func(m map[string]any) { delete(run(m, 0), "independence") }, "independence"},
		{"free-text independence", func(m map[string]any) { run(m, 0)["independence"] = "none" }, "independence"},
		{"lower independence with no reason", func(m map[string]any) {
			run(m, 0)["independence"] = "lower independence"
		}, "independence"},
		{"unknown test", func(m map[string]any) { run(m, 0)["test"] = "Cold run" }, "test"},
		{"lowercase level", func(m map[string]any) { run(m, 0)["levels_tested"] = []any{"protocol compatible"} }, "level"},
		{"no level", func(m map[string]any) { run(m, 0)["levels_tested"] = []any{} }, "level"},
		{"run zero", func(m map[string]any) { run(m, 0)["run"] = 0 }, "run"},
		{"bad grade", func(m map[string]any) { run(m, 0)["grade"] = "passed" }, "grade"},
		{"fail without note", func(m map[string]any) { delete(run(m, 1), "note") }, "note"},
		{"unknown check", func(m map[string]any) { run(m, 0)["checks"] = []any{"vibes"} }, "check"},
		{"no checks", func(m map[string]any) { run(m, 0)["checks"] = []any{} }, "check"},
		{"bad scratch ledger", func(m map[string]any) {
			run(m, 0)["scratch_ledger"] = "https://example.com/issues/3"
		}, "scratch_ledger"},
		{"bad entry ID", func(m map[string]any) { run(m, 0)["entry_ids"] = []any{"CG-2026"} }, "entry"},
		{"no entry IDs", func(m map[string]any) { run(m, 0)["entry_ids"] = []any{} }, "entry"},
		{"evidence outside the repository", func(m map[string]any) {
			run(m, 0)["evidence"] = []any{"https://example.com/log"}
		}, "evidence"},
		{"evidence escapes the root", func(m map[string]any) {
			run(m, 0)["evidence"] = []any{"../outside.md"}
		}, "evidence"},
		{"evidence file missing", func(m map[string]any) {
			run(m, 0)["evidence"] = []any{"testdata/results/nope.md"}
		}, "evidence"},
		{"no evidence", func(m map[string]any) { run(m, 0)["evidence"] = []any{} }, "evidence"},
		{"duplicate run", func(m map[string]any) { run(m, 1)["run"] = 1 }, "run 1"},
		{"gap in runs", func(m map[string]any) { run(m, 1)["run"] = 3 }, "run 2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := load(t, "valid.json")
			c.mutate(m)
			p := check(t, m)
			if len(p) == 0 {
				t.Fatalf("expected a problem mentioning %q, got none", c.want)
			}
			if !strings.Contains(strings.Join(p, "\n"), c.want) {
				t.Fatalf("expected a problem mentioning %q, got %v", c.want, p)
			}
		})
	}
}

func TestResults_NotJSON(t *testing.T) {
	p := Check([]byte("not json"), root)
	if len(p) == 0 {
		t.Fatal("expected invalid JSON to fail")
	}
}

func TestResults_Deterministic(t *testing.T) {
	m := load(t, "valid.json")
	run(m, 0)["grade"] = "bad"
	run(m, 1)["date"] = "bad"
	run(m, 2)["model"] = ""
	first := strings.Join(check(t, m), "\n")
	for i := 0; i < 20; i++ {
		if got := strings.Join(check(t, m), "\n"); got != first {
			t.Fatalf("output differs between runs:\n%s\n---\n%s", first, got)
		}
	}
}

// An evidence path inside the root that is a symlink to a file outside it
// must fail: the file it names is not in the repository.
func TestResults_EvidenceSymlinkEscapes(t *testing.T) {
	repo, outside := t.TempDir(), t.TempDir()
	target := filepath.Join(outside, "secret.md")
	if err := os.WriteFile(target, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(repo, "link.md")); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, "inside.md"), []byte("inside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if msg := checkEvidence("link.md", repo); msg == "" {
		t.Fatal("expected a symlink to a file outside the repository to fail")
	}
	if msg := checkEvidence("inside.md#run-1", repo); msg != "" {
		t.Fatalf("expected a file inside the repository to pass, got %q", msg)
	}
}

// Issue #27: nothing but whitespace may follow the one JSON value.
func TestResults_TrailingData(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(dir, "valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSpace(string(b))
	cases := []struct {
		name  string
		tail  string
		valid bool
	}{
		{"a final newline", "\n", true},
		{"trailing blank lines and spaces", "\n\n  \t\n", true},
		{"a second JSON object", `{"format": 1}`, false},
		{"trailing text", "garbage", false},
		{"a stray closing brace", "}", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := Check([]byte(base+c.tail), root)
			if c.valid && len(p) != 0 {
				t.Fatalf("expected the file to pass, got %v", p)
			}
			if !c.valid && (len(p) != 1 || !strings.Contains(p[0], "after the JSON value")) {
				t.Fatalf("expected one trailing-data problem, got %v", p)
			}
		})
	}
}

// PX49-6: a failed run that produced no entry at all is still recorded, so
// a failure is never left out or given made-up IDs. Its evidence and note
// say what happened. A pass still needs its entry IDs.
func TestResults_FailedRunWithNoEntries(t *testing.T) {
	m := load(t, "valid.json")
	r := run(m, 1)
	delete(r, "entry_ids")
	r["note"] = "the session returned prose and no entry"
	if p := check(t, m); len(p) != 0 {
		t.Fatalf("a failed run with no entries must be recordable, got %v", p)
	}
	m = load(t, "valid.json")
	delete(run(m, 0), "entry_ids")
	if p := check(t, m); len(p) == 0 {
		t.Fatal("a pass with no entry IDs must still be reported")
	}
}
