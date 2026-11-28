package skillzip

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// tree writes files (slash paths relative to root) and returns root.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

var sample = map[string]string{
	"skills/alpha/SKILL.md":       "alpha\n",
	"skills/beta/SKILL.md":        "beta\n",
	"skills/beta/refs/example.md": "example\n",
	"docs/not-shipped.md":         "outside skills/\n",
}

func build(t *testing.T, root string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "skills.zip")
	if err := Build(root, out); err != nil {
		t.Fatalf("Build: %v", err)
	}
	return out
}

func entries(t *testing.T, zipPath string) []string {
	t.Helper()
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var names []string
	for _, f := range r.File {
		names = append(names, f.Name)
	}
	return names
}

func TestBuildNamesOneFolderPerSkill(t *testing.T) {
	root := tree(t, sample)
	got := entries(t, build(t, root))
	want := []string{"alpha/SKILL.md", "beta/SKILL.md", "beta/refs/example.md"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("entries = %q, want %q", got, want)
	}
}

func TestBuildIsReproducible(t *testing.T) {
	root := tree(t, sample)
	a, err := os.ReadFile(build(t, root))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(build(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("two builds of the same tree differ")
	}
}

func TestCheckPassesOnAFreshBuild(t *testing.T) {
	root := tree(t, sample)
	problems, err := Check(root, build(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %q, want none", problems)
	}
}

func TestCheckFailsOnOneFileDifference(t *testing.T) {
	cases := map[string]func(t *testing.T, root string){
		"a file added to skills/": func(t *testing.T, root string) {
			if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "extra.md"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"a file removed from skills/": func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "skills", "beta", "refs", "example.md")); err != nil {
				t.Fatal(err)
			}
		},
		"a file changed in skills/": func(t *testing.T, root string) {
			if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "SKILL.md"), []byte("alpha, edited\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			root := tree(t, sample)
			z := build(t, root)
			change(t, root)
			problems, err := Check(root, z)
			if err != nil {
				t.Fatal(err)
			}
			if len(problems) != 1 {
				t.Fatalf("problems = %q, want exactly one", problems)
			}
		})
	}
}

func TestCheckFailsOnAnExtraZipEntry(t *testing.T) {
	root := tree(t, sample)
	z := filepath.Join(t.TempDir(), "extra.zip")
	f, err := os.Create(z)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, name := range []string{"alpha/SKILL.md", "beta/SKILL.md", "beta/refs/example.md", "gamma/SKILL.md"} {
		e, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		body := sample["skills/"+name]
		if body == "" {
			body = "stray\n"
		}
		if _, err := e.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	problems, err := Check(root, z)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "gamma/SKILL.md") {
		t.Fatalf("problems = %q, want one naming gamma/SKILL.md", problems)
	}
}

func TestBuildRefusesAnEmptySkillsFolder(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Build(root, filepath.Join(t.TempDir(), "x.zip")); err == nil {
		t.Fatal("Build of an empty skills/ folder succeeded; want an error")
	}
}

// The repository's own skills/ folder builds and checks clean, and the zip
// holds a SKILL.md for every skill folder.
func TestRepositorySkills(t *testing.T) {
	root := filepath.Join("..", "..")
	z := build(t, root)
	problems, err := Check(root, z)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %q, want none", problems)
	}
	dirs, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, d := range dirs {
		if d.IsDir() {
			want = append(want, d.Name()+"/SKILL.md")
		}
	}
	have := map[string]bool{}
	for _, n := range entries(t, z) {
		have[n] = true
	}
	sort.Strings(want)
	for _, n := range want {
		if !have[n] {
			t.Errorf("zip has no %s", n)
		}
	}
	if len(want) == 0 {
		t.Fatal("no skill folders found")
	}
}
