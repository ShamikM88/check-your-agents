package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const goodMarketplace = `{
  "name": "example-market",
  "owner": {"name": "Example Owner"},
  "description": "Synthetic marketplace for tests.",
  "plugins": [{
    "name": "example-plugin",
    "source": ".",
    "strict": true,
    "skills": ["./skills/alpha", "./skills/beta"]
  }]
}`

const goodManifest = `{"name": "example-plugin", "version": "1.2.3", "description": "Synthetic."}`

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

// good returns the files of a valid repository: two published skills and one
// draft, with both manifests. Each call returns a fresh map to change.
func good() map[string]string {
	return map[string]string{
		MarketplacePath:         goodMarketplace,
		ManifestPath:            goodManifest,
		"skills/alpha/SKILL.md": "alpha\n",
		"skills/beta/SKILL.md":  "beta\n",
		"skills/draft/SKILL.md": "draft\n",
		"docs/not-a-skill.md":   "outside skills/\n",
	}
}

var drafts = []string{"draft"}

func check(t *testing.T, files map[string]string) []string {
	t.Helper()
	problems, err := Check(tree(t, files), drafts)
	if err != nil {
		t.Fatal(err)
	}
	return problems
}

func wantProblem(t *testing.T, problems []string, part string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, part) {
			return
		}
	}
	t.Fatalf("problems = %q, want one containing %q", problems, part)
}

func TestCheckPassesOnAValidTree(t *testing.T) {
	if p := check(t, good()); len(p) != 0 {
		t.Fatalf("problems = %q, want none", p)
	}
}

func TestPublishedListsTheEntrySkills(t *testing.T) {
	got, err := Published(tree(t, good()))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"alpha", "beta"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Published = %q, want %q", got, want)
	}
}

func TestPublishedFailsWithoutAMarketplace(t *testing.T) {
	f := good()
	delete(f, MarketplacePath)
	if _, err := Published(tree(t, f)); err == nil {
		t.Fatal("Published succeeded with no marketplace file; want an error")
	}
}

func TestPublishedRefusesATraversalPath(t *testing.T) {
	f := good()
	f[MarketplacePath] = strings.Replace(goodMarketplace, `"./skills/beta"`, `"./skills/../docs"`, 1)
	if _, err := Published(tree(t, f)); err == nil {
		t.Fatal("Published accepted ./skills/../docs; want an error")
	}
}

