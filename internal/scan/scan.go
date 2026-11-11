// Package scan looks for data that must not be committed: e-mail addresses,
// tokens, user-name paths, and deny-listed terms.
//
// A built-in allowlist covers the synthetic placeholder example/app and
// attribution addresses ending @users.noreply.github.com.
package scan

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

type pattern struct {
	id  string
	re  *regexp.Regexp
}

var patterns = []pattern{
	{"e-mail address", regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)},
	{"GitHub token (ghp_)", regexp.MustCompile(`ghp_[A-Za-z0-9]{36,}`)},
	{"GitHub fine-grained token (github_pat_)", regexp.MustCompile(`github_pat_[A-Za-z0-9_]{22,}`)},
	// OpenAI-style keys: the legacy "sk-" form and the documented
	// project-scoped prefixes (sk-proj-, sk-admin-, sk-org-,
	// sk-serviceacct-), whose inner hyphen the legacy pattern could
	// not cross.
	{"API token (sk-)", regexp.MustCompile(`sk-(?:(?:proj|admin|org|serviceacct)-[A-Za-z0-9_-]{20,}|[A-Za-z0-9]{20,})`)},
	{"Windows user path", regexp.MustCompile(`[A-Z]:\\Users\\`)},
	{"/home/<name>/ path", regexp.MustCompile(`/home/[A-Za-z0-9_.-]+/`)},
	{"/Users/<name>/ path", regexp.MustCompile(`/Users/[A-Za-z0-9_.-]+/`)},
}

// allowlisted reports a match the repository permits: the synthetic
// repository placeholder, and attribution addresses ending
// @users.noreply.github.com.
func allowlisted(match string) bool {
	if strings.HasSuffix(match, "@users.noreply.github.com") {
		return true
	}
	return false
}

// ScanContents returns one problem string per finding in a single file's
// contents. name is used in the message.
func ScanContents(name, content string, denylist []string) []string {
	var problems []string
	if strings.ContainsRune(content, 0) {
		return nil // a binary file is not scanned
	}
	lower := strings.ToLower(content)
	for _, p := range patterns {
		for _, m := range p.re.FindAllString(content, -1) {
			if allowlisted(m) {
				continue
			}
			problems = append(problems, fmt.Sprintf("%s: %s: %q", name, p.id, m))
		}
	}
	for _, term := range denylist {
		term = strings.TrimSpace(term)
		if term == "" {
			continue
		}
		if i := strings.Index(lower, strings.ToLower(term)); i >= 0 {
			problems = append(problems, fmt.Sprintf("%s: deny-list term: %q", name, term))
		}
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
