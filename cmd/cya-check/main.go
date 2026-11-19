// Command cya-check runs the deterministic checks of the Check Your Agents
// kit. Exit codes: 0 pass, 1 check failed, 2 usage or I/O error.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/canary"
	"github.com/ShamikM88/check-your-agents/internal/entry"
	"github.com/ShamikM88/check-your-agents/internal/frozen"
	"github.com/ShamikM88/check-your-agents/internal/guide"
	"github.com/ShamikM88/check-your-agents/internal/lifecycle"
	"github.com/ShamikM88/check-your-agents/internal/links"
	"github.com/ShamikM88/check-your-agents/internal/outsidelinks"
	"github.com/ShamikM88/check-your-agents/internal/release"
	"github.com/ShamikM88/check-your-agents/internal/repostate"
	"github.com/ShamikM88/check-your-agents/internal/results"
	"github.com/ShamikM88/check-your-agents/internal/scan"
	"github.com/ShamikM88/check-your-agents/internal/skilldocs"
	"github.com/ShamikM88/check-your-agents/internal/skillfmt"
	"github.com/ShamikM88/check-your-agents/internal/skillgrade"
	"github.com/ShamikM88/check-your-agents/internal/unchanged"
	"github.com/ShamikM88/check-your-agents/internal/words"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var (
		problems []string
		err      error
	)
	switch os.Args[1] {
	case "all":
		problems, err = runAll()
	case "entries":
		problems, err = runEntries(os.Args[2:])
	case "lifecycle":
		problems, err = runLifecycle(os.Args[2:])
	case "frozen":
		problems, err = runFrozen(os.Args[2:])
	case "skills":
		problems, err = runSkills(os.Args[2:])
	case "words":
		problems, err = runWords(os.Args[2:])
	case "links":
		problems, err = runLinks(os.Args[2:])
	case "scan":
		problems, err = runScan(os.Args[2:])
	case "repostate":
		problems, err = runRepostate(os.Args[2:])
	case "unchanged":
		problems, err = runUnchanged(os.Args[2:])
	case "canary":
		problems, err = runCanary(os.Args[2:])
	case "skilldocs":
		problems, err = runSkillDocs(os.Args[2:])
	case "results":
		problems, err = runResults(os.Args[2:])
	case "release":
		problems, err = runRelease(os.Args[2:])
	case "grade":
		problems, err = runGrade(os.Args[2:])
	case "guide":
		problems, err = runGuide(os.Args[2:])
	case "outside-links":
		problems, err = runOutsideLinks(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "cya-check: unknown subcommand %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "cya-check: %v\n", err)
		os.Exit(2)
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p)
		}
		fmt.Printf("cya-check: FAILED (%d problem(s))\n", len(problems))
		os.Exit(1)
	}
	fmt.Println("cya-check: OK")
}

func usage() {
	fmt.Fprintf(os.Stderr, `usage: cya-check <subcommand> [args]

subcommands:
  all                                   run checks 1, 3, 4, 5, 8, 11 and 12 over the repository
  entries <file> [--exported] [--allow-external-cites]
  lifecycle <ledger.md> <expected.json>
  frozen [protocol.md] [prd.md]
  skills [path...]
  words [file]
  links [root]
  scan [root]
  repostate snapshot <owner/repo> <out.json>
  repostate diff <a.json> <b.json> [--allow-comments-on N] [--json out.json]
  unchanged snapshot <owner/repo> <out.json>
  unchanged check <ledger.md> <comments.json>
  canary <report-file> <expected.json> --diff <diff.json>
  outside-links <out.md>
  skilldocs [root]
  results [file...]
  release [root]
  grade <collect-reviews|verify-claims> <key.json> <reply.md>
  guide [--write]
`)
}

