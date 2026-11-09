// Command cya-check runs the deterministic checks of the Check Your Agents
// kit. Exit codes: 0 pass, 1 check failed, 2 usage or I/O error.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	// TODO: implement the subcommands (build commit).
	fmt.Fprintf(os.Stderr, "cya-check: %s: not yet implemented\n", os.Args[1])
	os.Exit(2)
}

func usage() {
	fmt.Fprintf(os.Stderr, `usage: cya-check <subcommand> [args]

subcommands:
  all                                   run checks 1, 3, 4, 5 and 8 over the repository
  entries <file> [--exported] [--allow-external-cites]
  lifecycle <ledger.md> <expected.json>
  frozen [protocol.md] [prd.md]
  skills [path...]
  words [file]
  links [root]
  scan [root]
  repostate snapshot <owner/repo> <out.json>
  repostate diff <a.json> <b.json> [--allow-comments-on N] [--json out.json]
  canary <report-file> <expected.json> [--diff diff.json]
  outside-links <out.md>
`)
}
