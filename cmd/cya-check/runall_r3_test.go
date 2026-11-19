package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PX48-11: `all` propagates an entries finding from a file it checks. The
// entries step reads entryRoot; the test points it at a synthetic tree whose
// reference ledger holds a bad entry, and runs the rest of `all` on this
// repository.
func TestRunAll_PropagatesAnEntriesFinding(t *testing.T) {
	tree := t.TempDir()
	for rel, body := range map[string]string{
		"docs/protocol.md":         "# Protocol\n",
		"docs/reference-ledger.md": "# Ledger\n\n### CLAIM · example/app#1 · PX (m1)\n\n- **Entry ID:** PX-20261112T090000Z\n- **Task ID:** example/app#1\n- **Type:** CLAIM\n- **Actor:** PX, model m1 (self-declared)\n- **Scope:** a file\n- **Base commit:** TBD\n- **Source URI:** https://example.org/1\n- **Time:** 2026-11-12T09:00:00Z\n",
	} {
		p := filepath.Join(tree, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	chdirTo(t, root)
	old := entryRoot
	entryRoot = tree
	t.Cleanup(func() { entryRoot = old })
	var problems []string
	_ = captureOut(t, func() { problems, _ = runAll() })
	found := false
	for _, p := range problems {
		if strings.Contains(filepath.ToSlash(p), "docs/reference-ledger.md: line 3: E6") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected `all` to return the reference ledger's E6 finding, got %v", problems)
	}
}

// captureOut runs f and returns what it printed.
func captureOut(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	f()
	w.Close()
	os.Stdout = old
	return <-done
}
