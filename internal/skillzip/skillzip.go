// Package skillzip builds the release zip of the published skills and checks
// a zip against them (issues #80 and #81). The release workflow builds the zip
// from the tagged commit and checks it before attaching it, so the download
// holds exactly what the tag holds.
package skillzip

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/plugin"
)

// modified is the fixed time stamped on every entry, so that one tree always
// gives the same bytes.
var modified = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// files reads every regular file in the published skill folders, keyed by its
// path relative to skills/ with forward slashes (so "agent-ledger/SKILL.md").
// The published skills are the ones the plugin marketplace lists (#81); a
// draft folder under skills/ is left out. Anything that is neither a folder
// nor a regular file, such as a symbolic link, is an error: the zip must not
// depend on what a link points at.
func files(root string) (map[string][]byte, error) {
	published, err := plugin.Published(root)
	if err != nil {
		return nil, fmt.Errorf("the published skills: %w", err)
	}
	dir := filepath.Join(root, "skills")
	out := map[string][]byte{}
	for _, name := range published {
		if err := walk(dir, filepath.Join(dir, name), out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// walk adds every regular file under sub to out, keyed relative to dir.
func walk(dir, sub string, out map[string][]byte) error {
	return filepath.WalkDir(sub, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = body
		return nil
	})
}

func sortedKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Build writes a zip of every file in the published skill folders to out. Each entry is
// named <skill>/<path>, so unzipping it into a tool's skills folder gives one
// folder per skill. Entries are sorted and carry a fixed time.
func Build(root, out string) error {
	fsys, err := files(root)
	if err != nil {
		return err
	}
	if len(fsys) == 0 {
		return fmt.Errorf("no files under %s", filepath.Join(root, "skills"))
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range sortedKeys(fsys) {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: modified}
		h.SetMode(0o644)
		e, err := w.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := e.Write(fsys[name]); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, buf.Bytes(), 0o644)
}

// Check compares the zip at zipPath with the published skills under
// <root>/skills (the folders the plugin marketplace lists) and returns one
// problem per difference: an entry with no published file, a published file
// with no entry, or an entry whose content differs. Folder entries in the zip
// are ignored.
func Check(root, zipPath string) ([]string, error) {
	want, err := files(root)
	if err != nil {
		return nil, err
	}
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	got := map[string][]byte{}
	var problems []string
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if _, dup := got[f.Name]; dup {
			problems = append(problems, fmt.Sprintf("%s: appears more than once in the zip", f.Name))
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		got[f.Name] = body
	}
	for _, name := range sortedKeys(got) {
		body, ok := want[name]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("%s: in the zip but not in a published skill", name))
		case !bytes.Equal(body, got[name]):
			problems = append(problems, fmt.Sprintf("%s: differs from skills/%s", name, name))
		}
	}
	for _, name := range sortedKeys(want) {
		if _, ok := got[name]; !ok {
			problems = append(problems, fmt.Sprintf("skills/%s: missing from the zip", name))
		}
	}
	sort.Strings(problems)
	return problems, nil
}
