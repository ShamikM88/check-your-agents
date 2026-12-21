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
	"strconv"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/canary"
	"github.com/ShamikM88/check-your-agents/internal/entry"
	"github.com/ShamikM88/check-your-agents/internal/frozen"
	"github.com/ShamikM88/check-your-agents/internal/guide"
	"github.com/ShamikM88/check-your-agents/internal/ledger"
	"github.com/ShamikM88/check-your-agents/internal/lifecycle"
	"github.com/ShamikM88/check-your-agents/internal/links"
	"github.com/ShamikM88/check-your-agents/internal/outsidelinks"
	"github.com/ShamikM88/check-your-agents/internal/plugin"
	"github.com/ShamikM88/check-your-agents/internal/pluginpkg"
	"github.com/ShamikM88/check-your-agents/internal/release"
	"github.com/ShamikM88/check-your-agents/internal/repostate"
	"github.com/ShamikM88/check-your-agents/internal/results"
	"github.com/ShamikM88/check-your-agents/internal/scan"
	"github.com/ShamikM88/check-your-agents/internal/skilldocs"
	"github.com/ShamikM88/check-your-agents/internal/skillfmt"
	"github.com/ShamikM88/check-your-agents/internal/skillgrade"
	"github.com/ShamikM88/check-your-agents/internal/skillzip"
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
	case "regrade":
		problems, err = runRegrade(os.Args[2:])
	case "entries":
		problems, err = runEntries(os.Args[2:])
	case "lifecycle":
		problems, err = runLifecycle(os.Args[2:])
	case "ledger":
		problems, err = runLedger(os.Args[2:])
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
	case "skillzip":
		problems, err = runSkillzip(os.Args[2:])
	case "pluginpkg":
		problems, err = runPluginpkg(os.Args[2:])
	case "plugin":
		problems, err = runPlugin(os.Args[2:])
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
  all                                   run the repository's own checks (see docs/checks.md)
  entries <file> [--protocol 0.1|0.2|0.3] [--exported] [--allow-external-cites]
  entries --comments <comments.json> --issue <N> [--protocol 0.1|0.2|0.3] [--allow-external-cites]
  lifecycle <ledger.md> <expected.json> [--protocol 0.1|0.2|0.3]
  lifecycle export <owner/repo> <issue> <snapshot.json>
  lifecycle audit <snapshot.json> [--as-of RFC3339] [--stale-interval duration] [--protocol 0.1|0.2|0.3] [--allow-external-cites]
  ledger <owner/repo> <issue> [--protocol 0.1|0.2|0.3] [--allow-external-cites] [--keep-snapshot <dir>]
  frozen [protocol.md] [prd.md]
  skills [path...]
  words [file]
  links [root]
  scan [root] | scan --history [root] | scan --github <owner/repo>
  repostate snapshot <owner/repo> <out.json>
  repostate diff <a.json> <b.json> [--allow-comments-on N] [--json out.json]
  unchanged snapshot <owner/repo> <out.json>
  unchanged check <ledger.md> <comments.json>
  canary <report-file> <expected.json> --diff <diff.json>
  outside-links <out.md>
  skilldocs [root]
  results [file...]
  release [root]
  skillzip build <out.zip> [root] | skillzip check <zip> [root]
  plugin [root] | plugin --tag <vX.Y.Z> [root]
  pluginpkg build <dir> [root] | pluginpkg check <dir> [root]
  grade <agent-prompt|collect-reviews|verify-claims|decision-brief|entry-types> <key> <reply.md>
  regrade <set> <runs-dir> [--manifest <results/regrade/sets.json>] [--protocol 0.1|0.2|0.3] [--write]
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
	if p, err := frozenDefault(); err != nil {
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

	// 4c. The plugin marketplace files agree with skills/ (#81).
	if p, err := plugin.Check(".", plugin.Drafts); err != nil {
		return nil, err
	} else if len(p) > 0 {
		fmt.Println("== plugin ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== plugin: OK")
	}

	// 4d. The plugin directory package builds and keeps the limits (#138).
	if p, err := checkPluginpkgDefault("."); err != nil {
		return nil, err
	} else if len(p) > 0 {
		fmt.Println("== pluginpkg ==")
		for _, x := range p {
			fmt.Println(x)
		}
		problems = append(problems, p...)
	} else {
		fmt.Println("== pluginpkg: OK")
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
	// docs/protocol.md holds the protocol 0.3 text, so its examples are read
	// under 0.3 (#66, #124).
	files := []entryFile{{filepath.Join(root, "docs", "protocol.md"), entry.Options{Protocol: entry.Protocol03}}}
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

// trackedFiles returns the git-tracked files under root, excluding
// testdata/scan/ (the scan's own fixtures, which carry fake tokens by design).
func trackedFiles(root string) ([]string, error) {
	files, err := gitLsFiles(root)
	if err != nil {
		return nil, err
	}
	var kept []string
	for _, f := range files {
		// Only the scan's own fixtures are left out: they hold fake
		// tokens on purpose. Everything else that is tracked is read,
		// including .github/ and the other fixtures.
		if strings.HasPrefix(filepath.ToSlash(f), "testdata/scan/") {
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
	const usage = "usage: cya-check entries <file> [--protocol 0.1|0.2|0.3] [--exported] [--allow-external-cites] | entries --comments <comments.json> --issue <N> [--protocol 0.1|0.2|0.3] [--allow-external-cites]"
	var opt entry.Options
	var files []string
	var comments string
	issue := 0
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--exported":
			opt.Exported = true
		case "--allow-external-cites":
			opt.AllowExternalCites = true
		case "--protocol":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("%s needs a value; %s", args[i], usage)
			}
			if opt.Protocol != "" {
				return nil, fmt.Errorf("--protocol may be supplied only once")
			}
			p, err := entry.ParseProtocol(args[i+1])
			if err != nil {
				return nil, err
			}
			opt.Protocol = p
			i++
		case "--comments", "--issue":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("%s needs a value; %s", args[i], usage)
			}
			if args[i] == "--comments" {
				comments = args[i+1]
			} else {
				n, err := strconv.Atoi(args[i+1])
				if err != nil || n < 1 {
					return nil, fmt.Errorf("--issue needs an issue number; %s", usage)
				}
				issue = n
			}
			i++
		default:
			files = append(files, args[i])
		}
	}
	if comments != "" {
		// A ledger as GitHub stores it: the comments of one issue, from a
		// snapshot taken with `unchanged snapshot` (the check stays offline).
		if issue == 0 || len(files) != 0 || opt.Exported {
			return nil, fmt.Errorf(usage)
		}
		data, err := os.ReadFile(comments)
		if err != nil {
			return nil, err
		}
		var snap unchanged.Snapshot
		if err := json.Unmarshal(data, &snap); err != nil {
			return nil, fmt.Errorf("parse %s: %w", comments, err)
		}
		var list []unchanged.Comment
		for _, c := range snap.Comments {
			if c.Issue == issue {
				list = append(list, c)
			}
		}
		// Comment IDs grow with time, so their order is the posting order.
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		var lc []ledger.Comment
		for _, c := range list {
			lc = append(lc, ledger.Comment{ID: c.ID, Body: c.Body})
		}
		fmt.Printf("%d comments read on issue %d\n", len(lc), issue)
		r := ledger.CheckCommentsReport(lc, ledger.Options{AllowExternalCites: opt.AllowExternalCites, Protocol: opt.Protocol, Issue: issue})
		// An advisory is reported and does not fail the check (#67).
		for _, a := range r.Advisories {
			fmt.Println(a)
		}
		return r.Problems, nil
	}
	if len(files) != 1 || issue != 0 {
		return nil, fmt.Errorf(usage)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		return nil, err
	}
	return entry.Check(string(data), opt), nil
}

