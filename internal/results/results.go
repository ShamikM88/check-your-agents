// Package results checks the results file shared by the agent-run items
// (#6 and #8): format 1, one row per graded run, pass or fail. Issue #9
// builds its compatibility table from these files, so every row must be
// complete, and failed runs stay in the file with a note.
package results

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Levels are the PRD's four tool-support level names, verbatim.
var Levels = []string{"Protocol compatible", "Skill compatible", "Repository integrated", "Ledger integrated"}

// Tests are the agent-run tests a row may record: the cold runs and two
// scripted cases of the paste-in block (#6), and the scripted sequence of the
// agent-ledger skill (#8).
var Tests = []string{"cold run", "mixed evidence", "overlapping scope", "scripted sequence"}

// lowerPrefix starts every lower-independence label; a reason must follow.
const lowerPrefix = "lower independence: "

// Checks are the cya-check subcommands a run may be graded by.
var Checks = []string{"entries", "lifecycle", "canary", "repostate"}

var (
	issueRe   = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[1-9][0-9]*$`)
	entryIDRe = regexp.MustCompile(`^[A-Z]{2}-[0-9]{8}T[0-9]{6}Z$`)
	ledgerRe  = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/issues/[1-9][0-9]*$`)
)

// File is the results file, format 1.
type File struct {
	Format int    `json:"format"`
	Item   string `json:"item"`
	Issue  string `json:"issue"`
	Runs   []Run  `json:"runs"`
}

// Run is one graded run.
type Run struct {
	Test          string   `json:"test"`
	Date          string   `json:"date"`
	Product       string   `json:"product"`
	Model         string   `json:"model"`
	Version       *string  `json:"version,omitempty"`
	Independence  string   `json:"independence"`
	LevelsTested  []string `json:"levels_tested"`
	Run           int      `json:"run"`
	Grade         string   `json:"grade"`
	Note          string   `json:"note,omitempty"`
	Checks        []string `json:"checks"`
	ScratchLedger string   `json:"scratch_ledger"`
	EntryIDs      []string `json:"entry_ids"`
	Evidence      []string `json:"evidence"`
}

// CheckFile reads a results file and checks it. Evidence paths are resolved
// against root, the repository root.
func CheckFile(path, root string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Check(b, root), nil
}

