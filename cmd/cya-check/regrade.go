package main

import (
	"fmt"
	"strings"

	"github.com/ShamikM88/check-your-agents/internal/regrade"
)

// runRegrade grades all registered runs for a manifest-defined set.
func runRegrade(args []string) ([]string, error) {
	const usage = "usage: cya-check regrade <set> <runs-dir> [--manifest <results/regrade/sets.json>] [--protocol 0.1|0.2|0.3] [--write]"
	if len(args) < 2 {
		return nil, fmt.Errorf(usage)
	}
	opt := regrade.Options{SetName: args[0], RunsDir: args[1]}
	seen := map[string]bool{}
	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "--write", "--protocol", "--manifest":
			flag := args[i]
			if seen[flag] {
				return nil, fmt.Errorf("%s may be supplied only once", flag)
			}
			seen[flag] = true
			if flag == "--write" {
				opt.Write = true
				continue
			}
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return nil, fmt.Errorf("%s needs a value; %s", flag, usage)
			}
			i++
			if flag == "--protocol" {
				opt.Protocol = args[i]
			} else {
				opt.ManifestPath = args[i]
			}
		default:
			return nil, fmt.Errorf("unknown regrade option %q; %s", args[i], usage)
		}
	}
	report, err := regrade.Run(opt)
	if err != nil {
		return nil, err
	}
	for _, run := range report.Runs {
		state := "PASS"
		if !run.Passed {
			state = "FAIL"
		}
		fmt.Printf("%s %s\n", state, run.Directory)
		for _, problem := range run.Problems {
			fmt.Printf("  %s\n", problem)
		}
		for _, advisory := range run.Advisories {
			fmt.Printf("  advisory: %s\n", advisory)
		}
	}
	for _, path := range report.Wrote {
		fmt.Printf("wrote %s\n", path)
	}
	if report.Passed {
		fmt.Println("regrade: PASS")
	} else {
		fmt.Println("regrade: FAIL")
	}
	if report.Passed {
		return nil, nil
	}
	return []string{fmt.Sprintf("regrade set %s failed (%d problem(s))", opt.SetName, len(report.Problems))}, nil
}
