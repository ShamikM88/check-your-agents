package links

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "links")

func TestLinks_Resolves(t *testing.T) {
	problems := CheckTree(filepath.Join(dir, "root-good"))
	if len(problems) != 0 {
		t.Fatalf("expected every link to resolve, got:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLinks_Broken(t *testing.T) {
	problems := CheckTree(filepath.Join(dir, "root-broken"))
	if len(problems) == 0 {
		t.Fatal("expected a broken relative link to be reported")
	}
}

func TestLinks_GitHubOnlyLinksAllowed(t *testing.T) {
	// root-good's README links to ../../issues/1 and ../../pull/2, which are
	// GitHub-only links and must not be reported.
	problems := CheckTree(filepath.Join(dir, "root-good"))
	for _, p := range problems {
		if strings.Contains(p, "issues/1") || strings.Contains(p, "pull/2") {
			t.Errorf("GitHub-only link reported: %s", p)
		}
	}
}

func TestLinks_OutsideRoot(t *testing.T) {
	// A link that escapes the repository root must be reported even when
	// the target file exists outside it (here: testdata/links/outside.txt).
	problems := CheckTree(filepath.Join(dir, "root-broken"))
	found := false
	for _, p := range problems {
		if strings.Contains(p, "escapes") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a link escaping the repository root to be reported, got %v", problems)
	}
}

func TestLinks_SymlinkEscape(t *testing.T) {
	// A symlink inside the tree can point outside it; the link target
	// resolves lexically inside the root, so only canonical-path
	// comparison after resolving symlinks catches it.
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "file.md"), []byte("outside\n"), 0o644); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "docs", "sym")); err != nil {
		t.Skipf("cannot create a symlink on this platform: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "escape.md"), []byte("[x](sym/file.md)\n"), 0o644); err != nil {
		t.Fatalf("write doc: %v", err)
	}
	problems := CheckTree(root)
	found := false
	for _, p := range problems {
		if strings.Contains(p, "escapes") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a link through a symlink that escapes the root to be reported, got %v", problems)
	}
}
