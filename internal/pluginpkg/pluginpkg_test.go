package pluginpkg

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func icon(t *testing.T, w, h int) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// hugeIcon is a small file whose header claims 100000 by 100000 pixels.
func hugeIcon(t *testing.T) string {
	t.Helper()
	b := []byte(icon(t, 512, 512))
	binary.BigEndian.PutUint32(b[16:], 100000)
	binary.BigEndian.PutUint32(b[20:], 100000)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	return string(b)
}

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo writes a synthetic repository with two published skills, one of them
// with a script, and files the package must leave out. change edits it.
func repo(t *testing.T, change map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		".claude-plugin/marketplace.json": `{"name":"demo","owner":{"name":"Example"},"plugins":[{"name":"demo","source":".","skills":["./skills/alpha","./skills/beta"]}]}`,
		".claude-plugin/plugin.json":      `{"name":"demo","version":"1.2.3"}`,
		"skills/alpha/SKILL.md":           "alpha\n",
		"skills/beta/SKILL.md":            "beta\n",
		"skills/beta/scripts/run.py":      "print()\n",
		"skills/draft/SKILL.md":           "draft\n",
		"LICENSE":                         "Synthetic licence.\n",
		"README.md":                       "The repository's page.\n",
		"CLAUDE.md":                       "Rules.\n",
		"plugin/README.md":                "# Demo\n\nalpha and beta. " + strings.Repeat("word ", 40) + "[site](https://example.com)\n",
		"plugin/icon.png":                 icon(t, 512, 512),
	}
	for k, v := range change {
		files[k] = v
	}
	for k, v := range files {
		write(t, root, k, v)
	}
	return root
}

func built(t *testing.T, root string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "pkg")
	if err := Build(root, dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func check(t *testing.T, root, dir string) []string {
	t.Helper()
	p, err := Check(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func wantOne(t *testing.T, problems []string, part string) {
	t.Helper()
	if len(problems) != 1 || !strings.Contains(problems[0], part) {
		t.Fatalf("problems = %q, want one with %q", problems, part)
	}
}

func list(t *testing.T, dir string) []string {
	t.Helper()
	var got []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	return got
}

func TestBuildHoldsExactlyThePackage(t *testing.T) {
	root := repo(t, nil)
	dir := built(t, root)
	want := []string{".claude-plugin/icon.png", ".claude-plugin/plugin.json", "LICENSE", "README.md",
		"skills/alpha/SKILL.md", "skills/beta/SKILL.md", "skills/beta/scripts/run.py"}
	if got := list(t, dir); !reflect.DeepEqual(got, want) {
		t.Fatalf("package = %q, want %q", got, want)
	}
	b, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil || !strings.HasPrefix(string(b), "# Demo") {
		t.Fatalf("README.md must be the package's own page, got %q, %v", b, err)
	}
	if p := check(t, root, dir); len(p) != 0 {
		t.Fatalf("problems = %q, want none", p)
	}
}

func TestBuildRefusesAFolderThatHoldsFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "keep.txt", "mine")
	if err := Build(repo(t, nil), dir); err == nil {
		t.Fatal("want an error for a folder that is not empty")
	}
	if got := list(t, dir); !reflect.DeepEqual(got, []string{"keep.txt"}) {
		t.Fatalf("the folder was changed: %q", got)
	}
}

func TestBuildNeedsEverySource(t *testing.T) {
	for _, rel := range []string{"plugin/README.md", "plugin/icon.png", "LICENSE", ".claude-plugin/plugin.json"} {
		root := repo(t, nil)
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatal(err)
		}
		if err := Build(root, filepath.Join(t.TempDir(), "pkg")); err == nil {
			t.Errorf("no error with %s missing", rel)
		}
	}
}