func runLifecycle(args []string) ([]string, error) {
	const usage = "usage: cya-check lifecycle <ledger.md> <expected.json> [--protocol 0.1|0.2|0.3]"
	if len(args) > 0 {
		switch args[0] {
		case "export":
			if len(args) != 4 {
				return nil, fmt.Errorf("usage: cya-check lifecycle export <owner/repo> <issue> <snapshot.json>")
			}
			issue, err := strconv.Atoi(args[2])
			if err != nil || issue < 1 {
				return nil, fmt.Errorf("lifecycle export issue must be a positive integer")
			}
			if err := lifecycle.ExportViaGh(args[1], issue, args[3]); err != nil {
				return nil, err
			}
			fmt.Printf("wrote live ledger snapshot to %s\n", args[3])
			return nil, nil
		case "audit":
			return runLifecycleAudit(args[1:])
		}
	}
	// The expected-file command keeps its two paths, with an optional
	// --protocol: a ledger file has no opening post, so the version can only
	// come from the caller (decision 1 on #66).
	var paths []string
	opt := lifecycle.FileOptions{Protocol: entry.Protocol01}
	seenProtocol := false
	for i := 0; i < len(args); i++ {
		if args[i] == "--protocol" {
			if i+1 >= len(args) {
				return nil, fmt.Errorf("%s needs a value; %s", args[i], usage)
			}
			if seenProtocol {
				return nil, fmt.Errorf("--protocol may be supplied only once")
			}
			seenProtocol = true
			p, err := entry.ParseProtocol(args[i+1])
			if err != nil {
				return nil, err
			}
			opt.Protocol = p
			i++
			continue
		}
		if args[i] == "audit" || args[i] == "export" {
			// A flag before the subcommand would read the subcommand as a
			// path (PX70-3).
			return nil, fmt.Errorf("lifecycle %s takes its flags after the subcommand; %s", args[i], usage)
		}
		paths = append(paths, args[i])
	}
	if len(paths) != 2 {
		return nil, fmt.Errorf(usage)
	}
	return lifecycle.CheckFileWithOptions(paths[0], paths[1], opt)
}

