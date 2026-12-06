package regrade

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/results"
)

// recordedSets pairs each manifest set with the folder of its recorded runs.
// A new manifest must be added here, so that its runs are regraded too.
var recordedSets = []struct{ manifest, set, dir string }{
	{"sets.json", "R2", "R2/2026-11-28"},
	{"sets.json", "R4", "R4/2026-11-28"},
	{"sets-2026-11-29.json", "R2", "R2/2026-11-29"},
	{"sets-2026-11-29.json", "R4", "R4/2026-11-29"},
	{"sets-2026-11-29b.json", "R2", "R2/2026-11-29b"},
	{"sets-2026-11-29c.json", "R2", "R2/2026-11-29c"},
	{"sets-2026-12-04.json", "R4", "R4/2026-12-04"},
	{"sets-2026-12-05.json", "R4", "R4/2026-12-05"},
	{"sets-2026-12-05b.json", "R4", "R4/2026-12-05"},
	{"sets-2026-12-06.json", "R4", "R4/2026-12-06"},
	{"sets-2026-12-06b.json", "R4", "R4/2026-12-06b"},
}

func runKey(r results.Run) string {
	return fmt.Sprintf("%s|%s|%s|%s|%d", r.Test, r.Date, r.Product, r.Model, r.Run)
}

// #109: every recorded run with a snapshot is regraded with today's checks. A
// run recorded as a pass must still pass, so a new rule can never leave a
// stale pass behind. A recorded fail may now pass: some runs were regraded
// fail after review, for reasons the checks do not catch.
func TestRecordedPassesStillPass(t *testing.T) {
	root := filepath.Join("..", "..")
	manifests, err := filepath.Glob(filepath.Join(root, "results", "regrade", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, s := range recordedSets {
		covered[s.manifest] = true
	}
	for _, m := range manifests {
		if !covered[filepath.Base(m)] {
			t.Errorf("%s is not in recordedSets, so its runs are not regraded", filepath.Base(m))
		}
	}

	recorded := map[string]map[string]string{} // results file -> run key -> grade
	grade := func(file, key string) (string, bool) {
		if recorded[file] == nil {
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
			if err != nil {
				t.Fatal(err)
			}
			var f results.File
			if err := json.Unmarshal(data, &f); err != nil {
				t.Fatalf("parse %s: %v", file, err)
			}
			recorded[file] = map[string]string{}
			for _, r := range f.Runs {
				recorded[file][runKey(r)] = r.Grade
			}
		}
		g, ok := recorded[file][key]
		return g, ok
	}

	checked := 0
	for _, s := range recordedSets {
		manifest := filepath.Join(root, "results", "regrade", s.manifest)
		set, err := loadManifest(manifest, root)
		if err != nil {
			t.Fatalf("%s: %v", s.manifest, err)
		}
		report, err := Run(Options{Root: root, ManifestPath: manifest, SetName: s.set, RunsDir: filepath.Join(root, "results", "runs", filepath.FromSlash(s.dir)), Protocol: "0.2"})
		if err != nil {
			t.Fatalf("%s %s: %v", s.manifest, s.set, err)
		}
		resultsFile := set.Sets[s.set].ResultsFile
		for _, rr := range report.Runs {
			g, ok := grade(resultsFile, runKey(rr.Result))
			if !ok {
				t.Errorf("%s %s %s: no recorded run in %s", s.manifest, s.set, rr.Directory, resultsFile)
				continue
			}
			checked++
			if g == "pass" && !rr.Passed {
				sort.Strings(rr.Problems)
				t.Errorf("%s %s %s is recorded as a pass but now fails: %q", s.manifest, s.set, rr.Directory, rr.Problems)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no recorded run was regraded")
	}
}

// CU110-1: every manifest set with runs is in recordedSets, not only every
// manifest file.
func TestRecordedSetsCoverEveryManifestSet(t *testing.T) {
	root := filepath.Join("..", "..")
	listed := map[string]bool{}
	for _, s := range recordedSets {
		listed[s.manifest+"|"+s.set] = true
	}
	manifests, err := filepath.Glob(filepath.Join(root, "results", "regrade", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range manifests {
		set, err := loadManifest(m, root)
		if err != nil {
			t.Fatalf("%s: %v", m, err)
		}
		for name, s := range set.Sets {
			runs := 0
			for _, test := range s.Tests {
				runs += len(test.Runs)
			}
			if runs > 0 && !listed[filepath.Base(m)+"|"+name] {
				t.Errorf("%s set %s has %d runs but is not in recordedSets", filepath.Base(m), name, runs)
			}
		}
	}
}