func TestCheckComparesWithTheRepository(t *testing.T) {
	root := repo(t, nil)
	for _, tc := range []struct {
		name   string
		change func(dir string)
		want   string
	}{
		{"missing skill", func(d string) { os.RemoveAll(filepath.Join(d, "skills", "alpha")) }, "skills/alpha/SKILL.md: missing"},
		{"extra file", func(d string) { write(t, d, "notes.txt", "x") }, "notes.txt: not part of the package"},
		{"changed file", func(d string) { write(t, d, "skills/beta/SKILL.md", "changed\n") }, "skills/beta/SKILL.md: differs"},
		{"old version", func(d string) { write(t, d, ".claude-plugin/plugin.json", `{"name":"demo","version":"1.2.2"}`) }, "plugin.json: differs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := built(t, root)
			tc.change(dir)
			wantOne(t, check(t, root, dir), tc.want)
		})
	}
}

func TestCheckRefusesASymbolicLink(t *testing.T) {
	root := repo(t, nil)
	dir := built(t, root)
	p := filepath.Join(dir, "LICENSE")
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "LICENSE"), p); err != nil {
		t.Skipf("this system cannot make a symbolic link: %v", err)
	}
	wantOne(t, check(t, root, dir), "LICENSE: not a regular file")
}

// The directory's own limits, each at its edge.
func TestCheckDirectoryLimits(t *testing.T) {
	many := func(n int) map[string]string {
		m := map[string]string{}
		for i := 0; i < n; i++ {
			m[fmt.Sprintf("skills/beta/f%03d.txt", i)] = "x"
		}
		return m
	}
	page := func(words int, rest string) string {
		return "alpha beta " + strings.Repeat("word ", words-2) + rest
	}
	for _, tc := range []struct {
		name   string
		change map[string]string
		want   string // "" when the package passes
	}{
		{"512 files", many(505), ""},
		{"513 files", many(506), "513 files"},
		{"a file under 256 KiB", map[string]string{"skills/beta/big.txt": strings.Repeat("x", 256*1024-1)}, ""},
		{"a file of 256 KiB", map[string]string{"skills/beta/big.txt": strings.Repeat("x", 256*1024)}, "big.txt: 262144 bytes"},
		{"40 words", map[string]string{"plugin/README.md": page(40, "")}, ""},
		{"39 words", map[string]string{"plugin/README.md": page(39, "")}, "39 words"},
		{"code does not count", map[string]string{"plugin/README.md": page(39, "\n```\nfive more words in code\n```\n")}, "39 words"},
		{"tilde code does not count", map[string]string{"plugin/README.md": page(39, "\n~~~\nfive more words in code\n~~~\n")}, "39 words"},
		{"a backtick line inside a tilde block", map[string]string{"plugin/README.md": page(39, "\n~~~\n```\nstill code here\n~~~\n")}, "39 words"},
		{"a relative reference link", map[string]string{"plugin/README.md": page(60, "[docs][d]\n\n[d]: docs/ref.md\n")}, "docs/ref.md"},
		{"a relative HTML link", map[string]string{"plugin/README.md": page(60, "<img src=\"logo.png\">")}, "logo.png"},
		{"an http link", map[string]string{"plugin/README.md": page(60, "[a](http://example.com) [b](#top)")}, ""},
		{"a text file named as an image", map[string]string{"skills/beta/big.png": strings.Repeat("x", 256*1024)}, "big.png: 262144 bytes"},
		{"a whole image beside the icon", map[string]string{"skills/beta/a.png": icon(t, 512, 512)}, "a.png: not text"},
		{"an icon with bytes after its end", map[string]string{"plugin/icon.png": icon(t, 512, 512) + "x"}, "after the end of the image"},
		{"an icon that claims a huge size", map[string]string{"plugin/icon.png": hugeIcon(t)}, "100000 by 100000"},
		{"an .ico file", map[string]string{"skills/beta/a.ico": "\x00\x00\x01\x00\x01\x00"}, "a.ico: not text"},
		{"a zip file", map[string]string{"skills/beta/a.zip": "PK\x03\x04\x00\xff"}, "a.zip: not text"},
		{"a drawing in SVG", map[string]string{"skills/beta/a.svg": "<svg xmlns=\"http://www.w3.org/2000/svg\"/>"}, ""},
		{"a macOS system file", map[string]string{"skills/beta/.DS_Store": "x"}, ".DS_Store: a system file"},
		{"a Windows system file", map[string]string{"skills/beta/thumbs.db": "x"}, "thumbs.db: a system file"},
		{"a system folder", map[string]string{"skills/beta/__MACOSX/a.txt": "x"}, "a.txt: a system file"},
		{"indented code does not count", map[string]string{"plugin/README.md": page(39, "\n\n    five more words in code\n")}, "39 words"},
		{"a longer fence holds a shorter one", map[string]string{"plugin/README.md": page(39, "\n````\n```\nstill code here\n````\n")}, "39 words"},
		{"an indented line in a paragraph counts", map[string]string{"plugin/README.md": page(39, "\n    fortieth\n")}, ""},
		{"icon cut short", map[string]string{"plugin/icon.png": icon(t, 512, 512)[:60]}, "not a PNG"},
		{"a relative link", map[string]string{"plugin/README.md": page(60, "[docs](docs/checks.md)")}, "docs/checks.md"},
		{"a skill the page leaves out", map[string]string{"plugin/README.md": "alpha " + strings.Repeat("word ", 60)}, "beta"},
		{"icon 2048", map[string]string{"plugin/icon.png": icon(t, 2048, 2048)}, ""},
		{"icon too small", map[string]string{"plugin/icon.png": icon(t, 511, 511)}, "511 by 511"},
		{"icon too large", map[string]string{"plugin/icon.png": icon(t, 2049, 2049)}, "2049 by 2049"},
		{"icon not square", map[string]string{"plugin/icon.png": icon(t, 512, 600)}, "512 by 600"},
		{"icon not a PNG", map[string]string{"plugin/icon.png": "GIF89a"}, "not a PNG"},
		{"icon over 2 MB", map[string]string{"plugin/icon.png": icon(t, 512, 512) + strings.Repeat("x", 2000000)}, "bytes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := repo(t, tc.change)
			p := check(t, root, built(t, root))
			if tc.want == "" {
				if len(p) != 0 {
					t.Fatalf("problems = %q, want none", p)
				}
				return
			}
			wantOne(t, p, tc.want)
		})
	}
}

