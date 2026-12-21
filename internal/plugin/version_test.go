package plugin

import (
	"path/filepath"
	"testing"
)

// The plugin carries version 0.3.2, the release that gives agent-prompt's two
// opening lines a label each (the maintainer's approval of 2026-12-21, on
// #95). The next release tag must then be v0.3.2, which
// `plugin --tag` enforces.
func TestRepositoryVersion(t *testing.T) {
	root := filepath.Join("..", "..")
	if p, err := CheckVersion(root, "v0.3.2"); err != nil || len(p) != 0 {
		t.Fatalf("CheckVersion(v0.3.2) = %q, %v; want the plugin at 0.3.2", p, err)
	}
	for _, old := range []string{"v0.2.0", "v0.2.1", "v0.3.0", "v0.3.1"} {
		if p, _ := CheckVersion(root, old); len(p) == 0 {
			t.Fatalf("the plugin still matches %s", old)
		}
	}
}
