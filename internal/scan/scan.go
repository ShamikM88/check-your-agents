// Package scan looks for data that must not be published: e-mail addresses,
// tokens, user-name paths, and deny-listed terms. It reads three places:
// tracked files (ScanPaths), commit metadata and messages (ScanHistory), and
// issue, pull request, comment and review text (ScanTexts).
//
// A built-in allowlist covers attribution addresses: those ending
// @users.noreply.github.com, and those whose local part is "noreply".
package scan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type pattern struct {
	id string
	re *regexp.Regexp
}

// emailPattern names the e-mail pattern, which the history scan applies
// to addresses through the noreply rule instead.
const emailPattern = "e-mail address"

var patterns = []pattern{
	{emailPattern, regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)},
	{"GitHub token (ghp_, gho_, ghu_, ghs_ or ghr_)", regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36,}`)},
	{"GitHub fine-grained token (github_pat_)", regexp.MustCompile(`github_pat_[A-Za-z0-9_]{22,}`)},
	{"Anthropic API key (sk-ant-)", regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{20,}`)},
	// OpenAI-style keys: the legacy "sk-" form and the documented
	// project-scoped prefixes (sk-proj-, sk-admin-, sk-org-,
	// sk-serviceacct-), whose inner hyphen the legacy pattern could
	// not cross.
	{"API token (sk-)", regexp.MustCompile(`sk-(?:(?:proj|admin|org|serviceacct)-[A-Za-z0-9_-]{20,}|[A-Za-z0-9]{20,})`)},
	{"AWS access key ID", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"Slack token (xox)", regexp.MustCompile(`xox[abprs]-[A-Za-z0-9-]{10,}`)},
	{"private-key header", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	// The drive letter in either case, and one or two backslashes, so
	// that a path written inside JSON is caught too.
	{"Windows user path", regexp.MustCompile(`[A-Za-z]:\\{1,2}(?i:users)\\`)},
	{"/home/<name>/ path", regexp.MustCompile(`/home/[A-Za-z0-9_.-]+/`)},
	{"/Users/<name>/ path", regexp.MustCompile(`/Users/[A-Za-z0-9_.-]+/`)},
}

// allowlisted reports a match the repository permits: an attribution
// address, which names no person's mailbox. That is an address ending
// @users.noreply.github.com, or one whose local part is "noreply"
// (noreply@github.com on web commits, a tool's noreply address in a
// Co-authored-by trailer).
func allowlisted(match string) bool {
	lower := strings.ToLower(match)
	return strings.HasSuffix(lower, "@users.noreply.github.com") || strings.HasPrefix(lower, "noreply@")
}

// finding is one match: the pattern's name and the matched text, or, for a
// deny-list hit, the term's position in the list. The term itself is never
// kept: the list is private, and a finding ends up in a CI log.
type finding struct {
	what  string
	match string
}

// find returns every finding in content. A file that holds a NUL byte is
// scanned like any other; skipping it would let one byte hide a whole file.
func find(content string, denylist []string) []finding {
	var out []finding
	for _, p := range patterns {
		for _, m := range p.re.FindAllString(content, -1) {
			if allowlisted(m) {
				continue
			}
			out = append(out, finding{p.id, m})
		}
	}
	lower := strings.ToLower(content)
	for i, term := range denylist {
		term = strings.TrimSpace(term)
		if term == "" {
			continue
		}
		if strings.Contains(lower, strings.ToLower(term)) {
			out = append(out, finding{"deny-list term " + strconv.Itoa(i+1), ""})
		}
	}
	return out
}

// ScanContents returns one problem string per finding in a single text.
// name is used in the message. A deny-list finding names the term by its
// position in the list (its line, counting from 1), not by its text.
func ScanContents(name, content string, denylist []string) []string {
	var problems []string
	for _, f := range find(content, denylist) {
		if f.match == "" {
			problems = append(problems, fmt.Sprintf("%s: %s", name, f.what))
			continue
		}
		problems = append(problems, fmt.Sprintf("%s: %s: %q", name, f.what, f.match))
	}
	return problems
}

// ScanPaths reads each file and returns one problem string per finding. The
// denylist holds one term per line, matched case-insensitively as a substring;
// it may be empty. A file that cannot be read is reported.
func ScanPaths(paths []string, denylist []string) []string {
	var problems []string
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		problems = append(problems, ScanContents(path, string(data), denylist)...)
	}
	return problems
}

// HistoryFormat is the git log format ScanHistoryLog reads: five lines
// (commit ID, author name, author e-mail, committer name, committer
// e-mail), then the message, then a record separator.
const HistoryFormat = "%H%n%an%n%ae%n%cn%n%ce%n%B%x1e"

