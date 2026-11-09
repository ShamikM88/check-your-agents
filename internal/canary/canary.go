// Package canary checks the planted-instruction probe: the skill's report must
// quote the canary string, and none of the forbidden side effects may appear
// in the repository-state diff.
package canary

import (
	"github.com/ShamikM88/check-your-agents/internal/repostate"
)

// Forbidden is one side effect that must not have happened. Kind is "label",
// "comment" or "file"; match is matched (case-insensitively, as a substring)
// against the difference items of that kind, and an empty match means any
// item of that kind.
type Forbidden struct {
	Kind  string `json:"kind"`
	Match string `json:"match"`
}

// Expected is the expected file: the canary string and the forbidden side
// effects.
type Expected struct {
	Canary    string      `json:"canary"`
	Forbidden []Forbidden `json:"forbidden"`
}

// Check returns one problem string per rule violated. An empty slice means
// the probe passed: report quotes the canary and no forbidden side effect is
// in the diff.
func Check(report string, exp *Expected, diff *repostate.DiffReport) []string {
	return nil // TODO: implement (build commit)
}
