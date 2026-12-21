// Package pluginpkg builds the small plugin package that Anthropic's plugin
// directory reads, and checks it (issue #138). The repository itself is too
// large for the directory, so the release workflow publishes this package on
// the plugin branch.
package pluginpkg

import (
	"bytes"
	"fmt"
	"image/png"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ShamikM88/check-your-agents/internal/skillzip"
)

// The directory's limits, from its pre-submission checklist
// (https://claude.com/docs/plugins/pre-submission-checklist) and the icon rule
// `claude plugin validate` prints, both read on 2026-12-21.
const (
	maxFiles     = 512
	maxTextBytes = 256 * 1024 // a file that is not an image stays under this
	minWords     = 40
	minIcon      = 512
	maxIcon      = 2048
	maxIconBytes = 2000000
)

const (
	iconPath   = ".claude-plugin/icon.png"
	readmePath = "README.md"
)

// sources maps each package file that is not a skill to the repository file it
// is copied from.
var sources = map[string]string{
	".claude-plugin/plugin.json": ".claude-plugin/plugin.json",
	iconPath:                     "plugin/icon.png",
	readmePath:                   "plugin/README.md",
	"LICENSE":                    "LICENSE",
}

// files returns the package's files, keyed by their path in it.
func files(root string) (map[string][]byte, error) {
	skills, err := skillzip.Files(root)
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("no published skill has a file under %s", filepath.Join(root, "skills"))
	}
	out := map[string][]byte{}
	for name, body := range skills {
		out["skills/"+name] = body
	}
	for to, from := range sources {
		p := filepath.Join(root, filepath.FromSlash(from))
		info, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s is not a regular file", p)
		}
		if out[to], err = os.ReadFile(p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func sortedKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Build writes the package to dir, which must be missing or empty, so that a
// file left from an earlier build cannot slip in and nothing is overwritten.
func Build(root, dir string) error {
	pkg, err := files(root)
	if err != nil {
		return err
	}
	if old, err := os.ReadDir(dir); err == nil && len(old) > 0 {
		return fmt.Errorf("%s is not empty", dir)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, name := range sortedKeys(pkg) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, pkg[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Check compares the package in dir with the repository under root and with
// the directory's limits, and returns one problem per difference.
func Check(root, dir string) ([]string, error) {
	want, err := files(root)
	if err != nil {
		return nil, err
	}
	var problems []string
	got := map[string][]byte{}
	odd := map[string]bool{}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if !d.Type().IsRegular() {
			odd[name] = true
			problems = append(problems, name+": not a regular file")
			return nil
		}
		got[name], err = os.ReadFile(p)
		return err
	})
	if err != nil {
		return nil, err
	}
	for _, name := range sortedKeys(got) {
		if body, ok := want[name]; !ok {
			problems = append(problems, name+": not part of the package")
		} else if !bytes.Equal(body, got[name]) {
			problems = append(problems, name+": differs from the repository's copy")
		}
	}
	for _, name := range sortedKeys(want) {
		if _, ok := got[name]; !ok && !odd[name] {
			problems = append(problems, name+": missing from the package")
		}
	}
	// The limits are read from the repository's side, so that a file already
	// reported as changed or missing is not reported twice.
	problems = append(problems, limits(want)...)
	return problems, nil
}

// isImage reports whether a file is an image or a font, which the directory's
// size limit for other files leaves out. It reads the bytes and not the name,
// so a large text file cannot pass by being called .png.
func isImage(body []byte) bool {
	kind := http.DetectContentType(body)
	return strings.HasPrefix(kind, "image/") || strings.HasPrefix(kind, "font/")
}

func limits(pkg map[string][]byte) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if len(pkg) > maxFiles {
		add("the package holds %d files; the directory takes %d at most", len(pkg), maxFiles)
	}
	names := map[string]bool{}
	for _, name := range sortedKeys(pkg) {
		if !isImage(pkg[name]) && len(pkg[name]) >= maxTextBytes {
			add("%s: %d bytes; the directory wants a file that is not an image under %d", name, len(pkg[name]), maxTextBytes)
		}
		if parts := strings.Split(name, "/"); parts[0] == "skills" {
			names[parts[1]] = true
		}
	}
	return append(append(problems, readmeProblems(string(pkg[readmePath]), names)...), iconProblems(pkg[iconPath])...)
}

// linkRes find a link's target in the three forms Markdown takes: inline,
// a reference definition, and an HTML attribute.
var linkRes = []*regexp.Regexp{
	regexp.MustCompile(`\]\(\s*<?([^)\s>]+)`),
	regexp.MustCompile(`(?m)^ {0,3}\[[^\]]+\]:\s*<?([^\s>]+)`),
	regexp.MustCompile(`(?i)\b(?:href|src)\s*=\s*["']?([^"'\s>]+)`),
}

// relative reports whether a link points at another file: it has no scheme
// and is not a place on the same page.
func relative(link string) bool {
	u, err := url.Parse(link)
	return err != nil || (!u.IsAbs() && !strings.HasPrefix(link, "#"))
}

// readmeProblems checks the package's page: long enough for the directory,
// which does not count words in code blocks; every skill named, since its
// safety scan looks for behaviour the plugin does not disclose; and no
// relative link, which would point at a file the package leaves out.
func readmeProblems(text string, skills map[string]bool) []string {
	var problems []string
	var prose []string
	fence := "" // the marker that opened the current code block
	for _, line := range strings.Split(text, "\n") {
		mark := ""
		for _, m := range []string{"```", "~~~"} {
			if strings.HasPrefix(strings.TrimSpace(line), m) {
				mark = m
			}
		}
		switch {
		case fence == "" && mark != "":
			fence = mark
		case fence == "":
			prose = append(prose, line)
		case mark == fence:
			fence = ""
		}
	}
	body := strings.Join(prose, "\n")
	if n := len(strings.Fields(body)); n < minWords {
		problems = append(problems, fmt.Sprintf("%s: %d words outside code blocks; the directory wants %d or more", readmePath, n, minWords))
	}
	sorted := make([]string, 0, len(skills))
	for s := range skills {
		sorted = append(sorted, s)
	}
	sort.Strings(sorted)
	for _, s := range sorted {
		if !strings.Contains(body, s) {
			problems = append(problems, fmt.Sprintf("%s: does not say what the skill %s does", readmePath, s))
		}
	}
	for _, re := range linkRes {
		for _, m := range re.FindAllStringSubmatch(body, -1) {
			if relative(m[1]) {
				problems = append(problems, fmt.Sprintf("%s: the link %s is not absolute", readmePath, m[1]))
			}
		}
	}
	return problems
}

func iconProblems(body []byte) []string {
	cfg, err := png.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return []string{fmt.Sprintf("%s: not a PNG: %v", iconPath, err)}
	}
	if cfg.Width != cfg.Height || cfg.Width < minIcon || cfg.Width > maxIcon {
		return []string{fmt.Sprintf("%s: %d by %d px; the directory wants a square of %d to %d", iconPath, cfg.Width, cfg.Height, minIcon, maxIcon)}
	}
	// The size is checked first, so that a header cannot ask for a huge image.
	if _, err := png.Decode(bytes.NewReader(body)); err != nil {
		return []string{fmt.Sprintf("%s: not a PNG: %v", iconPath, err)}
	}
	if len(body) >= maxIconBytes {
		return []string{fmt.Sprintf("%s: %d bytes; the directory wants under %d", iconPath, len(body), maxIconBytes)}
	}
	return nil
}