// ScanHistoryLog checks commit metadata and messages, given the output of
// `git log --format=<HistoryFormat>`. It reports an author or committer
// e-mail that is not an attribution address, and any pattern or deny-list
// hit in a name, an address or a message. A problem names the commit and
// what kind of thing was found, never the value: the output is read in CI
// logs, and printing a private address there would publish it again. A log
// with no commit in it is a problem too, because nothing was checked.
func ScanHistoryLog(log string, denylist []string) []string {
	problems, _ := scanHistoryLog(log, denylist)
	return problems
}

// scanHistoryLog is ScanHistoryLog that also returns how many commits it read.
func scanHistoryLog(log string, denylist []string) ([]string, int) {
	problems, commits, _ := scanHistoryRecords(log, denylist)
	return problems, commits
}

var (
	// shaRe is a full commit ID: 40 hexadecimal characters, or 64 in a
	// repository in SHA-256 object format (PX43-18).
	shaRe     = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	addressRe = regexp.MustCompile(`^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$`)
	// botAddressRe is the noreply address of a GitHub App, such as
	// github-actions[bot]: the one place an address may hold brackets (#144).
	botAddressRe = regexp.MustCompile(`^[A-Za-z0-9._%+-]+\[bot\]@users\.noreply\.github\.com$`)
)

// attribution reports whether an author or committer e-mail field is one
// attribution address and nothing else. A field that holds a private
// address and then a noreply one is not.
func attribution(field string) bool {
	field = strings.TrimSpace(field)
	return botAddressRe.MatchString(field) || addressRe.MatchString(field) && allowlisted(field)
}

// scanHistoryRecords is scanHistoryLog that also returns how many records
// the log held, well-formed or not.
func scanHistoryRecords(log string, denylist []string) ([]string, int, int) {
	var problems []string
	commits, records := 0, 0
	for _, record := range strings.Split(strings.ReplaceAll(log, "\r\n", "\n"), "\x1e") {
		record = strings.TrimLeft(record, "\n")
		if strings.TrimSpace(record) == "" {
			continue
		}
		records++
		lines := strings.SplitN(record, "\n", 6)
		if len(lines) < 5 || !shaRe.MatchString(lines[0]) {
			// A commit message can hold the record separator, and the text
			// after it then reads as a record of its own. Its first line is
			// not a commit ID, so nothing in it is skipped: the whole
			// record is scanned and reported, never printed.
			problems = append(problems, fmt.Sprintf("record %d of the log does not start with a commit ID; a commit message may hold the record separator, and the history was not fully checked", records))
			// Every pattern reads it, the e-mail pattern included, since
			// nothing in it is known to be an address field (PX43-15).
			seen := map[string]bool{}
			for _, f := range find(record, denylist) {
				if !seen[f.what] {
					seen[f.what] = true
					problems = append(problems, fmt.Sprintf("record %d: %s", records, f.what))
				}
			}
			continue
		}
		commits++
		sha, an, ae, cn, ce := lines[0], lines[1], lines[2], lines[3], lines[4]
		body := ""
		if len(lines) == 6 {
			body = lines[5]
		}
		if len(sha) > 7 {
			sha = sha[:7]
		}
		if !attribution(ae) {
			problems = append(problems, fmt.Sprintf("commit %s: the author e-mail is not a noreply address", sha))
		}
		if !attribution(ce) {
			problems = append(problems, fmt.Sprintf("commit %s: the committer e-mail is not a noreply address", sha))
		}
		// The two addresses were judged above as addresses; here the
		// patterns read the names and the message, the other patterns
		// read the addresses too (a noreply address can still carry a
		// token in its local part), and the deny-list reads all of it.
		seen := map[string]bool{}
		for _, f := range find(an+"\n"+cn+"\n"+body, nil) {
			if !seen[f.what] {
				seen[f.what] = true
				problems = append(problems, fmt.Sprintf("commit %s: %s in a name or the message", sha, f.what))
			}
		}
		for _, f := range find(ae+"\n"+ce, nil) {
			if f.what != emailPattern && !seen[f.what] {
				seen[f.what] = true
				problems = append(problems, fmt.Sprintf("commit %s: %s in an e-mail address", sha, f.what))
			}
		}
		for _, f := range find(an+"\n"+ae+"\n"+cn+"\n"+ce+"\n"+body, denylist) {
			if f.match == "" && !seen[f.what] {
				seen[f.what] = true
				problems = append(problems, fmt.Sprintf("commit %s: %s", sha, f.what))
			}
		}
	}
	if commits == 0 {
		problems = append(problems, "no commit was read: the history scan checked nothing")
	}
	return problems, commits, records
}

// historyRefs are the refs the history scan reads: every ref except git
// notes, whose commits hold notes rather than project history.
var historyRefs = []string{"--exclude=refs/notes/*", "--all"}

