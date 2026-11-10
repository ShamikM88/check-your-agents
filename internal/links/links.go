// Package links checks that every relative link in README.md, docs/** and
// skills/** resolves to a file in the repository. http(s) links, mailto
// links and in-page anchors are skipped, and (../)+issues/N and (../)+pull/N
// are allowed as GitHub-only links. Links inside fenced code blocks are not
// checked.
package links

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	linkRe = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)\)`)
	// githubOnly matches ../issues/N and ../pull/N at any depth.
	githubOnly = regexp.MustCompile(`^(\.\./)+(issues|pull)/[0-9]+$`)
	fenceRe    = regexp.MustCompile("^(```|~~~)")
)

// markdownFiles returns README.md at the root plus every .md file under
// docs/ and skills/, sorted for a stable order.
func markdownFiles(root string) ([]string, error) {
	var files []string
	if info, err := os.Stat(filepath.Join(root, "README.md")); err == nil && !info.IsDir() {
		files = append(files, "README.md")
	}
	for _, dir := range []string{"docs", "skills"} {
		base := filepath.Join(root, dir)
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil // the directory is not there yet
				}
				return err
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				rel, _ := filepath.Rel(root, path)
				files = append(files, filepath.ToSlash(rel))
			}
			if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

// CheckTree walks README.md, docs/ and skills/ under root and returns one
// problem string per link that does not resolve.
func CheckTree(root string) []string {
	files, err := markdownFiles(root)
	if err != nil {
		return []string{fmt.Sprintf("links: %v", err)}
	}
	var problems []string
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			problems = append(problems, fmt.Sprintf("links: %s: %v", rel, err))
			continue
		}
		inFence := false
		for lineNo, line := range strings.Split(string(data), "\n") {
			if fenceRe.MatchString(line) {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			for _, m := range linkRe.FindAllStringSubmatch(line, -1) {
				target := m[1]
				if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
					strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
					continue
				}
				if githubOnly.MatchString(target) {
					continue
				}
				resolved := filepath.Clean(filepath.Join(filepath.Dir(rel), strings.TrimSuffix(target, "/")))
				if target == "" || target == "/" {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q does not resolve", rel, lineNo+1, target))
					continue
				}
				// The link must stay inside the repository root, whether or
				// not the outside target happens to exist on this machine.
				if resolved == ".." || strings.HasPrefix(resolved, ".."+string(filepath.Separator)) {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q escapes the repository", rel, lineNo+1, target))
					continue
				}
				targetPath := filepath.Join(root, resolved)
				if _, err := os.Stat(targetPath); err != nil {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q does not resolve", rel, lineNo+1, target))
					continue
				}
				// A symlink inside the tree can point outside it; compare
				// canonical paths after resolving symlinks.
				if escapesRoot(root, targetPath) {
					problems = append(problems, fmt.Sprintf("%s:%d: link to %q escapes the repository", rel, lineNo+1, target))
				}
			}
		}
	}
	return problems
}

// escapesRoot reports whether target, after resolving symlinks, lies
// outside root. A symlink inside the tree can point outside it, and the
// link's target then resolves lexically inside the root, so only a
// canonical-path comparison catches it. Errors resolve to false: the
// caller has already checked the target exists.
func escapesRoot(root, target string) bool {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rootCanon, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return false
	}
	targetCanon, err := filepath.EvalSymlinks(targetAbs)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootCanon, targetCanon)
	if err != nil {
		return true
	}
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