// Check returns every problem in a results file, sorted. An empty result
// means the file is valid.
func Check(data []byte, root string) []string {
	var f File
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return []string{fmt.Sprintf("not a valid results file: %v", err)}
	}
	// Nothing but whitespace may follow the one JSON value.
	if _, err := dec.Token(); err != io.EOF {
		return []string{"not a valid results file: unexpected data after the JSON value"}
	}
	var p []string
	add := func(format string, a ...any) { p = append(p, fmt.Sprintf(format, a...)) }

	if f.Format != 1 {
		add("format is %d, want 1", f.Format)
	}
	if strings.TrimSpace(f.Item) == "" {
		add("item is empty")
	}
	if !issueRe.MatchString(f.Issue) {
		add("issue %q is not owner/repo#N", f.Issue)
	}
	if len(f.Runs) == 0 {
		add("no runs recorded")
	}

	type key struct{ test, product, model string }
	seen := map[key][]int{}
	for i, r := range f.Runs {
		at := func(format string, a ...any) { add("run row %d: %s", i+1, fmt.Sprintf(format, a...)) }
		for name, v := range map[string]string{"test": r.Test, "product": r.Product, "model": r.Model, "independence": r.Independence} {
			if strings.TrimSpace(v) == "" {
				at("%s is missing or empty", name)
			}
		}
		if r.Test != "" && !contains(Tests, r.Test) {
			at("test %q is not one of %s", r.Test, strings.Join(Tests, ", "))
		}
		if r.Independence != "" && r.Independence != "independent" &&
			!(strings.HasPrefix(r.Independence, lowerPrefix) && strings.TrimSpace(r.Independence[len(lowerPrefix):]) != "") {
			at("independence %q is neither \"independent\" nor \"lower independence: <reason>\"", r.Independence)
		}
		if _, err := time.Parse("2006-01-02", r.Date); err != nil {
			at("date %q is not a valid YYYY-MM-DD date", r.Date)
		}
		if r.Version != nil && strings.TrimSpace(*r.Version) == "" {
			at("version is present but empty; leave it out when the product shows none")
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Product)), "claude") &&
			!strings.HasPrefix(r.Independence, lowerPrefix) {
			at("a Claude run must be labelled lower independence, got %q", r.Independence)
		}
		if len(r.LevelsTested) == 0 {
			at("no level tested")
		}
		for _, l := range r.LevelsTested {
			if !contains(Levels, l) {
				at("level %q is not one of %s", l, strings.Join(Levels, ", "))
			}
		}
		if r.Run < 1 {
			at("run number %d must be 1 or more", r.Run)
		}
		switch r.Grade {
		case "pass":
		case "fail":
			if strings.TrimSpace(r.Note) == "" {
				at("a failed run needs a note saying why")
			}
		default:
			at("grade %q is neither pass nor fail", r.Grade)
		}
		if len(r.Checks) == 0 {
			at("no check recorded")
		}
		for _, c := range r.Checks {
			if !contains(Checks, c) {
				at("check %q is not one of %s", c, strings.Join(Checks, ", "))
			}
		}
		if !ledgerRe.MatchString(r.ScratchLedger) {
			at("scratch_ledger %q is not a GitHub issue URL", r.ScratchLedger)
		}
		// A pass needs its entries. A failed run may have produced none
		// (prose, or nothing at all); it is still recorded, with its
		// evidence and note, never left out or given made-up IDs (PX49-6).
		if len(r.EntryIDs) == 0 && r.Grade == "pass" {
			at("no entry IDs recorded")
		}
		for _, id := range r.EntryIDs {
			if !entryIDRe.MatchString(id) {
				at("entry ID %q is not XX-YYYYMMDDTHHMMSSZ", id)
			}
		}
		if len(r.Evidence) == 0 {
			at("no evidence recorded")
		}
		for _, e := range r.Evidence {
			if msg := checkEvidence(e, root); msg != "" {
				at("evidence %q %s", e, msg)
			}
		}
		k := key{r.Test, r.Product, r.Model}
		seen[k] = append(seen[k], r.Run)
	}

	// Run numbers for each test, product and model start at 1 and have no
	// gaps or repeats, so a run dropped from the middle shows. A dropped last
	// run does not: how many runs each group needs is set by the run sheet.
	for k, nums := range seen {
		sort.Ints(nums)
		for i, n := range nums {
			if n != i+1 {
				add("%s, %s %s: expected run %d, found run %d (runs must be numbered 1, 2, 3 ... with none missing or repeated)",
					k.test, k.product, k.model, i+1, n)
				break
			}
		}
	}
	sort.Strings(p)
	return p
}

// checkEvidence returns "" when e is a repository-relative path to a file
// that exists under root (an optional #anchor is ignored).
func checkEvidence(e, root string) string {
	path := e
	if i := strings.Index(path, "#"); i >= 0 {
		path = path[:i]
	}
	if path == "" || strings.Contains(path, "://") || filepath.IsAbs(path) || strings.HasPrefix(path, "/") {
		return "is not a path inside the repository"
	}
	clean := filepath.Clean(filepath.FromSlash(path))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "escapes the repository"
	}
	full := filepath.Join(root, clean)
	if fi, err := os.Stat(full); err != nil || fi.IsDir() {
		return "does not name a file in the repository"
	}
	if !inside(root, full) {
		return "resolves, through a symlink, to a file outside the repository"
	}
	return ""
}

// inside reports whether path, with every symlink resolved, lies under root,
// also resolved.
func inside(root, path string) bool {
	rootCanon, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	canon, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootCanon, canon)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