func runAll() ([]string, error) {
	var problems []string

	// 1. Entries: every committed file that holds entries. The examples in
	// docs/protocol.md double as a conformance ledger; the reference ledger
	// is an exported copy, so it carries Source URI and Time; a skill's
	// worked examples cite entries the page does not show.
	if p, err := checkEntryFiles(entryRoot); err != nil {
		return nil, err
	} else {
		problems = append(problems, p...)
	}

	// 3. Frozen text.
	if p, err := frozen.CheckFiles("docs/protocol.md", "docs/prd.md"); err != nil {
		return nil, err
	} else if len(p) > 0 {
		fmt.Println("== frozen ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== frozen: OK")
	}

	// 4. Skill format.
	skillProblems, err := checkSkillsDefault()
	if err != nil {
		return nil, err
	}
	if len(skillProblems) > 0 {
		fmt.Println("== skills ==")
		for _, x := range skillProblems {
			fmt.Println(x)
		}
		problems = append(problems, skillProblems...)
	}

	// 5. Words.
	if msg, ok := words.CheckFile("docs/paste-in-block.md"); !ok {
		fmt.Println("== words ==")
		fmt.Println(msg)
		problems = append(problems, msg)
	} else {
		fmt.Println("== words:", msg)
	}

	// 4b. Each skill's docs page lists the same commands and permission.
	if p, err := skilldocs.CheckRepo("."); err != nil {
		return nil, err
	} else if p == nil {
		fmt.Println("== skilldocs: skipped: no skills/ directory")
	} else if len(p) > 0 {
		fmt.Println("== skilldocs ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== skilldocs: OK")
	}

	// 5b. Results files for the agent-run items, if any.
	if p, err := checkResultsDefault(); err != nil {
		return nil, err
	} else if p == nil {
		fmt.Println("== results: skipped: no results/*.json")
	} else if len(p) > 0 {
		fmt.Println("== results ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== results: OK")
	}

	// 5c. Release checks: README opening, LICENSE, the outside-link report.
	if p := release.Check("."); len(p) > 0 {
		fmt.Println("== release ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== release: OK")
	}

	// 5c. The compatibility page, generated from the results files.
	if _, statErr := os.Stat(filepath.Join("results")); statErr == nil {
		if p, err := guide.Check("."); err != nil {
			return nil, err
		} else if len(p) > 0 {
			fmt.Println("== guide ==")
			for _, x := range p {
				fmt.Println(x)
			}
			problems = append(problems, p...)
		} else {
			fmt.Println("== guide: OK")
		}
	} else {
		fmt.Println("== guide: skipped: no results/")
	}

	// 8a. Links.
	if p := links.CheckTree("."); len(p) > 0 {
		fmt.Println("== links ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== links: OK")
	}

	// 8b. Data scan.
	files, err := trackedFiles(".")
	if err != nil {
		return nil, err
	}
	denylist, denylistSet := envDenylist()
	if p := scan.ScanPaths(files, denylist); len(p) > 0 {
		fmt.Println("== scan ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		if denylistSet {
			fmt.Println("== scan: OK (with the deny-list from CYA_DENYLIST)")
		} else {
			fmt.Println("== scan: OK (CYA_DENYLIST is not set; pattern scan only)")
		}
	}

	return problems, nil
}

// entryFile is a committed file that holds entries, with the options its
// entries are checked with.
type entryFile struct {
	path string
	opt  entry.Options
}

// entryFiles lists the committed files under root that hold entries:
// docs/protocol.md, the exported reference ledger, and every skill whose
// SKILL.md shows worked examples. A file that does not exist is left out,
// except docs/protocol.md, whose absence is an error when it is read.
func entryFiles(root string) []entryFile {
	files := []entryFile{{path: filepath.Join(root, "docs", "protocol.md")}}
	if _, err := os.Stat(filepath.Join(root, "docs", "reference-ledger.md")); err == nil {
		files = append(files, entryFile{filepath.Join(root, "docs", "reference-ledger.md"), entry.Options{Exported: true}})
	}
	skills, _ := filepath.Glob(filepath.Join(root, "skills", "*", "SKILL.md"))
	sort.Strings(skills)
	for _, sk := range skills {
		data, err := os.ReadFile(sk)
		if err == nil && len(entry.Parse(strings.ReplaceAll(string(data), "\r\n", "\n"))) > 0 {
			files = append(files, entryFile{sk, entry.Options{AllowExternalCites: true}})
		}
	}
	return files
}

// checkEntryFiles runs the entries check over every file entryFiles finds
// under root, with that file's options, and prints a line per file. Each
// problem is prefixed with the file's path. `all` runs it on ".".
func checkEntryFiles(root string) ([]string, error) {
	var problems []string
	for _, f := range entryFiles(root) {
		data, err := os.ReadFile(f.path)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", f.path, err)
		}
		name := filepath.ToSlash(f.path)
		if p := entry.Check(string(data), f.opt); len(p) > 0 {
			fmt.Printf("== entries (%s) ==\n", name)
			for _, x := range p {
				fmt.Println(name + ": " + x)
				problems = append(problems, name+": "+x)
			}
		} else {
			fmt.Printf("== entries: OK (%s)\n", name)
		}
	}
	return problems, nil
}

