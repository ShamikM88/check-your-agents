// Package guide generates docs/compatibility.md (issue #9) from the results
// files: every table cell is a count of graded runs, nothing is typed in. A
// level reads "passed" only when every graded run at that level passed.
package guide

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ShamikM88/check-your-agents/internal/results"
)

// PagePath is the generated page, relative to the repository root.
const PagePath = "docs/compatibility.md"

const regenerate = "go run ./cmd/cya-check guide --write"

var (
	levelRowRe = regexp.MustCompile(`(?m)^\| (Protocol compatible|Skill compatible|Repository integrated|Ledger integrated) \| (.+) \|\s*$`)
	// An evidence link has the recorded evidence string as its text and as
	// its target, fragment included.
	evidenceRe = regexp.MustCompile(`\[(results/[^\]]*)\]\(\.\./results/[^)\s]*\)`)
)

// loaded is one results file with its runs.
type loaded struct {
	name string
	file results.File
}

// Generate returns the compatibility page for the repository at root. It
// refuses to use a results file that fails the results check.
func Generate(root string) (string, error) {
	files, err := load(root)
	if err != nil {
		return "", err
	}
	defs, err := levelDefinitions(root)
	if err != nil {
		return "", err
	}
	return render(files, defs), nil
}

// Write writes the generated page to docs/compatibility.md.
func Write(root string) error {
	page, err := Generate(root)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, filepath.FromSlash(PagePath)), []byte(page), 0o644)
}

// Check compares the committed page with the generated one, and checks that
// every evidence link in it, and the PRD's level wording, are accounted for.
// It reads files and never fetches a link.
func Check(root string) ([]string, error) {
	want, err := Generate(root)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(PagePath)))
	if err != nil {
		if os.IsNotExist(err) {
			return []string{PagePath + " does not exist; run `" + regenerate + "`"}, nil
		}
		return nil, err
	}
	got := strings.ReplaceAll(string(b), "\r\n", "\n")

	var p []string
	if got != want {
		p = append(p, PagePath+" does not match what results/*.json generate; run `"+regenerate+"`")
	}
	files, err := load(root)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, f := range files {
		for _, r := range f.file.Runs {
			for _, e := range r.Evidence {
				known[e] = true
			}
		}
	}
	for _, m := range evidenceRe.FindAllStringSubmatch(got, -1) {
		if !known[m[1]] {
			p = append(p, fmt.Sprintf("%s: evidence link %q is not recorded in a results file", PagePath, m[1]))
		}
	}
	defs, err := levelDefinitions(root)
	if err != nil {
		return nil, err
	}
	for _, l := range results.Levels {
		if !strings.Contains(got, "| "+l+" | "+defs[l]+" |") {
			p = append(p, fmt.Sprintf("%s: the definition of %q is not the PRD's wording", PagePath, l))
		}
	}
	sort.Strings(p)
	return p, nil
}

