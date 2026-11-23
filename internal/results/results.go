// Package results checks the results file shared by the agent-run items
// (#6 and #8): format 1, one row per graded run, pass or fail. Issue #9
// builds its compatibility table from these files, so every row must be
// complete, and failed runs stay in the file with a note.
package results

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/ShamikM88/check-your-agents/internal/entry"
	"github.com/ShamikM88/check-your-agents/internal/links"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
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
		if r.Model != "" && !strings.HasPrefix(r.Independence, lowerPrefix) {
			switch {
			case modelNotShown(r.Model):
				at("%s, got %q for model %q", modelNotShownProblem, r.Independence, r.Model)
			case claudeFamily(r.Model):
				at("%s, got %q for model %q", claudeModelProblem, r.Independence, r.Model)
			}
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
		evidenceOK := true
		for _, e := range r.Evidence {
			if msg := checkEvidence(e, root); msg != "" {
				at("evidence %q %s", e, msg)
				evidenceOK = false
			}
		}
		// A grade is typed into the file, so nothing used to tie a pass
		// to what the run produced. Every run graded pass must have
		// evidence that passes the entries check now, whatever its own
		// `checks` list says: that list is typed into the file too, so
		// editing it must not keep a pass. A rule added later cannot
		// leave a stale pass behind.
		if r.Grade == "pass" && evidenceOK && len(r.Evidence) > 0 {
			for _, msg := range checkPassEvidence(r.Evidence, r.EntryIDs, root) {
				at("%s", msg)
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

// checkPassEvidence reads the entries a passing run points at and returns a
// problem for evidence that names no heading, holds no entry or fails the
// entries check, and for a recorded entry ID that is not among the entries.
// Evidence with an #anchor is the section under that heading; without one
// it is the whole file. Citations of entries outside the section are
// allowed, because a run's entries may cite the ledger around them.
func checkPassEvidence(evidence, entryIDs []string, root string) []string {
	var problems []string
	found := map[string]bool{}
	for _, e := range evidence {
		path, frag := e, ""
		if i := strings.Index(e, "#"); i >= 0 {
			path, frag = e[:i], e[i+1:]
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			problems = append(problems, fmt.Sprintf("evidence %q cannot be read: %v", e, err))
			continue
		}
		text := string(data)
		if frag != "" {
			section, ok := links.Section(text, frag)
			if !ok {
				problems = append(problems, fmt.Sprintf("evidence %q names no heading in that file", e))
				continue
			}
			text = section
		}
		// An evidence file wraps a run's entries in a fenced block so
		// that they show as written. The entries check reads a fenced
		// block as one entry, so the wrapper is taken off first and
		// every entry inside it is checked, not only the first.
		text = unwrapFences(text)
		entries := entry.Parse(text)
		if len(entries) == 0 {
			problems = append(problems, fmt.Sprintf("is graded pass, but its evidence %q holds no entry", e))
			continue
		}
		for _, en := range entries {
			found[strings.TrimSpace(en.Fields["Entry ID"])] = true
		}
		if p := entry.Check(text, entry.Options{AllowExternalCites: true}); len(p) > 0 {
			problems = append(problems, fmt.Sprintf("is graded pass, but its evidence %q fails the entries check (%d problem(s)); the first: %s", e, len(p), p[0]))
		}
	}
	if len(problems) == 0 {
		for _, id := range entryIDs {
			if !found[id] {
				problems = append(problems, fmt.Sprintf("entry ID %s is not in its evidence", id))
			}
		}
	}
	return problems
}

var fenceLineRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

// unwrapFences removes the opening and closing lines of every outermost
// fenced block and keeps what is inside, including any fence nested in it.
// A fence that is never closed is left as it is.
func unwrapFences(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		m := fenceLineRe.FindStringSubmatch(lines[i])
		if m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`")) {
			out = append(out, lines[i])
			continue
		}
		end := -1
		for j := i + 1; j < len(lines); j++ {
			c := fenceLineRe.FindStringSubmatch(lines[j])
			if c != nil && c[1][0] == m[1][0] && len(c[1]) >= len(m[1]) && strings.TrimSpace(c[2]) == "" {
				end = j
				break
			}
		}
		if end < 0 {
			out = append(out, lines[i])
			continue
		}
		// Only a fence that presents entries is taken off. A fence that
		// holds no entry heading quotes text inside an entry, and stays,
		// so the entries check still reads it as a quotation (PX44-7).
		holdsEntry := false
		for _, l := range lines[i+1 : end] {
			if entryHeadingRe.MatchString(l) {
				holdsEntry = true
				break
			}
		}
		if !holdsEntry {
			out = append(out, lines[i:end+1]...)
			i = end
			continue
		}
		out = append(out, lines[i+1:end]...)
		i = end
	}
	return strings.Join(out, "\n")
}

// entryHeadingRe is an entry heading in the template's form, the mark of a
// fence that presents entries.
var entryHeadingRe = regexp.MustCompile(`^### (CLAIM|RELEASE|STATUS|OUTCOME|CHECK|CORRECTION|DECISION) · .+ · .+$`)

// claudeFamily reports whether a model name is in the Claude family, through
// any product (#61). It folds case and full-width letters, then counts
// "claude", "anthropic" or "mythos" anywhere, so glued spellings such as
// ClaudeOpus count. A line name (Opus, Sonnet, Haiku, Fable) counts as a word
// anywhere in the name, with or without a version, except as opus-mt or with
// a size suffix such as 7B. The maintainer chose to err on the safe side
// (2026-11-23): a name like "Opus Clip" counts too, and a run can always be
// labelled lower independence by hand. Accented and look-alike letters are not
// folded, a known limit as in #51.
func claudeFamily(model string) bool {
	s := foldModel(model)
	for _, w := range []string{"claude", "anthropic", "mythos"} {
		if strings.Contains(s, w) {
			return true
		}
	}
	for _, m := range claudeLineWord.FindAllStringSubmatchIndex(s, -1) {
		line, rest := s[m[2]:m[3]], s[m[3]:]
		// opus-mt is a translation model family (PX62-16: Opus only), and a
		// number glued to B or M is a parameter size such as 7B (PX62-17).
		if line == "opus" && opusMT.MatchString(rest) || sizeSuffix.MatchString(rest) {
			continue
		}
		return true
	}
	return false
}

// claudeLineWord finds a line name as a whole word in a folded model name.
var claudeLineWord = regexp.MustCompile(`(?:^|[^a-z])(opus|sonnet|haiku|fable)(?:[^a-z]|$)`)

// opusMT matches what follows "opus" in an opus-mt name, as in opus-mt-en-de
// or opus-2-mt-en-de.
var opusMT = regexp.MustCompile(`^[ _-]*(?:[0-9]+[ _.-]*)*mt(?:[^a-z]|$)`)

// sizeSuffix matches what follows a line name when it is only a size: a
// version glued to B or M, after spaces, underscores, dots, dashes or an
// opening bracket, with nothing after it but closing brackets: "7b", "-7b",
// "v4.5b", ".4.5b", "(7b)" (PX62-21). Any other character before the number,
// such as a zero-width space (CG62-18), or any text after the size (PX62-23),
// is not a suffix, so the line name counts. "4.5 (b)" is not a size.
var sizeSuffix = regexp.MustCompile(`^[ _.\p{Pd}(\[]*v?[0-9]+(?:\.[0-9]+)*[bm][)\]]*$`)

// foldModel lower-cases a model name and maps full-width forms to ASCII.
func foldModel(model string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		} else if r == 0x3000 {
			r = ' '
		}
		return unicode.ToLower(r)
	}, strings.TrimSpace(model))
}

// modelNotShown reports whether a model field holds a placeholder for a model
// the product did not show (#61, PX62-2, PX62-11). Dashes, punctuation and
// extra spaces are ignored, so "(not shown)", "N/A" and an em dash count.
func modelNotShown(model string) bool {
	// Combining marks and format characters are dropped first, so an emoji's
	// variation selector, an accent or a zero-width space hides no
	// placeholder (PX62-22).
	f := strings.Map(func(r rune) rune {
		if unicode.IsMark(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, foldModel(model))
	if notApplicable.MatchString(f) {
		return true
	}
	// Every run of punctuation, dashes or spaces is one word break, so
	// "not.shown" and "Model:not shown" read as words (PX62-18).
	s := strings.Join(strings.FieldsFunc(f, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
	switch s {
	case "", "na", "none", "null", "unknown", "unspecified", "hidden", "not stated", "not given", "not available",
		"model unknown", "not shown", "model not shown":
		return true
	}
	return strings.HasPrefix(s, "not shown ") || strings.HasPrefix(s, "model not shown ")
}

// notApplicable matches N/A written with any punctuation or spacing: "n/a",
// "n.a.", "N / A". A letter or digit between or around them is not
// punctuation, so "NαA" is a shown name (PX62-20).
var notApplicable = regexp.MustCompile(`^[^\p{L}\p{N}]*n[^\p{L}\p{N}]*a[^\p{L}\p{N}]*$`)

// The two independence problems the results check reports for a run's model
// (#61). Tests match these, not the wording around them.
const (
	claudeModelProblem   = "a run on a Claude-family model must be labelled lower independence, because Claude Code builds this repository"
	modelNotShownProblem = "a run whose model is not shown must be labelled lower independence"
)
