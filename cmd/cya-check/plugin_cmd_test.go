package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// cya-check plugin passes on the repository, and --tag fails when the tag
// does not match the plugin version (#81).
func TestRunPlugin(t *testing.T) {
	root := filepath.Join("..", "..")
	if p, err := runPlugin([]string{root}); err != nil || len(p) != 0 {
		t.Fatalf("runPlugin(root) = %q, %v; want no problems", p, err)
	}
	p, err := runPlugin([]string{"--tag", "v0.0.0-not-a-release", root})
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 1 || !strings.Contains(p[0], "does not match the plugin version") {
		t.Fatalf("runPlugin(--tag mismatch) = %q, want one version problem", p)
	}
	if _, err := runPlugin([]string{"a", "b"}); err == nil {
		t.Fatal("runPlugin with two roots succeeded; want a usage error")
	}
	if _, err := runPlugin([]string{"--tag"}); err == nil {
		t.Fatal("runPlugin --tag with no tag succeeded; want a usage error")
	}
}