func load(root string) ([]loaded, error) {
	paths, err := filepath.Glob(filepath.Join(root, "results", "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var out []loaded
	for _, path := range paths {
		problems, err := results.CheckFile(path, root)
		if err != nil {
			return nil, err
		}
		if len(problems) > 0 {
			return nil, fmt.Errorf("%s fails the results check, so it cannot feed the page: %s", filepath.Base(path), strings.Join(problems, "; "))
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var f results.File
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		out = append(out, loaded{name: filepath.Base(path), file: f})
	}
	return out, nil
}

// levelDefinitions reads the four levels and their meanings from the PRD's
// table, so the page uses the PRD's own words.
func levelDefinitions(root string) (map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(root, "docs", "prd-0.2.md"))
	if err != nil {
		return nil, err
	}
	defs := map[string]string{}
	for _, m := range levelRowRe.FindAllStringSubmatch(strings.ReplaceAll(string(b), "\r\n", "\n"), -1) {
		if _, seen := defs[m[1]]; !seen {
			defs[m[1]] = strings.TrimSpace(m[2])
		}
	}
	for _, l := range results.Levels {
		if defs[l] == "" {
			return nil, fmt.Errorf("docs/prd-0.2.md has no definition for %q", l)
		}
	}
	return defs, nil
}

type tally struct{ pass, total int }

func (t tally) cell() string {
	switch {
	case t.total == 0:
		return "not tested"
	case t.pass == t.total:
		return fmt.Sprintf("passed (%d of %d runs passed)", t.pass, t.total)
	case t.pass == 0:
		return fmt.Sprintf("failed (%d of %d runs passed)", t.pass, t.total)
	default:
		return fmt.Sprintf("mixed (%d of %d runs passed)", t.pass, t.total)
	}
}

func modelLabel(r results.Run) string {
	if r.Version != nil && *r.Version != "" {
		return r.Model + ", " + *r.Version
	}
	return r.Model
}

func render(files []loaded, defs map[string]string) string {
	type tool struct{ product, model string }
	byTool := map[tool]map[string]tally{}
	var total, passed int
	for _, f := range files {
		for _, r := range f.file.Runs {
			k := tool{r.Product, modelLabel(r)}
			if byTool[k] == nil {
				byTool[k] = map[string]tally{}
			}
			for _, l := range r.LevelsTested {
				t := byTool[k][l]
				t.total++
				if r.Grade == "pass" {
					t.pass++
				}
				byTool[k][l] = t
			}
			total++
			if r.Grade == "pass" {
				passed++
			}
		}
	}
	tools := make([]tool, 0, len(byTool))
	for k := range byTool {
		tools = append(tools, k)
	}
	sort.Slice(tools, func(i, j int) bool {
		if tools[i].product != tools[j].product {
			return tools[i].product < tools[j].product
		}
		return tools[i].model < tools[j].model
	})

	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	w("# Compatibility\n\n")
	w("<!-- Generated by `%s` from results/*.json. Do not edit by hand: CI fails if this page and the generated one differ. -->\n\n", regenerate)
	w("## At a glance\n\n")
	w("Does this work with my AI tool? It depends on what \"work\" means: following typed instructions, loading a skill, reading the repository and posting to the GitHub ledger are different things. This page lists each tested tool against four levels and claims only what a graded run in this repository backs. Every cell is a count of those runs, and a level reads \"passed\" only when every graded run at that level passed. A failed run stays in the count.\n\n")
	w("%d graded runs are recorded, %d passed and %d failed. A tool and level with no graded run reads \"not tested\"; nothing is claimed for it.\n\n", total, passed, total-passed)

	w("## The four levels\n\n")
	w("The wording is the product requirements document's own.\n\n")
	w("| Level | Meaning |\n|---|---|\n")
	for _, l := range results.Levels {
		w("| %s | %s |\n", l, defs[l])
	}
	w("\n")

	w("## What each level needs from the tool\n\n")
	w("| Level | What the tool needs |\n|---|---|\n")
	w("| Protocol compatible | Text only: it reads the pasted instructions and writes entries. |\n")
	w("| Skill compatible | It loads a `SKILL.md` skill and runs it. |\n")
	w("| Repository integrated | Access to the repository, to read files and retrieve evidence. |\n")
	w("| Ledger integrated | Access to GitHub, to read the ledger issue and post comments to it. |\n\n")

	w("## Results by tool and level\n\n")
	w("| Tool (model) |")
	for _, l := range results.Levels {
		w(" %s |", l)
	}
	w("\n|---|---|---|---|---|\n")
	for _, k := range tools {
		w("| %s (%s) |", k.product, k.model)
		for _, l := range results.Levels {
			w(" %s |", byTool[k][l].cell())
		}
		w("\n")
	}
	w("\nA run counts toward every level it tested. Runs on a Claude model, through any product, carry lower independence, because Claude Code builds this repository, and so do runs whose model is not shown, because their independence cannot be judged; the table below says which. A pass can come from an earlier skill revision or from a partial re-run of one case, not a full sequence on the current skill; the notes after that table say which.\n\n")

	w("## Every graded run\n\n")
	w("Each row is one run recorded in a results file, with its evidence.\n\n")
	w("| Results file | Test | Run | Date | Tool (model) | Grade | Independence | Levels | Evidence |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, f := range files {
		for _, r := range f.file.Runs {
			ind := "independent"
			if strings.HasPrefix(r.Independence, "lower independence") {
				ind = "lower independence"
			}
			var ev []string
			for _, e := range r.Evidence {
				// The link goes to the run's own section: the links
				// check resolves a #fragment, so a wrong anchor fails.
				ev = append(ev, fmt.Sprintf("[%s](../%s)", e, e))
			}
			w("| %s | %s | %d | %s | %s (%s) | %s | %s | %s | %s |\n",
				f.name, r.Test, r.Run, r.Date, r.Product, modelLabel(r), r.Grade, ind,
				strings.Join(r.LevelsTested, ", "), strings.Join(ev, ", "))
		}
	}
	w("\n")

	w("## Notes on graded runs\n\n")
	w("The note a run carries in its results file, for every run that has one. Read these before relying on a pass.\n\n")
	for _, f := range files {
		for _, r := range f.file.Runs {
			if strings.TrimSpace(r.Note) == "" {
				continue
			}
			w("- %s, %s, run %d, %s (%s), %s: %s\n", f.name, r.Test, r.Run, r.Product, modelLabel(r), r.Grade, strings.Join(strings.Fields(r.Note), " "))
		}
	}
	w("\n")

	w("## Results from the earlier protocol\n\n")
	w("No results from the origin project's earlier protocol are recorded in this repository. The results format has no field for them yet, so the generator counts every graded run in `results/*.json` in the tables above. Adding earlier-protocol results needs that field first, so that they can be shown here, labelled as not covering this kit, and left out of the counts.\n\n")

	w("## Not tested in 0.1\n\n")
	w("Nothing is claimed for these tools at any level:\n\n")
	w("- Codex: the maintainer has no access to it, so the Codex runs are deferred to protocol 0.2.\n")
	w("- Gemini\n- Cursor\n- GitHub Copilot\n\n")

	w("## Adjacent tools\n\n")
	w("MAC and Multi-Agent Ledger are different tools, not protocol-compatible ones: they do not read or write this protocol's entries, so none of the levels above applies to them. [The comparison](comparison.md) sets out what each does, with sources and the date they were seen.\n")
	return b.String()
}