// Names must hold on Windows and macOS.
func TestPortableNames(t *testing.T) {
	for name, want := range map[string]bool{
		"skills/a/SKILL.md": true, "skills/a/console.md": true, ".claude-plugin/icon.png": true,
		"skills/a/con.md": false, "skills/PRN/a.md": false, "skills/a/b:c.md": false,
		"skills/a/b.": false, "skills/a /b.md": false, "skills/a/COM1.txt": false,
		"skills/a/bad\nname.md": false, "skills/a/COM¹.md": false, "skills/a/lpt³": false,
	} {
		if got := portable(name); got != want {
			t.Errorf("portable(%q) = %v, want %v", name, got, want)
		}
	}
	pkg := map[string][]byte{"skills/a/Notes.md": []byte("x"), "skills/a/notes.md": []byte("x")}
	if p := nameProblems(pkg); len(p) != 1 || !strings.Contains(p[0], "differ only by case") {
		t.Errorf("problems = %q, want one about names that differ only by case", p)
	}
}

// The repository's own package passes.
func TestRepositoryPackage(t *testing.T) {
	root := filepath.Join("..", "..")
	if p := check(t, root, built(t, root)); len(p) != 0 {
		t.Fatalf("problems = %q, want none", p)
	}
}

// The release workflow checks the tag, then builds and checks the package
// before it pushes it, and never forces a push.
func TestReleaseWorkflowPublishesThePackage(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatal(err)
	}
	var runs string
	for _, s := range wf.Jobs["release"].Steps {
		runs += s.Run + "\n"
	}
	if !strings.Contains(runs, "set -o pipefail") {
		t.Error("release.yml: a failed read of the plugin branch must stop the step (set -o pipefail)")
	}
	last := -1
	for _, want := range []string{"cya-check plugin --tag", "cya-check pluginpkg build", "cya-check pluginpkg check", "git push origin"} {
		i := strings.Index(runs, want)
		if i <= last {
			t.Fatalf("release.yml: %q is missing or out of order", want)
		}
		last = i
	}
	for _, bad := range []string{"--force", "push -f", "push origin +", "\"+$"} {
		if strings.Contains(runs, bad) {
			t.Errorf("release.yml must not force a push: found %q", bad)
		}
	}
}