func TestCheckFailures(t *testing.T) {
	cases := []struct {
		name   string
		change func(map[string]string)
		want   string
	}{
		{"skill folder not listed", func(f map[string]string) {
			f["skills/gamma/SKILL.md"] = "gamma\n"
		}, "skills/gamma: neither listed in the plugin nor a draft"},
		{"listed path missing", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"./skills/beta"`, `"./skills/beta", "./skills/missing"`, 1)
		}, "./skills/missing: no such skill folder"},
		{"folder without SKILL.md", func(f map[string]string) {
			delete(f, "skills/beta/SKILL.md")
			f["skills/beta/notes.md"] = "no skill file\n"
		}, "./skills/beta: no SKILL.md"},
		{"SKILL.md is a folder", func(f map[string]string) {
			delete(f, "skills/beta/SKILL.md")
			f["skills/beta/SKILL.md/notes.md"] = "a folder, not a skill file\n"
		}, "./skills/beta: no SKILL.md"},
		{"no marketplace name", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"name": "example-market"`, `"name": ""`, 1)
		}, MarketplacePath + ": name is missing"},
		{"missing marketplace", func(f map[string]string) {
			delete(f, MarketplacePath)
		}, MarketplacePath + ": missing"},
		{"missing manifest", func(f map[string]string) {
			delete(f, ManifestPath)
		}, ManifestPath + ": missing"},
		{"malformed marketplace", func(f map[string]string) {
			f[MarketplacePath] = `{"name": "x",`
		}, MarketplacePath + ": not valid JSON"},
		{"malformed manifest", func(f map[string]string) {
			f[ManifestPath] = `{name: x}`
		}, ManifestPath + ": not valid JSON"},
		{"duplicate path", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"./skills/beta"`, `"./skills/beta", "./skills/alpha"`, 1)
		}, "./skills/alpha: listed more than once"},
		{"mismatched names", func(f map[string]string) {
			f[ManifestPath] = `{"name": "other-plugin", "version": "1.2.3"}`
		}, `entry name "example-plugin" does not match the manifest name "other-plugin"`},
		{"path traversal", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"./skills/beta"`, `"./skills/../docs"`, 1)
		}, `"./skills/../docs": not of the form ./skills/<name>`},
		{"draft listed", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"./skills/beta"`, `"./skills/beta", "./skills/draft"`, 1)
		}, "./skills/draft: a draft, so it must not be listed"},
		{"draft with no folder", func(f map[string]string) {
			delete(f, "skills/draft/SKILL.md")
		}, `draft "draft" has no folder under skills/`},
		{"no owner name", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"owner": {"name": "Example Owner"}`, `"owner": {}`, 1)
		}, "owner.name is missing"},
		{"source not the root", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"source": "."`, `"source": "./plugins/x"`, 1)
		}, `source is "./plugins/x", want "."`},
		{"two plugin entries", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `}]`, `}, {"name": "second", "source": "."}]`, 1)
		}, "want exactly one plugin entry, found 2"},
		{"no version", func(f map[string]string) {
			f[ManifestPath] = `{"name": "example-plugin"}`
		}, ManifestPath + ": version is missing"},
		{"bad manifest name", func(f map[string]string) {
			f[ManifestPath] = `{"name": "Example Plugin", "version": "1.2.3"}`
		}, ManifestPath + `: name "Example Plugin" is not kebab-case`},
		{"bad entry name", func(f map[string]string) {
			f[MarketplacePath] = strings.Replace(goodMarketplace, `"name": "example-plugin"`, `"name": "Example Plugin"`, 1)
		}, MarketplacePath + `: entry name "Example Plugin" is not kebab-case`},
		{"malformed version", func(f map[string]string) {
			f[ManifestPath] = `{"name": "example-plugin", "version": "foo"}`
		}, ManifestPath + `: version "foo" is not of the form X.Y.Z`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := good()
			c.change(f)
			wantProblem(t, check(t, f), c.want)
		})
	}
}

func TestCheckVersion(t *testing.T) {
	root := tree(t, good())
	if p, err := CheckVersion(root, "v1.2.3"); err != nil || len(p) != 0 {
		t.Fatalf("CheckVersion(v1.2.3) = %q, %v; want no problems", p, err)
	}
	p, err := CheckVersion(root, "v1.2.4")
	if err != nil {
		t.Fatal(err)
	}
	wantProblem(t, p, `tag "v1.2.4" does not match the plugin version "1.2.3"`)

	// A malformed version fails even when the tag matches it (CU106-5).
	f := good()
	f[ManifestPath] = `{"name": "example-plugin", "version": "foo"}`
	p, err = CheckVersion(tree(t, f), "vfoo")
	if err != nil {
		t.Fatal(err)
	}
	wantProblem(t, p, `version "foo" is not of the form X.Y.Z`)
}

// A symbolic link under skills/ is reported, not skipped (CU106-9).
func TestCheckReportsASymlinkUnderSkills(t *testing.T) {
	root := tree(t, good())
	if err := os.Symlink(filepath.Join(root, "skills", "alpha"), filepath.Join(root, "skills", "linked")); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	problems, err := Check(root, drafts)
	if err != nil {
		t.Fatal(err)
	}
	wantProblem(t, problems, "skills/linked: a symbolic link")
}

// The repository's own manifests pass and list the five published skills: 0.3
// publishes agent-prompt (#95) and decision-brief (#75), so no draft is left.
func TestRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	problems, err := Check(root, Drafts)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %q, want none", problems)
	}
	got, err := Published(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(Drafts) != 0 {
		t.Errorf("Drafts = %q, want none in 0.3", Drafts)
	}
	if want := []string{"agent-ledger", "agent-prompt", "collect-reviews", "decision-brief", "verify-claims"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Published = %q, want %q", got, want)
	}
}

// The plugin description is the text the maintainer approved on #81, in each
// description field: the marketplace's, its plugin entry's and the manifest's
// (CU106-7 asked for the fields, not the raw text).
func TestRepositoryDescription(t *testing.T) {
	const approved = "Skills for keeping a Check Your Agents ledger: claim work, record outcomes, and check reviews and claims across AI agents."
	read := func(p string, v any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, v); err != nil {
			t.Fatal(err)
		}
	}
	var m struct {
		Description string `json:"description"`
		Plugins     []struct {
			Description string `json:"description"`
		} `json:"plugins"`
	}
	read(MarketplacePath, &m)
	var man struct {
		Description string `json:"description"`
	}
	read(ManifestPath, &man)
	if len(m.Plugins) != 1 {
		t.Fatalf("marketplace has %d plugin entries, want 1", len(m.Plugins))
	}
	for name, got := range map[string]string{
		"marketplace description":       m.Description,
		"marketplace entry description": m.Plugins[0].Description,
		"manifest description":          man.Description,
	} {
		if got != approved {
			t.Errorf("%s = %q, want the approved text", name, got)
		}
	}
}
