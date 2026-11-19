package scan

import (
	"os"
	"strings"
	"testing"
)

// The fixtures for these tests live in testdata/scan/, the one folder the
// scan and gitleaks both leave out, so the fake values never trip either.

func mustFlag(t *testing.T, name, what string) {
	t.Helper()
	if problems := ScanPaths([]string{path(t, name)}, nil); len(problems) == 0 {
		t.Errorf("expected %s to be reported in %s", what, name)
	}
}

func TestScan_AnthropicKey(t *testing.T) {
	mustFlag(t, "anthropic-key.txt", "an sk-ant- key")
}

func TestScan_OtherGitHubTokens(t *testing.T) {
	problems := ScanPaths([]string{path(t, "github-other-tokens.txt")}, nil)
	if len(problems) != 2 {
		t.Errorf("expected the gho_ and the ghs_ token to be reported, got %v", problems)
	}
}

func TestScan_AWSKey(t *testing.T) {
	mustFlag(t, "aws-key.txt", "an AWS access key ID")
}

func TestScan_SlackToken(t *testing.T) {
	mustFlag(t, "slack-token.txt", "a Slack token")
}

func TestScan_PrivateKeyHeader(t *testing.T) {
	mustFlag(t, "private-key.txt", "a private-key header")
}

func TestScan_WindowsPathLowerCaseDrive(t *testing.T) {
	mustFlag(t, "winpath-lower.txt", "a Windows user path with a lower-case drive letter")
}

func TestScan_WindowsPathJSONEscaped(t *testing.T) {
	mustFlag(t, "winpath-json.txt", "a Windows user path with doubled backslashes")
}

// A NUL byte used to make the whole file "binary" and skip it.
func TestScan_FileWithNULByteIsScanned(t *testing.T) {
	mustFlag(t, "nul-byte.txt", "an e-mail address in a file that holds a NUL byte")
}

func TestScan_AllowlistToolNoreply(t *testing.T) {
	if problems := ScanPaths([]string{path(t, "noreply-tool.txt")}, nil); len(problems) != 0 {
		t.Errorf("an attribution address whose local part is noreply is allowed, got %v", problems)
	}
}

// The deny-list is private. A finding names the term's position in the
// list, never the term, so a CI log cannot leak it.
func TestScan_DenylistTermIsNotPrinted(t *testing.T) {
	problems := ScanPaths([]string{path(t, "denylist.txt")}, []string{"not-here", "synthetic-secret-term"})
	if len(problems) != 1 {
		t.Fatalf("expected one finding, got %v", problems)
	}
	if strings.Contains(strings.ToLower(problems[0]), "synthetic-secret-term") {
		t.Errorf("the finding prints the deny-list term: %q", problems[0])
	}
	if !strings.Contains(problems[0], "deny-list term 2") {
		t.Errorf("the finding should name the term by its position (2), got %q", problems[0])
	}
}

