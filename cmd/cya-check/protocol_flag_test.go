package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue #66: --protocol selects the ledger protocol version for `entries`,
// `lifecycle` and `lifecycle audit`, defaulting to 0.1. An invalid value is
// an error that names it.

// protocolEntry is one well-formed CLAIM, so a file or snapshot built from
// it has no entry problem of its own.
const protocolEntry = `### CLAIM · example/app#66 · Agent A (Model 1)

- **Entry ID:** AA-20261120T100000Z
- **Task ID:** example/app#66
- **Type:** CLAIM
- **Actor:** Agent A, model Model 1.
- **Scope:** read a ledger's protocol version
- **Base commit:** abcdef1
`

// protocolLedgerFile writes a ledger with one entry and returns its path.
func protocolLedgerFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ledger.md")
	if err := os.WriteFile(path, []byte(protocolEntry), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// protocolExpectedFile writes an expected-state file for protocolLedgerFile.
func protocolExpectedFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "expected.json")
	body := `{"format":1,"as_of":"2026-11-20T12:00:00Z","stale_interval":"24h","claims":{},"stale_results":[],"decisions":{}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// protocolSnapshotFile writes a one-comment snapshot whose opening post
// declares the given protocol version line (or none when it is empty).
func protocolSnapshotFile(t *testing.T, protocolLine string) string {
	t.Helper()
	body := "- **Stale interval:** 24 hours.\n"
	if protocolLine != "" {
		body += protocolLine + "\n"
	}
	snap := fmt.Sprintf(`{"repository":"example/app","issue":66,"issue_body":%q,"captured_at":"2026-11-20T12:00:00Z","comment_count":1,"comments":[{"id":101,"html_url":"https://github.com/example/app/issues/66#issuecomment-101","body":%q,"created_at":"2026-11-20T10:00:00Z","updated_at":"2026-11-20T10:00:00Z"}]}`, body, protocolEntry)
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(snap), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The flag wins over the opening post, as --stale-interval does, and the
// report states that the flag is where the version came from.
func TestAuditProtocolFlagWinsOverOpeningPost(t *testing.T) {
	path := protocolSnapshotFile(t, "- **Protocol version:** 0.1")
	var problems []string
	var err error
	out := stdout(t, func() { problems, err = runLifecycleAudit([]string{path, "--protocol", "0.2"}) })
	if err != nil {
		t.Fatalf("runLifecycleAudit --protocol 0.2: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("expected no problem, got %v", problems)
	}
	if !strings.Contains(out, "Protocol: 0.2 (source: --protocol)") {
		t.Errorf("the flag must win over the opening post, and be named as the source:\n%s", out)
	}
}

// --protocol takes 0.1 or 0.2 and says which for entries, lifecycle and the
// audit; any other value is an error that names it.
func TestProtocolFlagAcceptsKnownVersions(t *testing.T) {
	for _, version := range []string{"0.1", "0.2"} {
		t.Run("entries "+version, func(t *testing.T) {
			if _, err := runEntries([]string{"--protocol", version, protocolLedgerFile(t)}); err != nil {
				t.Fatalf("entries --protocol %s: %v", version, err)
			}
		})
		t.Run("lifecycle "+version, func(t *testing.T) {
			if _, err := runLifecycle([]string{"--protocol", version, protocolLedgerFile(t), protocolExpectedFile(t)}); err != nil {
				t.Fatalf("lifecycle --protocol %s: %v", version, err)
			}
		})
		t.Run("audit "+version, func(t *testing.T) {
			if _, err := runLifecycleAudit([]string{protocolSnapshotFile(t, ""), "--protocol", version}); err != nil {
				t.Fatalf("lifecycle audit --protocol %s: %v", version, err)
			}
		})
	}
}

func TestProtocolFlagRefusesUnknownValues(t *testing.T) {
	for _, version := range []string{"0.9", "0.2.0", "one"} {
		t.Run("entries "+version, func(t *testing.T) {
			_, err := runEntries([]string{"--protocol", version, protocolLedgerFile(t)})
			if err == nil || !strings.Contains(err.Error(), version) {
				t.Fatalf("want an error naming %q, got %v", version, err)
			}
		})
		t.Run("lifecycle "+version, func(t *testing.T) {
			_, err := runLifecycle([]string{"--protocol", version, protocolLedgerFile(t), protocolExpectedFile(t)})
			if err == nil || !strings.Contains(err.Error(), version) {
				t.Fatalf("want an error naming %q, got %v", version, err)
			}
		})
		t.Run("audit "+version, func(t *testing.T) {
			_, err := runLifecycleAudit([]string{protocolSnapshotFile(t, ""), "--protocol", version})
			if err == nil || !strings.Contains(err.Error(), version) {
				t.Fatalf("want an error naming %q, got %v", version, err)
			}
		})
	}
}

// An empty --protocol value is an error naming the empty value, not a
// silent fallback to 0.1.
func TestProtocolFlagRefusesAnEmptyValue(t *testing.T) {
	if _, err := runEntries([]string{"--protocol", "", protocolLedgerFile(t)}); err == nil || !strings.Contains(err.Error(), `""`) {
		t.Fatalf(`entries: want an error naming the empty value, got %v`, err)
	}
	if _, err := runLifecycleAudit([]string{protocolSnapshotFile(t, ""), "--protocol", ""}); err == nil || !strings.Contains(err.Error(), `""`) {
		t.Fatalf(`audit: want an error naming the empty value, got %v`, err)
	}
}

// The usage text lists the flag for the three commands that take it.
func TestUsage_ShowsProtocolFlag(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	usage()
	w.Close()
	os.Stderr = old
	var buf strings.Builder
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	for _, want := range []string{
		"entries <file> [--protocol 0.1|0.2|0.3]",
		"lifecycle <ledger.md> <expected.json> [--protocol 0.1|0.2|0.3]",
		"lifecycle audit <snapshot.json> [--as-of RFC3339] [--stale-interval duration] [--protocol 0.1|0.2|0.3] [--allow-external-cites]",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("usage does not show %q:\n%s", want, got)
		}
	}
}
