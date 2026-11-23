package repostate

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// PX59-15/CG59-5: a non-timeout GraphQL process failure keeps its exit status.
func TestRoundThree_GhExitError(t *testing.T) {
	// The fake serves REST and exits 2 with a diagnostic on GraphQL.
	useFakeGh(t, rawREST(`[{"number":8,"node_id":"I8","assignees":[],"milestone":null}]`, `[]`))
	snapshot, err := SnapshotViaGh(fixtureRepo)
	if snapshot != nil || err == nil || !strings.Contains(err.Error(), "gh api graphql") ||
		!strings.Contains(err.Error(), "invalid synthetic gh invocation") {
		t.Fatalf("want the synthetic GraphQL failure and no snapshot, got %+v, %v", snapshot, err)
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 {
		t.Fatalf("want a wrapped *exec.ExitError with status 2, got %v", err)
	}
}
