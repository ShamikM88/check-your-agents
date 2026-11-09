// Package lifecycle computes the state of every claim in an exported ledger
// and compares it with an expected-state file (format v1).
package lifecycle

import (
	"github.com/ShamikM88/check-your-agents/internal/entry"
)

// Expected is the expected-state file, format v1.
type Expected struct {
	Format        int               `json:"format"`
	AsOf          string            `json:"as_of"`
	StaleInterval string            `json:"stale_interval"`
	Claims        map[string]string `json:"claims"`
	StaleResults  []string          `json:"stale_results"`
	Decisions     map[string][]string `json:"decisions"`
}

// Compute returns the state of every claim (open, released, closed,
// superseded or stale), the stale results (assertions "<entry ID>#<n>" whose
// OUTCOME head commit is older than a later entry's head commit for the same
// task and that no CHECK carries forward), and the finding IDs each DECISION
// covers.
func Compute(entries []entry.Entry, asOf, staleInterval string) (claims map[string]string, staleResults []string, decisions map[string][]string) {
	return nil, nil, nil // TODO: implement (build commit)
}

// Compare computes the state from entries and returns every difference from
// exp. An empty slice means the ledger matches the expected state.
func Compare(entries []entry.Entry, exp *Expected) []string {
	return nil // TODO: implement (build commit)
}

// CheckFile reads the ledger and the expected-state file and returns the
// differences, if any.
func CheckFile(ledgerPath, expectedPath string) ([]string, error) {
	return nil, nil // TODO: implement (build commit)
}