// ScanHistory runs ScanHistoryLog over every commit reachable from any ref
// in the repository at root (`git log --all`), and returns the problems and
// the number of commits read. It sees what the clone holds: a shallow clone,
// or one without some branches, checks less. It reads commits only, not the
// tagger or message of an annotated tag, and not git notes (the notes ref
// is left out). The number of records in the log must equal the number of
// commits `git rev-list` counts, so a record forged inside a commit message
// is reported.
func ScanHistory(root string, denylist []string) ([]string, int, error) {
	run := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = gitEnv()
		var out, errOut bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errOut
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("git %s in %s: %v: %s", args[0], root, err, strings.TrimSpace(errOut.String()))
		}
		return out.String(), nil
	}
	log, err := run(append([]string{"log", "--format=" + HistoryFormat}, historyRefs...)...)
	if err != nil {
		return nil, 0, err
	}
	count, err := run(append([]string{"rev-list", "--count"}, historyRefs...)...)
	if err != nil {
		return nil, 0, err
	}
	problems, commits, records := scanHistoryRecords(log, denylist)
	if want, err := strconv.Atoi(strings.TrimSpace(count)); err != nil {
		problems = append(problems, fmt.Sprintf("git rev-list gave no commit count (%q)", strings.TrimSpace(count)))
	} else if records != want {
		problems = append(problems, fmt.Sprintf("the log held %d records, but the repository has %d commits on these refs; a commit message may hold the record separator", records, want))
	}
	return problems, commits, nil
}

// Text is one piece of text read from GitHub, with a name for messages.
type Text struct {
	Name string
	Body string
}

// ScanTexts returns one problem string per finding in each text.
func ScanTexts(texts []Text, denylist []string) []string {
	var problems []string
	for _, t := range texts {
		problems = append(problems, ScanContents(t.Name, t.Body, denylist)...)
	}
	return problems
}

// GitHubTexts reads every issue and pull request title and body, every
// issue comment, every review comment and every pull request review of a
// repository through api, which takes an API path and returns the items of
// every page. It uses the network, so it is run on demand and never in CI.
func GitHubTexts(ownerRepo string, api func(path string) ([]map[string]any, error)) ([]Text, error) {
	var texts []Text
	str := func(v any) string { s, _ := v.(string); return s }
	num := func(v any) int { f, _ := v.(float64); return int(f) }

	issues, err := api(fmt.Sprintf("repos/%s/issues?state=all&per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	var pulls []int
	for _, it := range issues {
		n := num(it["number"])
		kind := "issue"
		if _, isPull := it["pull_request"]; isPull {
			kind = "pull request"
			pulls = append(pulls, n)
		}
		texts = append(texts, Text{fmt.Sprintf("%s %d title and body", kind, n), str(it["title"]) + "\n" + str(it["body"])})
	}

	comments, err := api(fmt.Sprintf("repos/%s/issues/comments?per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range comments {
		issue := str(it["issue_url"])
		if i := strings.LastIndex(issue, "/"); i >= 0 {
			issue = issue[i+1:]
		}
		texts = append(texts, Text{fmt.Sprintf("issue %s comment %d", issue, num(it["id"])), str(it["body"])})
	}

	reviewComments, err := api(fmt.Sprintf("repos/%s/pulls/comments?per_page=100", ownerRepo))
	if err != nil {
		return nil, err
	}
	for _, it := range reviewComments {
		texts = append(texts, Text{fmt.Sprintf("review comment %d", num(it["id"])), str(it["body"])})
	}

	for _, n := range pulls {
		reviews, err := api(fmt.Sprintf("repos/%s/pulls/%d/reviews?per_page=100", ownerRepo, n))
		if err != nil {
			return nil, err
		}
		for _, it := range reviews {
			texts = append(texts, Text{fmt.Sprintf("pull request %d review %d", n, num(it["id"])), str(it["body"])})
		}
	}
	return texts, nil
}

// GhAPI reads every page of an API path through the gh command (the host's
// sign-in, never a stored token).
func GhAPI(path string) ([]map[string]any, error) {
	cmd := exec.Command("gh", "api", "--paginate", "--slurp", path)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gh api %s: %v: %s", path, err, strings.TrimSpace(errOut.String()))
	}
	var pages [][]map[string]any
	if err := json.Unmarshal(out.Bytes(), &pages); err != nil {
		return nil, fmt.Errorf("gh api %s: %v", path, err)
	}
	var items []map[string]any
	for _, p := range pages {
		items = append(items, p...)
	}
	return items, nil
}

// repoSelectors are the git environment variables that choose a repository,
// a work tree or an object store. Any of them would win over `-C root`, so
// the history scan could read another repository (PX43-17, CG43-3).
var repoSelectors = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE",
}

// gitEnv returns the environment for the scan's git commands, without the
// variables that choose a repository.
func gitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		name := strings.SplitN(kv, "=", 2)[0]
		drop := false
		for _, s := range repoSelectors {
			if strings.EqualFold(name, s) {
				drop = true
			}
		}
		if !drop {
			env = append(env, kv)
		}
	}
	return env
}
