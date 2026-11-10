package links

import (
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
