// Package plugin checks the Claude Code plugin marketplace files (issue #81)
// against the skills/ folder. The repository is a marketplace with one plugin
// at its root; the marketplace entry's skills list names the published skills,
// and that list is the one place a skill is published: the release zip reads
// it too. A folder under skills/ must be listed or be a draft.
//
// The format follows Claude Code's plugin documentation, read 2026-12-05:
// https://code.claude.com/docs/en/plugins/marketplace-reference and
// https://code.claude.com/docs/en/plugins/manifest-reference.
package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	// MarketplacePath is the marketplace catalogue, relative to the root.
	MarketplacePath = ".claude-plugin/marketplace.json"
	// ManifestPath is the plugin manifest, relative to the root.
	ManifestPath = ".claude-plugin/plugin.json"
)

// Drafts are the skill folders under skills/ that are not published yet:
// moving one from here to the marketplace entry's skills list publishes it in
// the plugin and the release zip at once. 0.3 published the last two,
// agent-prompt (#95) and decision-brief (#75), so none is left.
var Drafts = []string{}

type marketplace struct {
	Name  string `json:"name"`
	Owner struct {
		Name string `json:"name"`
	} `json:"owner"`
	Plugins []entry `json:"plugins"`
}

type entry struct {
	Name   string   `json:"name"`
	Source any      `json:"source"`
	Skills []string `json:"skills"`
}

type manifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

var (
	skillPathRe = regexp.MustCompile(`^\./skills/([a-z0-9][a-z0-9-]*)$`)
	kebabRe     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	versionRe   = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

// readJSON reads a JSON file under root. A missing file or bad JSON is
// reported as a problem; any other read error is returned.
func readJSON(root, rel string, v any) (problem string, err error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, fs.ErrNotExist) {
		return rel + ": missing", nil
	}
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Sprintf("%s: not valid JSON: %v", rel, err), nil
	}
	return "", nil
}

// Published returns the names of the skills the marketplace entry lists, in
// the order listed. It fails if the marketplace file is missing or malformed,
// has no single plugin entry, or lists a path not of the form ./skills/<name>.
func Published(root string) ([]string, error) {
	var m marketplace
	problem, err := readJSON(root, MarketplacePath, &m)
	if err != nil {
		return nil, err
	}
	if problem != "" {
		return nil, errors.New(problem)
	}
	if len(m.Plugins) != 1 {
		return nil, fmt.Errorf("%s: want exactly one plugin entry, found %d", MarketplacePath, len(m.Plugins))
	}
	var names []string
	for _, p := range m.Plugins[0].Skills {
		sub := skillPathRe.FindStringSubmatch(p)
		if sub == nil {
			return nil, fmt.Errorf("%s: %q: not of the form ./skills/<name>", MarketplacePath, p)
		}
		names = append(names, sub[1])
	}
	return names, nil
}

// Check compares the marketplace and plugin manifests with <root>/skills and
// returns one problem per disagreement. drafts names the skill folders that
// are deliberately not published.
func Check(root string, drafts []string) ([]string, error) {
	var problems []string
	add := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }

	var m marketplace
	mp, err := readJSON(root, MarketplacePath, &m)
	if err != nil {
		return nil, err
	}
	var man manifest
	pp, err := readJSON(root, ManifestPath, &man)
	if err != nil {
		return nil, err
	}
	if mp != "" {
		problems = append(problems, mp)
	}
	if pp != "" {
		problems = append(problems, pp)
	}
	if mp != "" {
		return problems, nil
	}

	if m.Name == "" {
		add("%s: name is missing", MarketplacePath)
	}
	if m.Owner.Name == "" {
		add("%s: owner.name is missing", MarketplacePath)
	}
	if len(m.Plugins) != 1 {
		add("%s: want exactly one plugin entry, found %d", MarketplacePath, len(m.Plugins))
		return problems, nil
	}
	e := m.Plugins[0]
	if s, ok := e.Source.(string); !ok || s != "." {
		add("%s: source is %q, want \".\" (the repository root)", MarketplacePath, fmt.Sprint(e.Source))
	}
	if !kebabRe.MatchString(e.Name) {
		add("%s: entry name %q is not kebab-case", MarketplacePath, e.Name)
	}
	if pp == "" {
		if !kebabRe.MatchString(man.Name) {
			add("%s: name %q is not kebab-case", ManifestPath, man.Name)
		}
		if e.Name != man.Name {
			add("%s: entry name %q does not match the manifest name %q", MarketplacePath, e.Name, man.Name)
		}
		if man.Version == "" {
			add("%s: version is missing", ManifestPath)
		} else if !versionRe.MatchString(man.Version) {
			add("%s: version %q is not of the form X.Y.Z", ManifestPath, man.Version)
		}
	}

	isDraft := map[string]bool{}
	for _, d := range drafts {
		isDraft[d] = true
	}
	listed := map[string]bool{}
	for _, p := range e.Skills {
		sub := skillPathRe.FindStringSubmatch(p)
		if sub == nil {
			add("%s: %q: not of the form ./skills/<name>", MarketplacePath, p)
			continue
		}
		name := sub[1]
		if listed[name] {
			add("%s: %s: listed more than once", MarketplacePath, p)
			continue
		}
		listed[name] = true
		if isDraft[name] {
			add("%s: %s: a draft, so it must not be listed", MarketplacePath, p)
		}
		dir := filepath.Join(root, "skills", name)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			add("%s: %s: no such skill folder", MarketplacePath, p)
			continue
		}
		// SKILL.md must be a regular file: a folder of that name is not a
		// skill, and the zip would ship one without its SKILL.md (CG106-1).
		if fi, err := os.Lstat(filepath.Join(dir, "SKILL.md")); err != nil || !fi.Mode().IsRegular() {
			add("%s: %s: no SKILL.md", MarketplacePath, p)
		}
	}

	dirs, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	present := map[string]bool{}
	for _, d := range dirs {
		if d.Type()&fs.ModeSymlink != 0 {
			add("skills/%s: a symbolic link; a skill must be a real folder", d.Name())
			continue
		}
		if !d.IsDir() {
			continue
		}
		present[d.Name()] = true
		if !listed[d.Name()] && !isDraft[d.Name()] {
			add("skills/%s: neither listed in the plugin nor a draft", d.Name())
		}
	}
	for _, d := range sortedCopy(drafts) {
		if !present[d] {
			add("draft %q has no folder under skills/", d)
		}
	}
	return problems, nil
}

// CheckVersion reports a problem when a release tag (for example "v0.2.0")
// does not match the plugin manifest's version, so installs update exactly
// when a release is tagged.
func CheckVersion(root, tag string) ([]string, error) {
	var man manifest
	p, err := readJSON(root, ManifestPath, &man)
	if err != nil {
		return nil, err
	}
	if p != "" {
		return []string{p}, nil
	}
	if !versionRe.MatchString(man.Version) {
		return []string{fmt.Sprintf("%s: version %q is not of the form X.Y.Z", ManifestPath, man.Version)}, nil
	}
	if strings.TrimPrefix(tag, "v") != man.Version || !strings.HasPrefix(tag, "v") {
		return []string{fmt.Sprintf("%s: tag %q does not match the plugin version %q", ManifestPath, tag, man.Version)}, nil
	}
	return nil, nil
}

func sortedCopy(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}
