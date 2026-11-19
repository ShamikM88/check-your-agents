package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// CG48-2, PX48-6: `all` itself runs the entries check over every file that
// holds entries, in the repository it runs in. Run on this repository, its
// output names each of them.
func TestRunAll_ChecksEveryEntryFile(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	chdirTo(t, root)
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
	_, runErr := runAll()
	w.Close()
	os.Stdout = old
	out := <-done
	if runErr != nil {
		t.Fatalf("runAll: %v", runErr)
	}
	for _, want := range []string{"(docs/protocol.md)", "(docs/reference-ledger.md)", "(skills/agent-ledger/SKILL.md)"} {
		if !strings.Contains(out, "== entries") || !strings.Contains(out, want) {
			t.Errorf("`all` did not check the entries in %s:\n%s", want, out)
		}
	}
}

func chdirTo(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
}
