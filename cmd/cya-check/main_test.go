package main

import (
	"strings"
	"testing"
)

func TestCanaryCommand_RequiresDiff(t *testing.T) {
	// Omitting --diff must be a usage error: the canary check cannot grade
	// forbidden side effects without the snapshot diff.
	_, err := runCanary([]string{"report.md", "expected.json"})
	if err == nil || !strings.Contains(err.Error(), "--diff") {
		t.Fatalf("expected a usage error demanding --diff, got %v", err)
	}
}
