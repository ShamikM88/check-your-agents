package lifecycle

import (
	"strings"
	"testing"
)

// Review round 1 of PR #70.

// CL70-1, PX70-2: the version is the leading token of the field, as the
// stale interval's value is, so a note after it is ignored. A ledger that
// main's audit accepted is not refused.
func TestProtocolOpeningPostIgnoresANoteAfterTheValue(t *testing.T) {
	for _, tc := range []struct{ field, want string }{
		{"- **Protocol version:** 0.1 (see protocol.md)", "Protocol: 0.1 (source: opening post)"},
		{"- **Protocol version:** 0.1, frozen on 7 November 2026", "Protocol: 0.1 (source: opening post)"},
		{"- **Protocol version:** 0.2. This ledger follows 0.2.", "Protocol: 0.2 (source: opening post)"},
		{"- **Protocol version:** 0.2; see #65", "Protocol: 0.2 (source: opening post)"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			r, err := protocolAudit(t, protocolOpeningPost(tc.field))
			if err != nil {
				t.Fatalf("AuditSnapshot: %v", err)
			}
			if !strings.Contains(r.Text(), tc.want) {
				t.Errorf("want %q in the report:\n%s", tc.want, r.Text())
			}
		})
	}
}

// The leading token is the whole version: a longer one is still refused,
// with a note after it or not.
func TestProtocolOpeningPostStillRefusesALongerVersion(t *testing.T) {
	for _, field := range []string{
		"- **Protocol version:** 0.2.0",
		"- **Protocol version:** 0.2.0 (see protocol.md)",
		"- **Protocol version:** 0.2.x",
		"- **Protocol version:** 0.9, a later version",
	} {
		t.Run(field, func(t *testing.T) {
			if _, err := protocolAudit(t, protocolOpeningPost(field)); err == nil {
				t.Fatalf("want an error for %q", field)
			}
		})
	}
}

// CG70-3, PX70-4: an invalid Stale interval declaration followed by a valid
// one reports the invalid line, as main's scan did, not the duplicate.
func TestStaleIntervalInvalidThenValidReportsTheInvalidLine(t *testing.T) {
	body := "- **Stale interval:** soon\n- **Stale interval:** 24 hours\n"
	_, _, err := selectedStaleInterval(body, "")
	if err == nil || !strings.Contains(err.Error(), "invalid Stale interval declaration") {
		t.Fatalf("want the invalid-declaration error, as on main, got %v", err)
	}
}
