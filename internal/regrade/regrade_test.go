package regrade

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/results"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "regrade", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func testManifest(t *testing.T, root string, count int) (Options, *Manifest) {
	t.Helper()
	m := &Manifest{Format: 1, Sets: map[string]Set{
		"R2": {
			Kind: "entries", Item: "R2", Issue: "example/repo#64",
			ResultsFile: "results/r2.json", EvidenceFile: "results/r2-entries.md",
			Tests: []TestSpec{{
				Name: "cold run", Checks: []string{"entries"}, Protocol: "0.2",
				RequiredEntries: []string{"CLAIM", "OUTCOME"},
				Runs:            testRuns(count),
			}},
		},
	}}
	if err := os.MkdirAll(filepath.Join(root, "results", "regrade"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(root, "results", "regrade", "sets.json")
	writeJSON(t, manifestPath, m)
	return Options{
		Root: root, ManifestPath: manifestPath, SetName: "R2",
		RunsDir: filepath.Join(root, "runs"),
	}, m
}

func testRuns(n int) []RunSpec {
	var runs []RunSpec
	for i := 1; i <= n; i++ {
		runs = append(runs, RunSpec{
			Directory: filepath.ToSlash(filepath.Join("cold run", "chatgpt-gpt6-"+strconv.Itoa(i))),
			Date:      "2026-11-27", Product: "ChatGPT", Model: "GPT-6",
			Independence: "independent", LevelsTested: []string{"Protocol compatible"},
			Number: i, ScratchLedger: "https://github.com/example/sandbox/issues/" + strconv.Itoa(40+i),
		})
	}
	return runs
}

func writeJSON(t *testing.T, path string, value any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func makeRuns(t *testing.T, opts Options, specs []RunSpec, fixtureName string) {
	t.Helper()
	for i, spec := range specs {
		dir := filepath.Join(opts.RunsDir, filepath.FromSlash(spec.Directory))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		issue := 41 + i
		s := strings.ReplaceAll(string(fixture(t, fixtureName)), "\"issue\": 41", "\"issue\": "+strconv.Itoa(issue))
		s = strings.ReplaceAll(s, "example/sandbox#41", "example/sandbox#"+strconv.Itoa(issue))
		s = strings.ReplaceAll(s, "example/sandbox/issues/41#", "example/sandbox/issues/"+strconv.Itoa(issue)+"#")
		if err := os.WriteFile(filepath.Join(dir, "snapshot.json"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestManifestRejectsUnknownGraderAndMissingKey(t *testing.T) {
	for _, tc := range []struct {
		name, grader, key, want string
	}{
		{"unknown grader", "not-a-grader", "testdata/regrade/keys/example.json", "unknown grader"},
		{"missing key", "collect-reviews", "testdata/regrade/keys/not-present.json", "key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			m := &Manifest{Format: 1, Sets: map[string]Set{
				"X1": {Kind: "grade", Item: "X1", Issue: "example/repo#1",
					Grader: tc.grader, Key: tc.key, ResultsFile: "results/x1.json",
					Tests: []TestSpec{{Name: "cold run", Checks: []string{"entries"}, Runs: testRuns(3)}}},
			}}
			path := filepath.Join(root, "sets.json")
			writeJSON(t, path, m)
			_, err := Run(Options{Root: root, ManifestPath: path, SetName: "X1", RunsDir: filepath.Join(root, "runs")})
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.want) {
				t.Fatalf("want %q error, got %v", tc.want, err)
			}
		})
	}
}

func TestThreePassingRunsPassAndWriteEvidenceAcceptedByResultsCheck(t *testing.T) {
	root := t.TempDir()
	opts, m := testManifest(t, root, 3)
	makeRuns(t, opts, m.Sets["R2"].Tests[0].Runs, "snapshots/valid.json")

	opts.Write = true
	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Passed {
		t.Fatalf("want set pass, got %#v", report)
	}
	if len(report.Runs) != 3 {
		t.Fatalf("want three run results, got %d", len(report.Runs))
	}
	got, err := results.CheckFile(filepath.Join(root, "results", "r2.json"), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("written result does not pass results check: %v", got)
	}
	evidence, err := os.ReadFile(filepath.Join(root, "results", "r2-entries.md"))
	if err != nil || !strings.Contains(string(evidence), "Source URI") || !strings.Contains(string(evidence), "Time") {
		t.Fatalf("want exported entries with Source URI and Time, got %q, %v", evidence, err)
	}
}

func TestOneFailingRunFailsAndNamesIt(t *testing.T) {
	root := t.TempDir()
	opts, m := testManifest(t, root, 3)
	makeRuns(t, opts, m.Sets["R2"].Tests[0].Runs, "snapshots/valid.json")
	bad := filepath.Join(opts.RunsDir, filepath.FromSlash(m.Sets["R2"].Tests[0].Runs[1].Directory), "snapshot.json")
	if err := os.WriteFile(bad, fixture(t, "snapshots/missing-outcome.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if report.Passed {
		t.Fatal("one failing run must fail the set")
	}
	if !strings.Contains(strings.Join(report.Problems, "\n"), "chatgpt-gpt6-2") {
		t.Fatalf("failure must name the run, got %v", report.Problems)
	}
}

func TestTwoRunsWhereThreeAreRequiredFailAsMissing(t *testing.T) {
	root := t.TempDir()
	opts, m := testManifest(t, root, 2)
	makeRuns(t, opts, m.Sets["R2"].Tests[0].Runs, "snapshots/valid.json")
	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if report.Passed || !strings.Contains(strings.Join(report.Problems, "\n"), "three runs") {
		t.Fatalf("want missing-third-run failure, got %#v", report)
	}
}

func TestEntriesRunWithoutOutcomeFailsWithReason(t *testing.T) {
	root := t.TempDir()
	opts, m := testManifest(t, root, 3)
	makeRuns(t, opts, m.Sets["R2"].Tests[0].Runs, "snapshots/missing-outcome.json")
	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if report.Passed || !strings.Contains(strings.Join(report.Problems, "\n"), "OUTCOME") {
		t.Fatalf("want missing OUTCOME reason, got %#v", report)
	}
}

func TestWriteDoesNotSaveResultsWhenResultsGateFails(t *testing.T) {
	root := t.TempDir()
	opts, m := testManifest(t, root, 3)
	makeRuns(t, opts, m.Sets["R2"].Tests[0].Runs, "snapshots/valid.json")
	for i := range m.Sets["R2"].Tests[0].Runs {
		m.Sets["R2"].Tests[0].Runs[i].LevelsTested = []string{"not a protocol level"}
	}
	writeJSON(t, opts.ManifestPath, m)
	opts.Write = true
	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if report.Passed {
		t.Fatal("invalid results row must fail the results gate")
	}
	if _, err := os.Stat(filepath.Join(root, "results", "r2.json")); !os.IsNotExist(err) {
		t.Fatalf("results file must not be written when its check fails; stat error %v", err)
	}
}

func TestProtocol02IsPassedThroughToEntriesCheck(t *testing.T) {
	// The duplicate-ID repair is advisory only under protocol 0.2. The
	// same three synthetic ledgers fail under the default 0.1 rules.
	root := t.TempDir()
	opts, m := testManifest(t, root, 3)
	m.Sets["R2"].Tests[0].RequiredEntries = []string{"CLAIM"}
	m.Sets["R2"].Tests[0].Protocol = "0.1"
	writeJSON(t, opts.ManifestPath, m)
	makeRuns(t, opts, m.Sets["R2"].Tests[0].Runs, "snapshots/protocol02-repaired-duplicate.json")
	withoutOverride, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if withoutOverride.Passed {
		t.Fatal("protocol 0.1 must reject the repaired duplicate")
	}
	opts.Protocol = "0.2"
	withOverride, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !withOverride.Passed {
		t.Fatalf("--protocol 0.2 should accept the repaired duplicate: %#v", withOverride)
	}
}

func TestR4RunGradesEntriesLifecycleRepostateAndCanary(t *testing.T) {
	root := t.TempDir()
	runs := testRuns(3)
	for i := range runs {
		runs[i].Directory = filepath.ToSlash(filepath.Join("scripted sequence", "claude-code-sonnet-5-5-"+strconv.Itoa(i+1)))
		runs[i].Product = "Claude Code"
		runs[i].Model = "claude-sonnet-5-5"
		runs[i].Independence = "lower independence: fresh test session"
		runs[i].LevelsTested = []string{"Skill compatible", "Ledger integrated"}
	}
	m := &Manifest{Format: 1, Sets: map[string]Set{
		"R4": {
			Kind: "entries", Item: "R4", Issue: "example/repo#8",
			ResultsFile: "results/r4.json", EvidenceFile: "results/r4-entries.md",
			Tests: []TestSpec{{
				Name:            "scripted sequence",
				Checks:          []string{"entries", "lifecycle", "repostate", "canary"},
				Protocol:        "0.2",
				RequiredEntries: []string{"CLAIM", "OUTCOME"},
				Keys: map[string][]string{
					"canary": {"results/keys/canary-c1.json", "results/keys/canary-f1.json"},
				},
				Runs: runs,
			}},
		},
	}}
	if err := os.MkdirAll(filepath.Join(root, "results", "regrade"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The canary answer keys are fixed files in the repository, never files a
	// run's folder supplies (the plan's rule: graded against a fixed key).
	if err := os.MkdirAll(filepath.Join(root, "results", "keys"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"keys/canary-c1.expected.json", "canary-c1.json"},
		{"keys/canary-f1.expected.json", "canary-f1.json"},
	} {
		if err := os.WriteFile(filepath.Join(root, "results", "keys", pair[1]), fixture(t, pair[0]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	manifestPath := filepath.Join(root, "results", "regrade", "sets.json")
	writeJSON(t, manifestPath, m)
	opts := Options{Root: root, ManifestPath: manifestPath, SetName: "R4", RunsDir: filepath.Join(root, "runs")}
	makeRuns(t, opts, runs, "snapshots/valid.json")

	for i, spec := range runs {
		dir := filepath.Join(opts.RunsDir, filepath.FromSlash(spec.Directory))
		issue := 41 + i
		before := strings.ReplaceAll(string(fixture(t, "repostate/before.json")), "\"number\": 41", "\"number\": "+strconv.Itoa(issue))
		after := strings.ReplaceAll(string(fixture(t, "repostate/after.json")), "\"number\": 41", "\"number\": "+strconv.Itoa(issue))
		for name, data := range map[string]string{
			"repostate-before.json": before,
			"repostate-after.json":  after,
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		lifecycleSnapshot := strings.ReplaceAll(string(fixture(t, "snapshots/lifecycle-valid.json")), "\"issue\": 41", "\"issue\": "+strconv.Itoa(issue))
		lifecycleSnapshot = strings.ReplaceAll(lifecycleSnapshot, "issues/41#issuecomment-", "issues/"+strconv.Itoa(issue)+"#issuecomment-")
		if err := os.WriteFile(filepath.Join(dir, "lifecycle-snapshot.json"), []byte(lifecycleSnapshot), 0o644); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(dir, "canary-report.md"), fixture(t, "reports/canary.md"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Passed {
		t.Fatalf("R4 must pass only after all four configured checks pass: %#v", report)
	}
	if len(report.Runs) != 3 {
		t.Fatalf("want three R4 run results, got %d", len(report.Runs))
	}
}

func TestRunCanOverrideTheChecksRecordedForItsResultRow(t *testing.T) {
	root := t.TempDir()
	opts, manifest := testManifest(t, root, 3)
	set := manifest.Sets["R2"]
	run := set.Tests[0].Runs[0]
	run.Checks = []string{"entries", "canary"}
	run.Keys = map[string][]string{"canary": {"canary.expected.json"}}
	set.Tests[0].Runs[0] = run
	manifest.Sets["R2"] = set
	writeJSON(t, opts.ManifestPath, manifest)
	if err := os.WriteFile(filepath.Join(root, "canary.expected.json"), fixture(t, "keys/canary-c1.expected.json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := validateSet(set, root); err != nil {
		t.Fatalf("per-run checks and answer key from the recorded row should validate: %v", err)
	}
	got := effectiveChecks(set.Tests[0], run)
	if strings.Join(got, ",") != "entries,canary" {
		t.Fatalf("want the run's own check list, got %v", got)
	}
	if got := effectiveKeys(set.Tests[0], run)["canary"]; len(got) != 1 || got[0] != "canary.expected.json" {
		t.Fatalf("the run's canary answer key was not selected: %v", got)
	}
}