func history(t *testing.T, name string, denylist []string) []string {
	t.Helper()
	data, err := os.ReadFile(path(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return ScanHistoryLog(string(data), denylist)
}

func TestScanHistory_Clean(t *testing.T) {
	if problems := history(t, "history-clean.txt", nil); len(problems) != 0 {
		t.Errorf("noreply identities and a tool's noreply trailer are allowed, got %v", problems)
	}
}

func TestScanHistory_PrivateAuthorEmail(t *testing.T) {
	problems := history(t, "history-private-author.txt", nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "3333333") || !strings.Contains(problems[0], "author") {
		t.Fatalf("expected one finding naming commit 3333333 and its author, got %v", problems)
	}
	if strings.Contains(problems[0], "@") {
		t.Errorf("the finding must not print the address: %q", problems[0])
	}
}

func TestScanHistory_PrivateCommitterEmail(t *testing.T) {
	problems := history(t, "history-private-committer.txt", nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "4444444") || !strings.Contains(problems[0], "committer") {
		t.Fatalf("expected one finding naming commit 4444444 and its committer, got %v", problems)
	}
}

func TestScanHistory_TokenInMessage(t *testing.T) {
	problems := history(t, "history-token-in-message.txt", nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "5555555") {
		t.Fatalf("expected one finding naming commit 5555555, got %v", problems)
	}
	if strings.Contains(problems[0], "ghp_AbCd") {
		t.Errorf("the finding must not print the token: %q", problems[0])
	}
}

func TestScanHistory_DenylistInName(t *testing.T) {
	problems := history(t, "history-denylist-name.txt", []string{"synthetic-secret-term"})
	if len(problems) != 1 || !strings.Contains(problems[0], "6666666") {
		t.Fatalf("expected one finding naming commit 6666666, got %v", problems)
	}
	if strings.Contains(strings.ToLower(problems[0]), "synthetic-secret-term") {
		t.Errorf("the finding prints the deny-list term: %q", problems[0])
	}
}

// A history scan that read no commit verified nothing, and must not pass.
func TestScanHistory_EmptyLogIsAProblem(t *testing.T) {
	if problems := ScanHistoryLog("", nil); len(problems) == 0 {
		t.Error("an empty history must be reported, not passed")
	}
}

func TestScanTexts(t *testing.T) {
	email, err := os.ReadFile(path(t, "email.txt"))
	if err != nil {
		t.Fatal(err)
	}
	texts := []Text{
		{Name: "issue 1 body", Body: "nothing to see here"},
		{Name: "issue 1 comment 7", Body: string(email)},
	}
	problems := ScanTexts(texts, nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "issue 1 comment 7") {
		t.Fatalf("expected one finding naming the comment, got %v", problems)
	}
}

func TestGitHubTexts_ReadsBodiesCommentsAndReviews(t *testing.T) {
	calls := map[string][]map[string]any{
		"repos/example/app/issues?state=all&per_page=100": {
			{"number": float64(1), "title": "An issue", "body": "issue body"},
			{"number": float64(2), "title": "A pull request", "body": "pr body", "pull_request": map[string]any{}},
		},
		"repos/example/app/issues/comments?per_page=100": {
			{"id": float64(10), "issue_url": "https://api.github.com/repos/example/app/issues/1", "body": "a comment"},
		},
		"repos/example/app/pulls/comments?per_page=100": {
			{"id": float64(20), "body": "a review comment"},
		},
		"repos/example/app/pulls/2/reviews?per_page=100": {
			{"id": float64(30), "body": "a review"},
		},
	}
	var asked []string
	api := func(p string) ([]map[string]any, error) {
		asked = append(asked, p)
		return calls[p], nil
	}
	texts, err := GitHubTexts("example/app", api)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, x := range texts {
		all = append(all, x.Body)
	}
	joined := strings.Join(all, "|")
	for _, want := range []string{"An issue", "issue body", "pr body", "a comment", "a review comment", "a review"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in the texts read: %q", want, joined)
		}
	}
	if len(asked) != 4 {
		t.Errorf("expected four API paths (reviews only for the pull request), got %v", asked)
	}
}

func TestScan_WindowsPathLowerCaseUsers(t *testing.T) {
	mustFlag(t, "winpath-lowercase-users.txt", `a Windows user path written with a lower-case "users"`)
}

// An attribution address can still carry a token in its local part. The
// address passes the noreply rule; the token patterns must read it anyway.
func TestScanHistory_TokenInNoreplyAddress(t *testing.T) {
	problems := history(t, "history-token-in-address.txt", nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "7777777") || !strings.Contains(problems[0], "GitHub token") {
		t.Fatalf("expected one GitHub-token finding naming commit 7777777, got %v", problems)
	}
	if strings.Contains(problems[0], "ghp_Q") {
		t.Errorf("the finding must not print the token: %q", problems[0])
	}
}

// PX43-18: a repository in SHA-256 object format has 64-character commit
// IDs; a record that starts with one is well formed.
func TestScanHistory_SHA256CommitIDs(t *testing.T) {
	// Each address is on a line of its own, so the file scan reads it whole.
	log := strings.Join([]string{strings.Repeat("a", 64), "builder", "builder@users.noreply.github.com", "GitHub", "noreply@github.com", "msg", "\x1e"}, "\n")
	if p := ScanHistoryLog(log, nil); len(p) != 0 {
		t.Errorf("a SHA-256 commit record must pass, got %v", p)
	}
}

// PX43-15: a malformed record is scanned whole, the e-mail pattern
// included, and the address is never printed.
func TestScanHistory_MalformedRecordReportsAnAddress(t *testing.T) {
	addr := "a.person" + "@" + "example.com"
	log := "not-a-commit-id\n" + addr + "\n\x1e"
	p := ScanHistoryLog(log, nil)
	all := strings.Join(p, "\n")
	if !strings.Contains(all, "does not start with a commit ID") || !strings.Contains(all, "e-mail address") {
		t.Errorf("expected the framing problem and the e-mail finding, got %v", p)
	}
	if strings.Contains(all, addr) {
		t.Errorf("a problem prints the address: %v", p)
	}
}