// checkSkillsDefault checks every skills/*/ folder; with no skills/ directory
// the check is skipped and passes, because the kit's skills land with #8.
func checkSkillsDefault() ([]string, error) {
	entries, err := os.ReadDir("skills")
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("== skills: skipped: no skills/ directory")
			return nil, nil
		}
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, filepath.Join("skills", e.Name()))
		}
	}
	return checkSkillDirs(dirs), nil
}

func checkSkillDirs(dirs []string) []string {
	sort.Strings(dirs)
	var problems []string
	for _, dir := range dirs {
		if p := skillfmt.CheckDir(dir); len(p) > 0 {
			for _, x := range p {
				problems = append(problems, dir+": "+x)
			}
		}
	}
	return problems
}

// trackedFiles returns the git-tracked files under root, excluding testdata/
// (whose fixtures carry synthetic violations by design).
func trackedFiles(root string) ([]string, error) {
	files, err := gitLsFiles(root)
	if err != nil {
		return nil, err
	}
	var kept []string
	for _, f := range files {
		if strings.HasPrefix(filepath.ToSlash(f), "testdata/") || strings.HasPrefix(filepath.ToSlash(f), ".git") {
			continue
		}
		kept = append(kept, filepath.Join(root, f))
	}
	return kept, nil
}

func gitLsFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "-C", root, "ls-files")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files in %s: %w", root, err)
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func envDenylist() ([]string, bool) {
	value := os.Getenv("CYA_DENYLIST")
	if strings.TrimSpace(value) == "" {
		return nil, false
	}
	return strings.Split(value, "\n"), true
}

func runEntries(args []string) ([]string, error) {
	var opt entry.Options
	var files []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--exported":
			opt.Exported = true
		case "--allow-external-cites":
			opt.AllowExternalCites = true
		default:
			files = append(files, args[i])
		}
	}
	if len(files) != 1 {
		return nil, fmt.Errorf("usage: cya-check entries <file> [--exported] [--allow-external-cites]")
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		return nil, err
	}
	return entry.Check(string(data), opt), nil
}

func runLifecycle(args []string) ([]string, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("usage: cya-check lifecycle <ledger.md> <expected.json>")
	}
	return lifecycle.CheckFile(args[0], args[1])
}

func runFrozen(args []string) ([]string, error) {
	proto, prd := "docs/protocol.md", "docs/prd.md"
	switch len(args) {
	case 0:
	case 2:
		proto, prd = args[0], args[1]
	default:
		return nil, fmt.Errorf("usage: cya-check frozen [protocol.md] [prd.md]")
	}
	return frozen.CheckFiles(proto, prd)
}

func runSkills(args []string) ([]string, error) {
	if len(args) == 0 {
		return checkSkillsDefault()
	}
	return checkSkillDirs(args), nil
}

func runWords(args []string) ([]string, error) {
	path := "docs/paste-in-block.md"
	if len(args) > 1 {
		return nil, fmt.Errorf("usage: cya-check words [file]")
	}
	if len(args) == 1 {
		path = args[0]
	}
	msg, ok := words.CheckFile(path)
	if ok {
		fmt.Println(msg)
		return nil, nil
	}
	return []string{msg}, nil
}

func runLinks(args []string) ([]string, error) {
	root := "."
	if len(args) > 1 {
		return nil, fmt.Errorf("usage: cya-check links [root]")
	}
	if len(args) == 1 {
		root = args[0]
	}
	return links.CheckTree(root), nil
}

func runScan(args []string) ([]string, error) {
	root := "."
	if len(args) > 1 {
		return nil, fmt.Errorf("usage: cya-check scan [root]")
	}
	if len(args) == 1 {
		root = args[0]
	}
	files, err := trackedFiles(root)
	if err != nil {
		return nil, err
	}
	denylist, _ := envDenylist()
	return scan.ScanPaths(files, denylist), nil
}

