package skillzip

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/plugin"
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

// sample has two published skills (listed in the marketplace file) and one
// draft that is not listed, so the zip must leave the draft out (#81).
var sample = map[string]string{
	".claude-plugin/marketplace.json": `{"name": "m", "owner": {"name": "o"}, "plugins": [{"name": "p", "source": ".", "skills": ["./skills/alpha", "./skills/beta"]}]}`,
	"skills/alpha/SKILL.md":           "alpha\n",
	"skills/beta/SKILL.md":            "beta\n",
	"skills/beta/refs/example.md":     "example\n",
	"skills/draft/SKILL.md":           "draft, not published\n",
	"docs/not-shipped.md":             "outside skills/\n",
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

// A skill folder the plugin does not list (a draft) is not in the zip, and a
// change to it does not make the check fail.
func TestBuildLeavesOutUnlistedSkills(t *testing.T) {
	root := tree(t, sample)
	z := build(t, root)
	for _, n := range entries(t, z) {
		if strings.HasPrefix(n, "draft/") {
			t.Fatalf("zip holds %s, a skill the plugin does not list", n)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "draft", "SKILL.md"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if problems, err := Check(root, z); err != nil || len(problems) != 0 {
		t.Fatalf("Check after a draft edit = %q, %v; want no problems", problems, err)
	}
}

func TestBuildRefusesATreeWithNoMarketplace(t *testing.T) {
	files := map[string]string{}
	for k, v := range sample {
		files[k] = v
	}
	delete(files, ".claude-plugin/marketplace.json")
	if err := Build(tree(t, files), filepath.Join(t.TempDir(), "x.zip")); err == nil {
		t.Fatal("Build with no marketplace file succeeded; want an error")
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

// Build refuses a tree that would give an empty zip: no skill listed, or a
// listed skill whose folder is missing from an empty skills/ (CU106-3).
func TestBuildRefusesAnEmptySkillsFolder(t *testing.T) {
	for name, skills := range map[string]string{
		"nothing listed":          `[]`,
		"listed folder is absent": `["./skills/alpha"]`,
	} {
		t.Run(name, func(t *testing.T) {
			root := tree(t, map[string]string{".claude-plugin/marketplace.json": `{"name": "m", "owner": {"name": "o"}, "plugins": [{"name": "p", "source": ".", "skills": ` + skills + `}]}`})
			if err := os.MkdirAll(filepath.Join(root, "skills"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := Build(root, filepath.Join(t.TempDir(), "x.zip")); err == nil {
				t.Fatal("Build of an empty skills/ folder succeeded; want an error")
			}
		})
	}
}

// A zip entry from a skill that is not published is named as such (CU106-8).
func TestCheckNamesAnUnpublishedEntry(t *testing.T) {
	root := tree(t, sample)
	z := filepath.Join(t.TempDir(), "draft.zip")
	f, err := os.Create(z)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, name := range []string{"alpha/SKILL.md", "beta/SKILL.md", "beta/refs/example.md", "draft/SKILL.md"} {
		e, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.Write([]byte(sample["skills/"+name])); err != nil {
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
	if len(problems) != 1 || !strings.Contains(problems[0], "draft/SKILL.md: in the zip but not in a published skill") {
		t.Fatalf("problems = %q, want one naming draft/SKILL.md as not published", problems)
	}
}

// The repository's own zip builds and checks clean, holds a SKILL.md for each
// published skill, and holds nothing from a draft skill (#81).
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
	published, err := plugin.Published(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(published) == 0 {
		t.Fatal("no published skills found")
	}
	have := map[string]bool{}
	for _, n := range entries(t, z) {
		have[n] = true
		for _, d := range plugin.Drafts {
			if strings.HasPrefix(n, d+"/") {
				t.Errorf("zip holds %s, from the draft skill %s", n, d)
			}
		}
	}
	for _, s := range published {
		if !have[s+"/SKILL.md"] {
			t.Errorf("zip has no %s/SKILL.md", s)
		}
	}
}
