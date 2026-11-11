package scan

import (
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "scan")

func path(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join(dir, name)
}

func TestScan_Email(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "email.txt")}, nil); len(problems) == 0 {
		t.Error("expected an e-mail address to be reported")
	}
}

func TestScan_AllowlistNoreply(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "noreply.txt")}, nil); len(problems) != 0 {
		t.Errorf("attribution addresses ending @users.noreply.github.com are allowed, got %v", problems)
	}
}

func TestScan_GitHubToken(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "token.txt")}, nil); len(problems) == 0 {
		t.Error("expected a ghp_ token to be reported")
	}
}

func TestScan_GitHubPat(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "github-pat.txt")}, nil); len(problems) == 0 {
		t.Error("expected a github_pat_ token to be reported")
	}
}

func TestScan_SkToken(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "sk-token.txt")}, nil); len(problems) == 0 {
		t.Error("expected an sk- token to be reported")
	}
}

func TestScan_WindowsPath(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "winpath.txt")}, nil); len(problems) == 0 {
		t.Error("expected a Windows user path to be reported")
	}
}

func TestScan_HomePaths(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "homepath.txt")}, nil); len(problems) < 2 {
		t.Errorf("expected /home/<name>/ and /Users/<name>/ paths to be reported, got %v", problems)
	}
}

func TestScan_Clean(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "clean.txt")}, nil); len(problems) != 0 {
		t.Errorf("expected a clean file to pass, got %v", problems)
	}
}

func TestScan_Denylist(t *testing.T) {
	deny := strings.Split("synthetic-secret-term", "\n")
	if problems := ScanPaths([]string{path(t, "denylist.txt")}, deny); len(problems) == 0 {
		t.Error("expected a deny-listed term to be reported")
	}
	if problems := ScanPaths([]string{path(t, "clean.txt")}, deny); len(problems) != 0 {
		t.Errorf("the deny-list term is absent from clean.txt, got %v", problems)
	}
}

func TestScan_DenylistCaseInsensitive(t *testing.T) {
	deny := []string{"Synthetic-Secret-Term"}
	if problems := ScanPaths([]string{path(t, "denylist.txt")}, deny); len(problems) == 0 {
		t.Error("expected the deny-list match to be case-insensitive")
	}
}

func TestScan_SkProjToken(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "sk-proj-token.txt")}, nil); len(problems) == 0 {
		t.Error("expected an sk-proj- token to be reported")
	}
}
