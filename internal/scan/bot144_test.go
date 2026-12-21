package scan

import (
	"strings"
	"testing"
)

// #144: GitHub Actions commits as github-actions[bot], at a noreply address
// whose local part ends in "[bot]". The release workflow's commit on the
// plugin branch carries it, so the scan of every ref must accept it.
const actionsBot = "41898282+github-actions[bot]@users.noreply.github.com"

func identityLog(author, committer string) string {
	return strings.Join([]string{strings.Repeat("b", 40), "builder", author, "builder", committer, "msg", "\x1e"}, "\n")
}

func TestScanHistory_BotNoreplyAddress(t *testing.T) {
	for _, addr := range []string{actionsBot, "dependabot[bot]@users.noreply.github.com"} {
		if p := ScanHistoryLog(identityLog(addr, addr), nil); len(p) != 0 {
			t.Errorf("%s is a noreply address, got %v", addr, p)
		}
	}
}

func TestScanHistory_BracketsAreNotAPassElsewhere(t *testing.T) {
	const at = "@"
	private := "a.person" + at + "example.com"
	for name, addr := range map[string]string{
		"another domain":               "github-actions[bot]" + at + "example.com",
		"a domain that only starts so": "github-actions[bot]" + at + "users.noreply.github.com.example.com",
		"a lookalike domain":           "github-actions[bot]" + at + "usersXnoreply.github.com",
		"a subdomain":                  "github-actions[bot]" + at + "x.users.noreply.github.com",
		"another bracketed word":       "someone[work]" + at + "users.noreply.github.com",
		"text after the brackets":      "someone[bot]x" + at + "users.noreply.github.com",
		"brackets in the middle":       "some[bot]one" + at + "users.noreply.github.com",
		"brackets twice":               "someone[bot][bot]" + at + "users.noreply.github.com",
		"an unclosed bracket":          "someone[bot" + at + "users.noreply.github.com",
		"nothing before the brackets":  "[bot]" + at + "users.noreply.github.com",
		"a private address before it":  private + "," + actionsBot,
		"a private address after it":   actionsBot + "," + private,
		"a private address, spaced":    private + " " + actionsBot,
		"a private address":            private,
	} {
		p := ScanHistoryLog(identityLog(addr, actionsBot), nil)
		all := strings.Join(p, "\n")
		if !strings.Contains(all, "author e-mail is not a noreply address") || strings.Contains(all, "committer") {
			t.Errorf("%s: expected the author finding and no committer finding, got %v", name, p)
		}
		for _, part := range []string{addr, private, actionsBot} {
			if strings.Contains(all, part) {
				t.Errorf("%s: a finding must not print an address, whole or in part", name)
			}
		}
	}
}

// The bot form passes the noreply rule only; the token patterns and the
// deny-list still read the address.
func TestScanHistory_TokenInBotAddress(t *testing.T) {
	addr := "ghp_" + strings.Repeat("Q", 36) + "[bot]@users.noreply.github.com"
	p := ScanHistoryLog(identityLog(addr, actionsBot), nil)
	if len(p) != 1 || !strings.Contains(p[0], "GitHub token") || strings.Contains(p[0], "QQQ") {
		t.Errorf("expected one GitHub-token finding that does not print it, got %v", p)
	}
	if p := ScanHistoryLog(identityLog(actionsBot, actionsBot), []string{"github-actions"}); len(p) != 1 || !strings.Contains(p[0], "deny-list term 1") || strings.Contains(p[0], actionsBot) {
		t.Errorf("the deny-list must still read a bot address and not print it, got %v", p)
	}
}