func runLifecycleAudit(args []string) ([]string, error) {
	const usage = "usage: cya-check lifecycle audit <snapshot.json> [--as-of RFC3339] [--stale-interval duration] [--protocol 0.1|0.2|0.3] [--allow-external-cites]"
	// The snapshot path comes first; a flag in its place is refused with the
	// usage line rather than read as an unknown option (PX70-3).
	if len(args) < 1 || strings.HasPrefix(args[0], "--") {
		return nil, fmt.Errorf(usage)
	}
	path := args[0]
	var opt lifecycle.AuditOptions
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--as-of", "--stale-interval", "--protocol":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("%s needs a value; %s", args[i], usage)
			}
			if args[i] == "--as-of" {
				if opt.AsOf != "" {
					return nil, fmt.Errorf("--as-of may be supplied only once")
				}
				opt.AsOf = args[i+1]
			} else if args[i] == "--protocol" {
				if opt.Protocol != "" {
					return nil, fmt.Errorf("--protocol may be supplied only once")
				}
				if _, err := entry.ParseProtocol(args[i+1]); err != nil {
					return nil, err
				}
				opt.Protocol = args[i+1]
			} else {
				if opt.StaleInterval != "" {
					return nil, fmt.Errorf("--stale-interval may be supplied only once")
				}
				opt.StaleInterval = args[i+1]
			}
			i++
		case "--allow-external-cites":
			if opt.AllowExternalCites {
				return nil, fmt.Errorf("--allow-external-cites may be supplied only once")
			}
			opt.AllowExternalCites = true
		default:
			return nil, fmt.Errorf("unknown lifecycle audit option %q; %s", args[i], usage)
		}
	}
	report, err := lifecycle.AuditFile(path, opt)
	if err != nil {
		return nil, err
	}
	fmt.Print(report.Text())
	if report.Blockers > 0 {
		return []string{"lifecycle audit found protocol blockers"}, nil
	}
	return nil, nil
}

// The ledger command's two network calls, as package-level variables so that
// tests can swap in synthetic files and no test needs the network (#120,
// plan point 3). They default to the real calls.
var (
	snapshotComments = unchanged.SnapshotViaGh
	exportLedger     = lifecycle.ExportViaGh
)