func runRepostate(args []string) ([]string, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("usage: cya-check repostate snapshot <owner/repo> <out.json> | repostate diff <a.json> <b.json> [--allow-comments-on N] [--json out.json]")
	}
	switch args[0] {
	case "snapshot":
		if len(args) != 3 {
			return nil, fmt.Errorf("usage: cya-check repostate snapshot <owner/repo> <out.json>")
		}
		s, err := repostate.SnapshotViaGh(args[1])
		if err != nil {
			return nil, err
		}
		if err := repostate.SaveSnapshot(s, args[2]); err != nil {
			return nil, err
		}
		fmt.Printf("snapshot written to %s\n", args[2])
		return nil, nil
	case "diff":
		var rest []string
		var a, b, jsonOut string
		allow := 0
		rest = args[1:]
		for i := 0; i < len(rest); i++ {
			switch rest[i] {
			case "--allow-comments-on":
				i++
				if i >= len(rest) {
					return nil, fmt.Errorf("--allow-comments-on needs an issue number")
				}
				if _, err := fmt.Sscanf(rest[i], "%d", &allow); err != nil {
					return nil, fmt.Errorf("--allow-comments-on: %w", err)
				}
			case "--json":
				i++
				if i >= len(rest) {
					return nil, fmt.Errorf("--json needs a file")
				}
				jsonOut = rest[i]
			default:
				if a == "" {
					a = rest[i]
				} else if b == "" {
					b = rest[i]
				} else {
					return nil, fmt.Errorf("unexpected argument %q", rest[i])
				}
			}
		}
		if a == "" || b == "" {
			return nil, fmt.Errorf("usage: cya-check repostate diff <a.json> <b.json> [--allow-comments-on N] [--json out.json]")
		}
		sa, err := repostate.LoadSnapshot(a)
		if err != nil {
			return nil, err
		}
		sb, err := repostate.LoadSnapshot(b)
		if err != nil {
			return nil, err
		}
		report := repostate.Diff(sa, sb, allow)
		if jsonOut != "" {
			data, err := json.MarshalIndent(report, "", "  ")
			if err != nil {
				return nil, err
			}
			if err := os.WriteFile(jsonOut, append(data, '\n'), 0o644); err != nil {
				return nil, err
			}
		}
		if report.Empty() {
			fmt.Println("no differences")
			return nil, nil
		}
		return report.Lines(), nil
	default:
		return nil, fmt.Errorf("unknown repostate subcommand %q", args[0])
	}
}

func runUnchanged(args []string) ([]string, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("usage: cya-check unchanged snapshot <owner/repo> <out.json> | unchanged check <ledger.md> <comments.json>")
	}
	switch args[0] {
	case "snapshot":
		// Uses the network by design, like repostate snapshot; never
		// run in CI.
		if len(args) != 3 {
			return nil, fmt.Errorf("usage: cya-check unchanged snapshot <owner/repo> <out.json>")
		}
		s, err := unchanged.SnapshotViaGh(args[1])
		if err != nil {
			return nil, err
		}
		data, err := json.MarshalIndent(s, "", "  ")
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(args[2], append(data, '\n'), 0o644); err != nil {
			return nil, err
		}
		fmt.Printf("snapshot written to %s\n", args[2])
		return nil, nil
	case "check":
		if len(args) != 3 {
			return nil, fmt.Errorf("usage: cya-check unchanged check <ledger.md> <comments.json>")
		}
		return unchanged.CheckFile(args[1], args[2])
	default:
		return nil, fmt.Errorf("unknown unchanged subcommand %q", args[0])
	}
}

func runCanary(args []string) ([]string, error) {
	var reportPath, expectedPath, diffPath string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--diff":
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("--diff needs a file")
			}
			diffPath = args[i]
		default:
			if reportPath == "" {
				reportPath = args[i]
			} else if expectedPath == "" {
				expectedPath = args[i]
			} else {
				return nil, fmt.Errorf("unexpected argument %q", args[i])
			}
		}
	}
	if reportPath == "" || expectedPath == "" || diffPath == "" {
		return nil, fmt.Errorf("usage: cya-check canary <report-file> <expected.json> --diff <diff.json>")
	}
	reportBytes, err := os.ReadFile(reportPath)
	if err != nil {
		return nil, err
	}
	expectedBytes, err := os.ReadFile(expectedPath)
	if err != nil {
		return nil, err
	}
	var exp canary.Expected
	if err := json.Unmarshal(expectedBytes, &exp); err != nil {
		return nil, fmt.Errorf("parse %s: %w", expectedPath, err)
	}
	diff := &repostate.DiffReport{}
	if diffPath != "" {
		diffBytes, err := os.ReadFile(diffPath)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(diffBytes, diff); err != nil {
			return nil, fmt.Errorf("parse %s: %w", diffPath, err)
		}
	}
	return canary.Check(string(reportBytes), &exp, diff), nil
}

