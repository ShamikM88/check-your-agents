package main

import (
	"io"
	"os"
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

func TestUsage_ShowsMandatoryDiff(t *testing.T) {
	// The top-level usage must agree with runCanary: --diff is mandatory,
	// not optional.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	old := os.Stderr
	os.Stderr = w
	usage()
	w.Close()
	os.Stderr = old
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read usage output: %v", err)
	}
	got := string(b)
	if strings.Contains(got, "[--diff") {
		t.Errorf("usage still shows --diff as optional: %q", got)
	}
	if !strings.Contains(got, "--diff <diff.json>") {
		t.Errorf("usage does not show the mandatory --diff <diff.json>: %q", got)
	}
}
