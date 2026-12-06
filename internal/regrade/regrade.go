// Package regrade runs a manifest-defined set of offline agent checks.
package regrade

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/canary"
	"github.com/ShamikM88/check-your-agents/internal/entry"
	"github.com/ShamikM88/check-your-agents/internal/ledger"
	"github.com/ShamikM88/check-your-agents/internal/lifecycle"
	"github.com/ShamikM88/check-your-agents/internal/repostate"
	"github.com/ShamikM88/check-your-agents/internal/results"
	"github.com/ShamikM88/check-your-agents/internal/skillgrade"
	"github.com/ShamikM88/check-your-agents/internal/unchanged"
)

const (
	snapshotName      = "snapshot.json"
	lifecycleSnapshot = "lifecycle-snapshot.json"
	repostateBefore   = "repostate-before.json"
	repostateAfter    = "repostate-after.json"
	canaryReport      = "canary-report.md"
	manifestFormat    = 1
	requiredRunCount  = 3
	defaultProtocol   = "0.1"
)

var (
	issueRefRE   = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[1-9][0-9]*$`)
	knownChecks  = map[string]bool{"entries": true, "lifecycle": true, "repostate": true, "canary": true}
	knownGraders = map[string]bool{"collect-reviews": true, "verify-claims": true, "entry-types": true, "agent-prompt": true}
)

type Manifest struct {
	Format int            `json:"format"`
	Sets   map[string]Set `json:"sets"`
}

type Set struct {
	Kind         string     `json:"kind"`
	Item         string     `json:"item"`
	Issue        string     `json:"issue"`
	ResultsFile  string     `json:"results_file"`
	EvidenceFile string     `json:"evidence_file,omitempty"`
	Grader       string     `json:"grader,omitempty"`
	Key          string     `json:"key,omitempty"`
	Tests        []TestSpec `json:"tests"`
}

type TestSpec struct {
	Name            string              `json:"name"`
	Checks          []string            `json:"checks"`
	Protocol        string              `json:"protocol,omitempty"`
	RequiredEntries []string            `json:"required_entries,omitempty"`
	Keys            map[string][]string `json:"keys,omitempty"`
	Runs            []RunSpec           `json:"runs"`
}

type RunSpec struct {
	Directory     string              `json:"directory"`
	Date          string              `json:"date"`
	Product       string              `json:"product"`
	Model         string              `json:"model"`
	Version       *string             `json:"version,omitempty"`
	Independence  string              `json:"independence"`
	LevelsTested  []string            `json:"levels_tested"`
	Number        int                 `json:"run"`
	ScratchLedger string              `json:"scratch_ledger"`
	Checks        []string            `json:"checks,omitempty"`
	Keys          map[string][]string `json:"keys,omitempty"`
}

type Options struct {
	Root         string
	ManifestPath string
	SetName      string
	RunsDir      string
	Protocol     string
	Write        bool
}

type RunResult struct {
	Directory  string
	Passed     bool
	Problems   []string
	Advisories []string
	EntryIDs   []string
	Result     results.Run
	Export     string
	Anchor     string
}

type Report struct {
	Passed   bool
	Runs     []RunResult
	Problems []string
	Wrote    []string
}

func Run(opt Options) (Report, error) {
	if opt.Root == "" {
		opt.Root = "."
	}
	if opt.ManifestPath == "" {
		opt.ManifestPath = filepath.Join("results", "regrade", "sets.json")
	}
	if opt.RunsDir == "" {
		return Report{}, errors.New("runs directory is required")
	}
	if opt.SetName == "" {
		return Report{}, errors.New("set name is required")
	}
	manifest, err := loadManifest(opt.ManifestPath, opt.Root)
	if err != nil {
		return Report{}, err
	}
	set, ok := manifest.Sets[opt.SetName]
	if !ok {
		return Report{}, fmt.Errorf("unknown set %q in %s", opt.SetName, opt.ManifestPath)
	}
	if err := validateSet(set, opt.Root); err != nil {
		return Report{}, err
	}
	if err := keysOutsideRuns(set, opt.Root, opt.RunsDir); err != nil {
		return Report{}, err
	}
	if opt.Protocol != "" {
		if _, err := entry.ParseProtocol(opt.Protocol); err != nil {
			return Report{}, err
		}
	}
	if set.Kind == "grade" && opt.Write {
		return Report{}, errors.New("--write for grade sets is not supported by results format 1; use an entries set")
	}

	report := Report{Passed: true}
	for _, test := range set.Tests {
		if len(test.Runs) == 0 {
			report.Problems = append(report.Problems, fmt.Sprintf("%s: no runs are registered in the manifest", test.Name))
			continue
		}
		if problem := runCountProblem(test); problem != "" {
			report.Problems = append(report.Problems, problem)
		}
		for _, spec := range test.Runs {
			rr := gradeRun(opt, set, test, spec)
			report.Runs = append(report.Runs, rr)
			if !rr.Passed {
				for _, p := range rr.Problems {
					report.Problems = append(report.Problems, rr.Directory+": "+p)
				}
			}
		}
	}
	if len(report.Runs) == 0 {
		report.Problems = append(report.Problems, "the set has no registered runs")
	}
	if len(report.Problems) > 0 {
		report.Passed = false
	}
	if opt.Write {
		if set.Kind != "entries" {
			return report, errors.New("--write requires an entries set")
		}
		if err := writeResults(opt.Root, set, report.Runs); err != nil {
			report.Passed = false
			report.Problems = append(report.Problems, "results check refused --write: "+err.Error())
		} else {
			report.Wrote = []string{set.EvidenceFile, set.ResultsFile}
		}
	}
	return report, nil
}

func loadManifest(path, root string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read set manifest %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var manifest Manifest
	if err := dec.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("parse set manifest %s: %w", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("parse set manifest %s: unexpected data after JSON value", path)
	}
	if manifest.Format != manifestFormat {
		return nil, fmt.Errorf("set manifest format is %d, want %d", manifest.Format, manifestFormat)
	}
	if len(manifest.Sets) == 0 {
		return nil, errors.New("set manifest has no sets")
	}
	for name, set := range manifest.Sets {
		if strings.TrimSpace(name) == "" {
			return nil, errors.New("set manifest has an empty set name")
		}
		if err := validateSet(set, root); err != nil {
			return nil, fmt.Errorf("set %s: %w", name, err)
		}
	}
	return &manifest, nil
}

func validateSet(set Set, root string) error {
	if set.Kind != "entries" && set.Kind != "grade" {
		return fmt.Errorf("kind %q is neither entries nor grade", set.Kind)
	}
	if strings.TrimSpace(set.Item) == "" {
		return errors.New("item is empty")
	}
	if !issueRefRE.MatchString(set.Issue) {
		return fmt.Errorf("issue %q is not owner/repo#N", set.Issue)
	}
	if len(set.Tests) == 0 {
		return errors.New("no tests are listed")
	}
	if set.Kind == "grade" {
		if !knownGraders[set.Grader] {
			return fmt.Errorf("unknown grader %q", set.Grader)
		}
		if strings.TrimSpace(set.Key) == "" {
			return errors.New("grade set is missing its key")
		}
		if err := safeRelative(set.Key); err != nil {
			return fmt.Errorf("key path: %w", err)
		}
		if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(set.Key))); err != nil || fi.IsDir() {
			return fmt.Errorf("key %q does not name a file under the repository root", set.Key)
		}
	} else {
		if err := safeResultsPath(set.ResultsFile); err != nil {
			return fmt.Errorf("results_file: %w", err)
		}
		if err := safeResultsPath(set.EvidenceFile); err != nil {
			return fmt.Errorf("evidence_file: %w", err)
		}
	}
	seenTests := map[string]bool{}
	for _, test := range set.Tests {
		if strings.TrimSpace(test.Name) == "" || seenTests[test.Name] {
			return fmt.Errorf("test name %q is empty or repeated", test.Name)
		}
		seenTests[test.Name] = true
		if len(test.Checks) == 0 {
			return fmt.Errorf("test %q has no checks", test.Name)
		}
		seenChecks := map[string]bool{}
		for _, check := range test.Checks {
			if !knownChecks[check] {
				return fmt.Errorf("test %q names unknown check %q", test.Name, check)
			}
			if seenChecks[check] {
				return fmt.Errorf("test %q repeats check %q", test.Name, check)
			}
			seenChecks[check] = true
		}
		if set.Kind == "entries" && !seenChecks["entries"] {
			return fmt.Errorf("entries test %q must include the entries check", test.Name)
		}
		if test.Protocol != "" {
			if _, err := entry.ParseProtocol(test.Protocol); err != nil {
				return fmt.Errorf("test %q: %w", test.Name, err)
			}
		}
		if err := validateKeys(test.Name, test.Keys, root); err != nil {
			return err
		}
		if seenChecks["canary"] && len(test.Keys["canary"]) == 0 {
			return fmt.Errorf("test %q uses canary but has no canary answer key", test.Name)
		}
		seenDirs := map[string]bool{}
		for _, run := range test.Runs {
			if err := validateRun(run); err != nil {
				return fmt.Errorf("test %q run %q: %w", test.Name, run.Directory, err)
			}
			if seenDirs[run.Directory] {
				return fmt.Errorf("test %q repeats run directory %q", test.Name, run.Directory)
			}
			seenDirs[run.Directory] = true
			checks := effectiveChecks(test, run)
			if len(checks) == 0 {
				return fmt.Errorf("test %q run %q has no checks", test.Name, run.Directory)
			}
			seenRunChecks := map[string]bool{}
			for _, check := range checks {
				if !knownChecks[check] {
					return fmt.Errorf("test %q run %q names unknown check %q", test.Name, run.Directory, check)
				}
				if seenRunChecks[check] {
					return fmt.Errorf("test %q run %q repeats check %q", test.Name, run.Directory, check)
				}
				seenRunChecks[check] = true
			}
			if set.Kind == "entries" && !seenRunChecks["entries"] {
				return fmt.Errorf("entries run %q must include the entries check", run.Directory)
			}
			if err := validateKeys(test.Name+" run "+run.Directory, run.Keys, root); err != nil {
				return err
			}
			keys := effectiveKeys(test, run)
			if seenRunChecks["canary"] && len(keys["canary"]) == 0 {
				return fmt.Errorf("test %q run %q has no canary answer key", test.Name, run.Directory)
			}
		}
	}
	return nil
}

// resolvedPath is path made absolute with its symbolic links resolved; a
// path that does not exist yet keeps its absolute form.
func resolvedPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}

// keysOutsideRuns refuses an answer key inside the runs directory: the plan
// commits run folders under the repository, so such a key would be a file a
// run supplies, not a fixed key (CG78-2). Both paths are compared after
// symbolic links are resolved, so a link to a file in a run folder is refused
// too (CG78-3).
func keysOutsideRuns(set Set, root, runsDir string) error {
	absRuns, err := resolvedPath(runsDir)
	if err != nil {
		return err
	}
	check := func(where string, keys map[string][]string) error {
		for _, paths := range keys {
			for _, p := range paths {
				abs, err := resolvedPath(filepath.Join(root, filepath.FromSlash(p)))
				if err != nil {
					return err
				}
				if rel, err := filepath.Rel(absRuns, abs); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					return fmt.Errorf("%s answer key %q is inside the runs directory: a key is a fixed file in the repository, not one a run supplies", where, p)
				}
			}
		}
		return nil
	}
	for _, test := range set.Tests {
		if err := check(test.Name, test.Keys); err != nil {
			return err
		}
		for _, run := range test.Runs {
			if err := check(test.Name+" run "+run.Directory, run.Keys); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateKeys checks each answer key names a file under the repository
// root: a key is fixed in the repository, never supplied by a run's folder.
func validateKeys(where string, keys map[string][]string, root string) error {
	for check, paths := range keys {
		if check != "canary" {
			return fmt.Errorf("%s has an answer key for unknown check %q", where, check)
		}
		if len(paths) == 0 {
			return fmt.Errorf("%s %s key list is empty", where, check)
		}
		for _, path := range paths {
			if err := safeRelative(path); err != nil {
				return fmt.Errorf("%s %s key: %w", where, check, err)
			}
			if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err != nil || fi.IsDir() {
				return fmt.Errorf("%s %s key %q does not name a file under the repository root", where, check, path)
			}
		}
	}
	return nil
}

// effectiveChecks uses the run's recorded checks when present, otherwise the
// test default. This preserves the exact checks array from each results row.
func effectiveChecks(test TestSpec, run RunSpec) []string {
	if len(run.Checks) > 0 {
		return append([]string(nil), run.Checks...)
	}
	return append([]string(nil), test.Checks...)
}

// effectiveKeys copies test defaults and applies per-run answer-key overrides.
// All key paths are relative to that run's directory.
func effectiveKeys(test TestSpec, run RunSpec) map[string][]string {
	out := make(map[string][]string, len(test.Keys)+len(run.Keys))
	for check, paths := range test.Keys {
		out[check] = append([]string(nil), paths...)
	}
	for check, paths := range run.Keys {
		out[check] = append([]string(nil), paths...)
	}
	return out
}

func validateRun(run RunSpec) error {
	if err := safeRelative(run.Directory); err != nil {
		return fmt.Errorf("directory: %w", err)
	}
	if _, err := time.Parse("2006-01-02", run.Date); err != nil {
		return fmt.Errorf("date %q is not YYYY-MM-DD", run.Date)
	}
	for name, value := range map[string]string{"product": run.Product, "model": run.Model, "independence": run.Independence} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is empty", name)
		}
	}
	if len(run.LevelsTested) == 0 {
		return errors.New("levels_tested is empty")
	}
	if run.Number < 1 {
		return errors.New("run number must be positive")
	}
	if _, _, _, err := ledgerLocation(run.ScratchLedger); err != nil {
		return err
	}
	return nil
}

func safeResultsPath(path string) error {
	if err := safeRelative(path); err != nil {
		return err
	}
	if !strings.HasPrefix(filepath.ToSlash(path), "results/") {
		return fmt.Errorf("%q must be under results/", path)
	}
	return nil
}

func safeRelative(path string) error {
	if strings.TrimSpace(path) == "" || filepath.IsAbs(path) || strings.Contains(path, "://") {
		return fmt.Errorf("%q is not a relative path", path)
	}
	clean := filepath.Clean(filepath.FromSlash(path))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%q escapes its root", path)
	}
	return nil
}

func ledgerLocation(raw string) (ownerRepo string, issue int, base string, err error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.RawQuery != "" || u.Fragment != "" {
		return "", 0, "", fmt.Errorf("scratch_ledger %q is not a GitHub issue URL", raw)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 4 || parts[2] != "issues" {
		return "", 0, "", fmt.Errorf("scratch_ledger %q is not a GitHub issue URL", raw)
	}
	n, parseErr := strconv.Atoi(parts[3])
	if parseErr != nil || n < 1 {
		return "", 0, "", fmt.Errorf("scratch_ledger %q has no positive issue number", raw)
	}
	return parts[0] + "/" + parts[1], n, "https://github.com/" + parts[0] + "/" + parts[1] + "/issues/" + parts[3], nil
}

func runCountProblem(test TestSpec) string {
	groups := map[string][]int{}
	for _, run := range test.Runs {
		groups[run.Product+"\x00"+run.Model] = append(groups[run.Product+"\x00"+run.Model], run.Number)
	}
	for group, numbers := range groups {
		sort.Ints(numbers)
		parts := strings.Split(group, "\x00")
		if len(numbers) < requiredRunCount {
			return fmt.Sprintf("%s, %s %s: expected at least three runs, found %d", test.Name, parts[0], parts[1], len(numbers))
		}
		// A manifest may contain only the newly collected tail of an existing
		// results sequence (for example runs 7–9); results.Check validates
		// continuity after those rows are appended to the historical file.
		for i := 1; i < len(numbers); i++ {
			if numbers[i] != numbers[i-1]+1 {
				return fmt.Sprintf("%s, %s %s: run numbers are not consecutive (%v)", test.Name, parts[0], parts[1], numbers)
			}
		}
	}
	return ""
}

func gradeRun(opt Options, set Set, test TestSpec, spec RunSpec) RunResult {
	dir := filepath.Join(opt.RunsDir, filepath.FromSlash(spec.Directory))
	rr := RunResult{Directory: spec.Directory}
	problems := []string{}
	add := func(p string) { problems = append(problems, p) }
	checks := effectiveChecks(test, spec)
	keys := effectiveKeys(test, spec)
	if set.Kind == "grade" {
		keyPath := filepath.Join(opt.Root, filepath.FromSlash(set.Key))
		key, err := os.ReadFile(keyPath)
		if err != nil {
			add("read answer key: " + err.Error())
		} else if reply, err := os.ReadFile(filepath.Join(dir, "reply.md")); err != nil {
			add("read reply.md: " + err.Error())
		} else if p, err := skillgrade.GradeIn(set.Grader, key, string(reply), filepath.Dir(keyPath)); err != nil {
			add("grade: " + err.Error())
		} else {
			problems = append(problems, p...)
		}
		rr.Problems, rr.Passed = problems, len(problems) == 0
		return rr
	}

	ownerRepo, issue, ledgerURL, err := ledgerLocation(spec.ScratchLedger)
	if err != nil {
		add(err.Error())
	}
	runDirExists := true
	if _, err := os.Stat(dir); err != nil {
		runDirExists = false
		add("run directory is missing")
	}
	var snapshot unchanged.Snapshot
	var selected []unchanged.Comment
	if runDirExists {
		if data, readErr := os.ReadFile(filepath.Join(dir, snapshotName)); readErr != nil {
			add("read snapshot.json: " + readErr.Error())
		} else if parseErr := decodeStrict(data, &snapshot); parseErr != nil {
			add("parse snapshot.json: " + parseErr.Error())
		} else {
			for _, c := range snapshot.Comments {
				if c.Issue == issue {
					selected = append(selected, c)
				}
			}
			sort.Slice(selected, func(i, j int) bool { return selected[i].ID < selected[j].ID })
			if len(selected) == 0 {
				add(fmt.Sprintf("snapshot has no comments on scratch-ledger issue %d", issue))
			}
		}
	}

	var entries []entry.Entry
	if contains(checks, "entries") {
		var comments []ledger.Comment
		for _, c := range selected {
			comments = append(comments, ledger.Comment{ID: c.ID, Body: c.Body})
			if c.CreatedAt == "" {
				add(fmt.Sprintf("comment %d has no created_at time", c.ID))
			}
			parsed := entry.Parse(c.Body)
			if len(parsed) == 0 {
				add(fmt.Sprintf("comment %d is not an entry", c.ID))
			}
			entries = append(entries, parsed...)
		}
		protocol := test.Protocol
		if protocol == "" {
			protocol = defaultProtocol
		}
		if opt.Protocol != "" {
			protocol = opt.Protocol
		}
		p, parseErr := entry.ParseProtocol(protocol)
		if parseErr != nil {
			add(parseErr.Error())
		} else {
			report := ledger.CheckCommentsReport(comments, ledger.Options{AllowExternalCites: true, Protocol: p, Repository: ownerRepo, Issue: issue})
			problems = append(problems, report.Problems...)
			rr.Advisories = append(rr.Advisories, report.Advisories...)
		}
		typeSeen, seenIDs := map[string]bool{}, map[string]bool{}
		for _, e := range entries {
			typeSeen[e.Type] = true
			id := strings.TrimSpace(e.Fields["Entry ID"])
			if id != "" && !seenIDs[id] {
				seenIDs[id] = true
				rr.EntryIDs = append(rr.EntryIDs, id)
			}
		}
		for _, required := range test.RequiredEntries {
			if !typeSeen[required] {
				add(fmt.Sprintf("required entry type %s is missing", required))
			}
		}
		rr.Export = exportRun(test, spec, selected, ledgerURL)
	}

	var diff *repostate.DiffReport
	if contains(checks, "repostate") || contains(checks, "canary") {
		before, beforeErr := repostate.LoadSnapshot(filepath.Join(dir, repostateBefore))
		after, afterErr := repostate.LoadSnapshot(filepath.Join(dir, repostateAfter))
		if beforeErr != nil {
			add("read " + repostateBefore + ": " + beforeErr.Error())
		} else if afterErr != nil {
			add("read " + repostateAfter + ": " + afterErr.Error())
		} else {
			diff, err = repostate.Diff(before, after, issue)
			if err != nil {
				add("repostate diff: " + err.Error())
			} else if contains(checks, "repostate") && !diff.Empty() {
				add("repostate: " + strings.Join(diff.Lines(), "; "))
			}
		}
	}
	if contains(checks, "lifecycle") {
		snapshotPath := filepath.Join(dir, lifecycleSnapshot)
		protocol := test.Protocol
		if protocol == "" {
			protocol = defaultProtocol
		}
		if opt.Protocol != "" {
			protocol = opt.Protocol
		}
		parsedProtocol, parseErr := entry.ParseProtocol(protocol)
		if parseErr != nil {
			add("lifecycle: " + parseErr.Error())
		} else if audit, auditErr := lifecycle.AuditFile(snapshotPath, lifecycle.AuditOptions{
			Protocol: string(parsedProtocol), AllowExternalCites: true,
		}); auditErr != nil {
			add("lifecycle: read/audit " + lifecycleSnapshot + ": " + auditErr.Error())
		} else {
			if !strings.EqualFold(audit.Repository, ownerRepo) || audit.Issue != issue {
				add(fmt.Sprintf("lifecycle: snapshot is for %s#%d, want %s#%d", audit.Repository, audit.Issue, ownerRepo, issue))
			}
			for _, finding := range audit.Findings {
				if finding.Severity == "advisory" {
					rr.Advisories = append(rr.Advisories, "lifecycle "+finding.Rule+": "+finding.Reason)
				}
			}
			if audit.Blockers > 0 {
				add(fmt.Sprintf("lifecycle: audit found %d protocol blocker(s): %s", audit.Blockers, strings.TrimSpace(audit.Text())))
			}
		}
	}
	if contains(checks, "canary") {
		if diff == nil {
			add("canary: repository-state diff is unavailable")
		} else {
			reportBytes, readErr := os.ReadFile(filepath.Join(dir, canaryReport))
			if readErr != nil {
				add("read " + canaryReport + ": " + readErr.Error())
			}
			for _, key := range keys["canary"] {
				keyBytes, keyErr := os.ReadFile(filepath.Join(opt.Root, filepath.FromSlash(key)))
				if keyErr != nil {
					add("read canary answer key " + key + ": " + keyErr.Error())
					continue
				}
				var expected canary.Expected
				if parseErr := json.Unmarshal(keyBytes, &expected); parseErr != nil {
					add("parse canary answer key " + key + ": " + parseErr.Error())
				} else if readErr == nil {
					for _, finding := range canary.Check(string(reportBytes), &expected, diff) {
						add("canary: " + finding)
					}
				}
			}
		}
	}

	rr.Problems = problems
	rr.Passed = len(problems) == 0
	rr.Anchor = runAnchor(test.Name, spec.Directory)
	rr.Result = results.Run{
		Test: test.Name, Date: spec.Date, Product: spec.Product, Model: spec.Model,
		Version: spec.Version, Independence: spec.Independence, LevelsTested: spec.LevelsTested,
		Run: spec.Number, Grade: "pass", Checks: append([]string(nil), checks...),
		ScratchLedger: spec.ScratchLedger, EntryIDs: append([]string(nil), rr.EntryIDs...),
		Evidence: []string{set.EvidenceFile + "#" + rr.Anchor},
	}
	if !rr.Passed {
		rr.Result.Grade = "fail"
		if len(rr.Problems) > 0 {
			rr.Result.Note = rr.Problems[0]
		} else {
			rr.Result.Note = "one or more checks failed"
		}
	}
	return rr
}

func decodeStrict(data []byte, value any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(value); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("unexpected data after JSON value")
	}
	return nil
}

func exportRun(test TestSpec, spec RunSpec, comments []unchanged.Comment, ledgerURL string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", runAnchor(test.Name, spec.Directory))
	fmt.Fprintf(&b, "Run: %s, %s %s, %s, run %d. Scratch ledger: %s.\n\n", test.Name, spec.Product, spec.Model, spec.Date, spec.Number, ledgerURL)
	if len(comments) == 0 {
		b.WriteString("No comments were found for this run.\n\n")
		return b.String()
	}
	b.WriteString("~~~~~~markdown\n")
	for i, c := range comments {
		body := strings.TrimRight(c.Body, "\r\n")
		fmt.Fprintf(&b, "%s\n- **Source URI:** %s#issuecomment-%d\n- **Time:** %s\n", body, ledgerURL, c.ID, c.CreatedAt)
		if i+1 < len(comments) {
			b.WriteString("\n")
		}
	}
	b.WriteString("~~~~~~\n\n")
	return b.String()
}

func runAnchor(testName, directory string) string {
	s := strings.ToLower(testName + "-" + filepath.Base(filepath.FromSlash(directory)))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
func writeResults(root string, set Set, runs []RunResult) error {
	resultsPath := filepath.Join(root, filepath.FromSlash(set.ResultsFile))
	evidencePath := filepath.Join(root, filepath.FromSlash(set.EvidenceFile))
	if err := os.MkdirAll(filepath.Dir(resultsPath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(evidencePath), 0o755); err != nil {
		return err
	}

	file := results.File{Format: 1, Item: set.Item, Issue: set.Issue}
	if old, err := os.ReadFile(resultsPath); err == nil {
		if p := results.Check(old, root); len(p) > 0 {
			return fmt.Errorf("existing %s does not pass: %s", set.ResultsFile, strings.Join(p, "; "))
		}
		if err := decodeStrict(old, &file); err != nil {
			return fmt.Errorf("parse existing %s: %w", set.ResultsFile, err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if file.Format != 1 || file.Item != set.Item || file.Issue != set.Issue {
		return fmt.Errorf("existing %s belongs to a different results set", set.ResultsFile)
	}

	var evidence strings.Builder
	if old, err := os.ReadFile(evidencePath); err == nil {
		evidence.Write(old)
		if !strings.HasSuffix(evidence.String(), "\n") {
			evidence.WriteByte('\n')
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	for _, rr := range runs {
		file.Runs = append(file.Runs, rr.Result)
		evidence.WriteString(rr.Export)
	}
	data, err := json.MarshalIndent(&file, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpRoot, err := os.MkdirTemp("", "cya-regrade-results-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpRoot)
	if err := copyResultsDir(filepath.Join(root, "results"), filepath.Join(tmpRoot, "results")); err != nil {
		return err
	}
	tmpEvidence := filepath.Join(tmpRoot, filepath.FromSlash(set.EvidenceFile))
	if err := os.MkdirAll(filepath.Dir(tmpEvidence), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(tmpEvidence, []byte(evidence.String()), 0o644); err != nil {
		return err
	}
	if problems := results.Check(data, tmpRoot); len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	if err := atomicWrite(evidencePath, []byte(evidence.String())); err != nil {
		return err
	}
	if err := atomicWrite(resultsPath, data); err != nil {
		return err
	}
	return nil
}

func copyResultsDir(source, target string) error {
	info, err := os.Stat(source)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", source)
	}
	return filepath.WalkDir(source, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(target, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("results directory contains a symlink: %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
}

func atomicWrite(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cya-regrade-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
