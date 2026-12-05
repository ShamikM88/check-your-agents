package skillzip

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The release workflow runs only on a version tag, and checks the zip
// against skills/ before it attaches anything (issue #80).
func TestReleaseWorkflowRunsOnlyOnVersionTags(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		On map[string]map[string][]string `yaml:"on"`
	}
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatalf("parse release.yml: %v", err)
	}
	want := map[string]map[string][]string{"push": {"tags": {"v*"}}}
	if !reflect.DeepEqual(wf.On, want) {
		t.Fatalf("on = %v, want %v", wf.On, want)
	}
	text := string(raw)
	build := strings.Index(text, "cya-check skillzip build")
	check := strings.Index(text, "cya-check skillzip check")
	attach := strings.Index(text, "gh release")
	if build < 0 || check < 0 || attach < 0 || !(build < check && check < attach) {
		t.Fatalf("release.yml must build, then check, then attach the zip (positions %d, %d, %d)", build, check, attach)
	}
	// The tag must match the plugin version before anything is built (#81).
	version := strings.Index(text, `cya-check plugin --tag "$GITHUB_REF_NAME"`)
	if version < 0 || version > build {
		t.Fatalf("release.yml must check the plugin version against the tag before building (position %d, build %d)", version, build)
	}
}
