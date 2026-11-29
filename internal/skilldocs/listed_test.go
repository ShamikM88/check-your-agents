package skilldocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every skill under skills/ is listed where a reader looks for it: the
// README's "Where to look", the docs index and the security page's table of
// what each skill may do. A new skill that misses one of them fails here
// (raised on #98 and #99, where the drafts first left them out).
func TestEverySkillIsListed(t *testing.T) {
	root := filepath.Join("..", "..")
	pages := map[string]string{ // page -> the link it uses for skill <name>
		"README.md":        "](docs/skills/%s.md)",
		"docs/README.md":   "](skills/%s.md)",
		"docs/security.md": "](skills/%s.md)",
	}
	entries, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Fatal("no skills found under skills/")
	}
	for page, form := range pages {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(page)))
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, name := range names {
			if link := strings.Replace(form, "%s", name, 1); !strings.Contains(text, link) {
				t.Errorf("%s does not link the %s skill as %s", page, name, link)
			}
		}
	}
}