// runLedger runs the four steps a user otherwise chains by hand for one live
// ledger: the comments snapshot, the entries check, the ledger export and the
// lifecycle audit (#120). It calls the same functions the four commands call,
// not the binary, so nothing here can report something they would not.
//
// It posts nothing and writes only inside a temporary folder it deletes, or
// inside --keep-snapshot when given. The audit runs even when the entries
// check fails: the failing case is the one a reader needs. It returns problems
// for exit 1, and an error for the exit-2 usage and I/O cases.
func runLedger(args []string) ([]string, error) {
	const usage = "usage: cya-check ledger <owner/repo> <issue> [--protocol 0.1|0.2|0.3] [--allow-external-cites] [--keep-snapshot <dir>]"
	var (
		opt      entry.Options
		keep     string
		keepSeen bool
		pos      []string
	)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--protocol":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("%s needs a value; %s", args[i], usage)
			}
			if opt.Protocol != "" {
				return nil, fmt.Errorf("--protocol may be supplied only once")
			}
			p, err := entry.ParseProtocol(args[i+1])
			if err != nil {
				return nil, err
			}
			opt.Protocol = p
			i++
		case "--allow-external-cites":
			if opt.AllowExternalCites {
				return nil, fmt.Errorf("--allow-external-cites may be supplied only once")
			}
			opt.AllowExternalCites = true
		case "--keep-snapshot":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("%s needs a value; %s", args[i], usage)
			}
			if keepSeen {
				return nil, fmt.Errorf("--keep-snapshot may be supplied only once")
			}
			if args[i+1] == "" {
				return nil, fmt.Errorf("--keep-snapshot needs a folder name; %s", usage)
			}
			keepSeen = true
			keep = args[i+1]
			i++
		default:
			// Only a long flag is a flag: a bare -2 is an issue number, so
			// the message a user gets names the real problem (PX70-3's rule
			// for the audit's snapshot path).
			if strings.HasPrefix(args[i], "--") {
				return nil, fmt.Errorf("unknown ledger option %q; %s", args[i], usage)
			}
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 2 {
		return nil, fmt.Errorf(usage)
	}
	repo := pos[0]
	if !ownerRepoOK(repo) {
		return nil, fmt.Errorf("repository must be owner/repo; %s", usage)
	}
	issue, err := strconv.Atoi(pos[1])
	if err != nil || issue < 1 {
		return nil, fmt.Errorf("ledger issue must be a positive integer; %s", usage)
	}

	// The two snapshot files go to a folder that is always deleted, or to
	// --keep-snapshot. Nothing else is written.
	dir := keep
	if dir == "" {
		d, err := os.MkdirTemp("", "cya-ledger-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(d)
		dir = d
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	commentsPath := filepath.Join(dir, "comments.json")
	ledgerPath := filepath.Join(dir, "ledger.json")

	// 1. The comments snapshot, in the form `unchanged snapshot` writes it.
	snap, err := snapshotComments(repo)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(commentsPath, append(data, '\n'), 0o644); err != nil {
		return nil, err
	}

	// 2. The ledger export. It comes before the entries check so that, without
	// --protocol, the entries check reads the version the opening post
	// declares, the one the audit reads (decision D2 B on PR #123).
	if err := exportLedger(repo, issue, ledgerPath); err != nil {
		return nil, err
	}
	protocol := opt.Protocol
	if protocol == "" {
		p, err := lifecycle.DeclaredProtocol(ledgerPath)
		if err != nil {
			return nil, err
		}
		protocol = p
	}

	// 3. The entries check, on the comments snapshot, exactly as
	// `entries --comments` reads it. Its problems are returned, which is what
	// main prints, and each names its check so a reader can tell the two
	// apart when both fail.
	fmt.Println("== entries ==")
	entryArgs := []string{"--comments", commentsPath, "--issue", strconv.Itoa(issue), "--protocol", string(protocol)}
	if opt.AllowExternalCites {
		entryArgs = append(entryArgs, "--allow-external-cites")
	}
	entryProblems, err := runEntries(entryArgs)
	if err != nil {
		return nil, err
	}
	problems := make([]string, 0, len(entryProblems))
	for _, p := range entryProblems {
		problems = append(problems, "entries: "+p)
	}

	// 4. The audit, which runs even when the entries check failed. Without
	// --protocol it reads the opening post itself, as `lifecycle audit` does.
	fmt.Println("== lifecycle audit ==")
	auditArgs := []string{ledgerPath}
	if opt.Protocol != "" {
		auditArgs = append(auditArgs, "--protocol", string(opt.Protocol))
	}
	if opt.AllowExternalCites {
		auditArgs = append(auditArgs, "--allow-external-cites")
	}
	auditProblems, err := runLifecycleAudit(auditArgs)
	if err != nil {
		return nil, err
	}
	problems = append(problems, auditProblems...)

	if keep != "" {
		fmt.Printf("snapshots kept in %s\n", dir)
	}
	if len(problems) == 0 {
		fmt.Println("cya-check ledger: entries passed, lifecycle audit passed")
	}
	return problems, nil
}

// ownerRepoOK is the ledger command's check that <owner/repo> is one
// repository, made before any network call so a mistyped repository is a usage
// error rather than a gh failure. It is the same check lifecycle.ExportViaGh
// makes (CG123-1).
func ownerRepoOK(s string) bool { return lifecycle.ValidRepository(s) }

// frozenDefault checks the current protocol against its pin, the kept 0.2
// text against Appendix A of the 0.2 PRD and the 0.2 pin (#124), and the
// kept 0.1 text against the 0.1 pin (#65). `frozen` with no arguments and
// `all` both run it.
func frozenDefault() ([]string, error) {
	problems, err := frozen.CheckPinnedMarkers("docs/protocol.md", frozen.CurrentSHA256)
	if err != nil {
		return nil, err
	}
	kept02, err := frozen.CheckPinned("docs/protocol-0.2.md", frozen.PRDPath, frozen.Protocol02SHA256)
	if err != nil {
		return nil, err
	}
	problems = append(problems, kept02...)
	kept, err := frozen.CheckPinnedMarkers("docs/protocol-0.1.md", frozen.Protocol01SHA256)
	if err != nil {
		return nil, err
	}
	return append(problems, kept...), nil
}

func runFrozen(args []string) ([]string, error) {
	switch len(args) {
	case 0:
		return frozenDefault()
	case 2:
		// A pair named on the command line is compared with each other
		// only: the pinned hash belongs to this repository's protocol.
		return frozen.CheckFiles(args[0], args[1])
	default:
		return nil, fmt.Errorf("usage: cya-check frozen [protocol.md] [prd.md]")
	}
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

// denylistStatus says whether the private deny-list was part of a scan, so
// that a clean result never hides that the list was missing (CU43-2).
func denylistStatus(set bool) string {
	if set {
		return "with the deny-list"
	}
	return "CYA_DENYLIST is not set; pattern scan only"
}

func runScan(args []string) ([]string, error) {
	const usage = "usage: cya-check scan [root] | scan --history [root] | scan --github <owner/repo>"
	mode, rest := "files", args
	if len(args) > 0 && strings.HasPrefix(args[0], "--") {
		switch args[0] {
		case "--history":
			mode = "history"
		case "--github":
			mode = "github"
		default:
			return nil, fmt.Errorf("unknown flag %q; %s", args[0], usage)
		}
		rest = args[1:]
	}
	denylist, denylistSet := envDenylist()
	switch mode {
	case "history":
		// Commit metadata and messages on every ref the clone holds.
		root := "."
		if len(rest) > 1 {
			return nil, fmt.Errorf(usage)
		}
		if len(rest) == 1 {
			root = rest[0]
		}
		problems, commits, err := scan.ScanHistory(root, denylist)
		if err != nil {
			return nil, err
		}
		fmt.Printf("%d commits read on every ref the clone holds, git notes left out (%s)\n", commits, denylistStatus(denylistSet))
		return problems, nil
	case "github":
		// Issue, pull request, comment and review text. Uses the
		// network by design, like repostate snapshot; never run in CI.
		if len(rest) != 1 {
			return nil, fmt.Errorf(usage)
		}
		texts, err := scan.GitHubTexts(rest[0], scan.GhAPI)
		if err != nil {
			return nil, err
		}
		fmt.Printf("%d texts read from %s (%s)\n", len(texts), rest[0], denylistStatus(denylistSet))
		return scan.ScanTexts(texts, denylist), nil
	}
	root := "."
	if len(rest) > 1 {
		return nil, fmt.Errorf(usage)
	}
	if len(rest) == 1 {
		root = rest[0]
	}
	files, err := trackedFiles(root)
	if err != nil {
		return nil, err
	}
	return scan.ScanPaths(files, denylist), nil
}

// repostateSnapshotLimit bounds all the gh calls of one repostate snapshot
// (PX59-6). Tests shorten it.
var repostateSnapshotLimit = repostate.DefaultSnapshotLimit

func runRepostate(args []string) ([]string, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("usage: cya-check repostate snapshot <owner/repo> <out.json> | repostate diff <a.json> <b.json> [--allow-comments-on N] [--json out.json]")
	}
	switch args[0] {
	case "snapshot":
		if len(args) != 3 {
			return nil, fmt.Errorf("usage: cya-check repostate snapshot <owner/repo> <out.json>")
		}
		s, err := repostate.SnapshotViaGhWithin(args[1], repostateSnapshotLimit)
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
				if allow != 0 {
					return nil, fmt.Errorf("--allow-comments-on given more than once")
				}
				i++
				if i >= len(rest) {
					return nil, fmt.Errorf("--allow-comments-on needs an issue number")
				}
				n, err := strconv.Atoi(rest[i])
				if err != nil || n < 1 {
					return nil, fmt.Errorf("--allow-comments-on %q: expected a positive issue number", rest[i])
				}
				allow = n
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
		report, err := repostate.Diff(sa, sb, allow)
		if err != nil {
			return nil, err
		}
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
		return nil, fmt.Errorf("usage: cya-check grade <agent-prompt|collect-reviews|verify-claims|decision-brief|entry-types> <key> <reply.md>")
	}
	key, err := os.ReadFile(args[1])
	if err != nil {
		return nil, err
	}
	reply, err := os.ReadFile(args[2])
	if err != nil {
		return nil, err
	}
	p, err := skillgrade.GradeIn(args[0], key, string(reply), filepath.Dir(args[1]))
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

// runSkillzip builds the release zip of skills/ (build) or compares a zip with
// skills/ (check), for the repository at root (default: the current
// directory). The release workflow runs both on the tagged commit (#80).
func runSkillzip(args []string) ([]string, error) {
	const usage = "usage: cya-check skillzip build <out.zip> [root] | skillzip check <zip> [root]"
	if len(args) < 2 || len(args) > 3 {
		return nil, fmt.Errorf(usage)
	}
	root := "."
	if len(args) == 3 {
		root = args[2]
	}
	switch args[0] {
	case "build":
		if err := skillzip.Build(root, args[1]); err != nil {
			return nil, err
		}
		fmt.Printf("wrote %s\n", args[1])
		return nil, nil
	case "check":
		return skillzip.Check(root, args[1])
	}
	return nil, fmt.Errorf(usage)
}

// runPlugin checks the Claude Code plugin marketplace files against skills/
// (#81) for the repository at root (default: the current directory). With
// --tag, it checks instead that a release tag matches the plugin's version;
// the release workflow runs that on the tagged commit.
func runPlugin(args []string) ([]string, error) {
	const usage = "usage: cya-check plugin [root] | plugin --tag <vX.Y.Z> [root]"
	if len(args) >= 1 && args[0] == "--tag" {
		if len(args) < 2 || len(args) > 3 {
			return nil, fmt.Errorf(usage)
		}
		root := "."
		if len(args) == 3 {
			root = args[2]
		}
		return plugin.CheckVersion(root, args[1])
	}
	if len(args) > 1 {
		return nil, fmt.Errorf(usage)
	}
	root := "."
	if len(args) == 1 {
		root = args[0]
	}
	return plugin.Check(root, plugin.Drafts)
}

// runPluginpkg builds or checks the plugin directory package (#138).
func runPluginpkg(args []string) ([]string, error) {
	const usage = "usage: cya-check pluginpkg build <dir> [root] | pluginpkg check <dir> [root]"
	if len(args) < 2 || len(args) > 3 {
		return nil, fmt.Errorf(usage)
	}
	root := "."
	if len(args) == 3 {
		root = args[2]
	}
	switch args[0] {
	case "build":
		if err := pluginpkg.Build(root, args[1]); err != nil {
			return nil, err
		}
		fmt.Println("wrote", args[1])
		return nil, nil
	case "check":
		return pluginpkg.Check(root, args[1])
	}
	return nil, fmt.Errorf(usage)
}

// checkPluginpkgDefault builds the package in a temporary folder and checks
// it, so that a pull request that would break the next release fails.
func checkPluginpkgDefault(root string) ([]string, error) {
	tmp, err := os.MkdirTemp("", "cya-pluginpkg")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	dir := filepath.Join(tmp, "package")
	if err := pluginpkg.Build(root, dir); err != nil {
		return []string{err.Error()}, nil
	}
	return pluginpkg.Check(root, dir)
}
