package main

import (
	"strings"
	"testing"
)

// Review round 1 of PR #70.

// CG70-1: a repeated --protocol is refused in all three commands, whether
// the values agree or not.
func TestProtocolFlagRefusesARepeat(t *testing.T) {
	for _, second := range []string{"0.1", "0.2"} {
		t.Run("entries "+second, func(t *testing.T) {
			_, err := runEntries([]string{protocolLedgerFile(t), "--protocol", "0.1", "--protocol", second})
			if err == nil || !strings.Contains(err.Error(), "only once") {
				t.Fatalf("want a repeat error, got %v", err)
			}
		})
		t.Run("lifecycle "+second, func(t *testing.T) {
			_, err := runLifecycle([]string{protocolLedgerFile(t), protocolExpectedFile(t), "--protocol", "0.1", "--protocol", second})
			if err == nil || !strings.Contains(err.Error(), "only once") {
				t.Fatalf("want a repeat error, got %v", err)
			}
		})
		t.Run("audit "+second, func(t *testing.T) {
			_, err := runLifecycleAudit([]string{protocolSnapshotFile(t, ""), "--protocol", "0.1", "--protocol", second})
			if err == nil || !strings.Contains(err.Error(), "only once") {
				t.Fatalf("want a repeat error, got %v", err)
			}
		})
	}
}

// CG70-1: an empty --protocol is refused by lifecycle too.
func TestProtocolFlagLifecycleRefusesAnEmptyValue(t *testing.T) {
	_, err := runLifecycle([]string{protocolLedgerFile(t), protocolExpectedFile(t), "--protocol", ""})
	if err == nil || !strings.Contains(err.Error(), `""`) {
		t.Fatalf(`want an error naming the empty value, got %v`, err)
	}
}

// CG70-1: the documented positions. entries and lifecycle take the flag
// before or after their paths; the audit takes it after the snapshot path.
func TestProtocolFlagPositions(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(t *testing.T) error
	}{
		{"entries flag last", func(t *testing.T) error {
			_, err := runEntries([]string{protocolLedgerFile(t), "--protocol", "0.2"})
			return err
		}},
		{"entries flag first", func(t *testing.T) error {
			_, err := runEntries([]string{"--protocol", "0.2", protocolLedgerFile(t)})
			return err
		}},
		{"lifecycle flag between the paths", func(t *testing.T) error {
			_, err := runLifecycle([]string{protocolLedgerFile(t), "--protocol", "0.2", protocolExpectedFile(t)})
			return err
		}},
		{"lifecycle flag last", func(t *testing.T) error {
			_, err := runLifecycle([]string{protocolLedgerFile(t), protocolExpectedFile(t), "--protocol", "0.2"})
			return err
		}},
		{"audit flag after the snapshot", func(t *testing.T) error {
			_, err := runLifecycleAudit([]string{protocolSnapshotFile(t, ""), "--protocol", "0.2"})
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(t); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
		})
	}
}

// PX70-3: a flag before lifecycle's subcommand, or before the audit's
// snapshot path, is refused with the usage line, not read as a path.
func TestProtocolFlagBeforeTheSubcommandIsRefused(t *testing.T) {
	_, err := runLifecycle([]string{"--protocol", "0.2", "audit", protocolSnapshotFile(t, "")})
	if err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatalf("lifecycle --protocol 0.2 audit: want the usage line, got %v", err)
	}
	_, err = runLifecycleAudit([]string{"--protocol", "0.2", protocolSnapshotFile(t, "")})
	if err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatalf("lifecycle audit --protocol 0.2 <snapshot>: want the usage line, got %v", err)
	}
}