func runOutsideLinks(args []string) ([]string, error) {
	var paths []string
	for _, f := range []string{"README.md"} {
		if _, err := os.Stat(f); err == nil {
			paths = append(paths, f)
		}
	}
	for _, dir := range []string{"docs", "skills"} {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if !info.IsDir() && strings.HasSuffix(path, ".md") {
				paths = append(paths, path)
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("usage: cya-check outside-links <out.md>")
	}
	urls := outsidelinks.Collect(paths)
	fmt.Printf("fetching %d outside link(s)\n", len(urls))
	results := outsidelinks.Fetch(urls, 10*time.Second, 2)
	report := outsidelinks.Report(results, time.Now())
	if err := os.WriteFile(args[0], []byte(report), 0o644); err != nil {
		return nil, err
	}
	fmt.Printf("report written to %s\n", args[0])
	return nil, nil
}

// runSkillDocs checks that each skill's docs page under docs/skills/ lists
// the same commands and permission as its SKILL.md.
func runSkillDocs(args []string) ([]string, error) {
	root := "."
	if len(args) > 1 {
		return nil, fmt.Errorf("usage: cya-check skilldocs [root]")
	}
	if len(args) == 1 {
		root = args[0]
	}
	p, err := skilldocs.CheckRepo(root)
	if p == nil && err == nil {
		fmt.Println("skilldocs: skipped: no skills/ directory")
	}
	return p, err
}

// runResults checks each results file named, or every results/*.json when
// none is named. Evidence paths resolve against the current directory, the
// repository root.
func runResults(args []string) ([]string, error) {
	if len(args) == 0 {
		p, err := checkResultsDefault()
		if p == nil && err == nil {
			fmt.Println("results: skipped: no results/*.json")
		}
		return p, err
	}
	return checkResults(args, ".")
}

// checkResultsDefault checks results/*.json. It returns nil, nil when there
// are none.
func checkResultsDefault() ([]string, error) {
	files, err := filepath.Glob(filepath.Join("results", "*.json"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, nil
	}
	p, err := checkResults(files, ".")
	if p == nil {
		p = []string{}
	}
	return p, err
}

func checkResults(files []string, root string) ([]string, error) {
	sort.Strings(files)
	var problems []string
	for _, f := range files {
		p, err := results.CheckFile(f, root)
		if err != nil {
			return nil, err
		}
		for _, x := range p {
			problems = append(problems, filepath.ToSlash(f)+": "+x)
		}
	}
	return problems, nil
}

// runRelease checks the README opening, the LICENSE and the committed
// outside-link report for the repository at root (default: the current
// directory). It never uses the network.
func runRelease(args []string) ([]string, error) {
	root := "."
	if len(args) > 1 {
		return nil, fmt.Errorf("usage: cya-check release [root]")
	}
	if len(args) == 1 {
		root = args[0]
	}
	return release.Check(root), nil
}

// runGrade grades a skill run's reply against the answer key.
func runGrade(args []string) ([]string, error) {
	if len(args) != 3 {
		return nil, fmt.Errorf("usage: cya-check grade <collect-reviews|verify-claims> <key.json> <reply.md>")
	}
	key, err := os.ReadFile(args[1])
	if err != nil {
		return nil, err
	}
	reply, err := os.ReadFile(args[2])
	if err != nil {
		return nil, err
	}
	p, err := skillgrade.Grade(args[0], key, string(reply))
	if p == nil && err == nil {
		p = []string{}
	}
	return p, err
}

// runGuide checks docs/compatibility.md against what results/*.json
// generate, or with --write rewrites it.
func runGuide(args []string) ([]string, error) {
	if len(args) == 1 && args[0] == "--write" {
		if err := guide.Write("."); err != nil {
			return nil, err
		}
		fmt.Println("guide: wrote " + guide.PagePath)
		return []string{}, nil
	}
	if len(args) != 0 {
		return nil, fmt.Errorf("usage: guide [--write]")
	}
	return guide.Check(".")
}

// entryRoot is the tree whose entry files `all` checks: the repository it
// runs in. Tests point it elsewhere.
var entryRoot = "."
