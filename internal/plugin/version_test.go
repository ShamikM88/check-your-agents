package plugin

import (
	"path/filepath"
	"testing"
)

// The plugin carries version 0.2.1: agent-ledger changed after the v0.2.0 tag
// (#102, #104), so the maintainer chose on 2026-12-05 to bump it now (CU106-2).
// The next release tag must then be v0.2.1, which `plugin --tag` enforces.
func TestRepositoryVersion(t *testing.T) {
	root := filepath.Join("..", "..")
	if p, err := CheckVersion(root, "v0.2.1"); err != nil || len(p) != 0 {
		t.Fatalf("CheckVersion(v0.2.1) = %q, %v; want the plugin at 0.2.1", p, err)
	}
	if p, _ := CheckVersion(root, "v0.2.0"); len(p) == 0 {
		t.Fatal("the plugin still matches v0.2.0")
	}
}
