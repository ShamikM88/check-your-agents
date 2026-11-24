package lifecycle

import (
	"strings"
	"testing"
)

// Issue #66: the audit reads a ledger's protocol version from its opening
// post, refuses a value it does not know, and states the version and where
// it came from in its report.

// protocolOpeningPost builds an opening post that declares the stale
// interval and, when field is not empty, one more field.
func protocolOpeningPost(field string) string {
	body := "- **Stale interval:** 24 hours.\n"
	if field != "" {
		body += field + "\n"
	}
	return body
}

// protocolAudit audits one snapshot whose opening post is body.
func protocolAudit(t *testing.T, body string) (*AuditReport, error) {
	t.Helper()
	claim := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	s := reviewSnapshot(claim)
	s.IssueBody = &body
	return AuditSnapshot(s, AuditOptions{})
}

// The version comes from the opening post's Protocol version field; a
// ledger that declares none is checked as 0.1, and the report says which.
func TestProtocolFromOpeningPost(t *testing.T) {
	for _, tc := range []struct{ name, field, want string }{
		{"declared 0.2", "- **Protocol version:** 0.2", "Protocol: 0.2 (source: opening post)"},
		{"declared 0.1", "- **Protocol version:** 0.1", "Protocol: 0.1 (source: opening post)"},
		{"absent", "", "Protocol: 0.1 (source: default)"},
		{"inside a fence", "```md\n- **Protocol version:** 0.2\n```", "Protocol: 0.1 (source: default)"},
		{"nested list item", "- Examples:\n  - **Protocol version:** 0.2", "Protocol: 0.1 (source: default)"},
		{"inside a quote", "> - **Protocol version:** 0.2", "Protocol: 0.1 (source: default)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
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

// An opening post that declares a version the checks do not know is an
// error, and the error names the value.
func TestProtocolOpeningPostRefusesUnknownValues(t *testing.T) {
	for _, value := range []string{"0.9", "0.2.0", "one"} {
		t.Run(value, func(t *testing.T) {
			_, err := protocolAudit(t, protocolOpeningPost("- **Protocol version:** "+value))
			if err == nil || !strings.Contains(err.Error(), value) {
				t.Fatalf("want an error naming %q, got %v", value, err)
			}
		})
	}
}

// The opening post declares the version once. A second top-level
// declaration is an error, as it is for the stale interval.
func TestProtocolOpeningPostDeclaredOnce(t *testing.T) {
	_, err := protocolAudit(t, protocolOpeningPost("- **Protocol version:** 0.1\n- **Protocol version:** 0.2"))
	if err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Fatalf("want a duplicate-declaration error, got %v", err)
	}
}

// The --protocol flag wins over the opening post, as --stale-interval does,
// and the report names the flag as the source (decision 2 on #66).
func TestProtocolFlagOverridesTheOpeningPost(t *testing.T) {
	body := protocolOpeningPost("- **Protocol version:** 0.1")
	claim := reviewClaim(round2FirstID, round2FirstAt, round2Task, "Agent A", "Model 1", "", 101)
	s := reviewSnapshot(claim)
	s.IssueBody = &body
	r, err := AuditSnapshot(s, AuditOptions{Protocol: "0.2"})
	if err != nil {
		t.Fatalf("AuditSnapshot: %v", err)
	}
	if r.Protocol != "0.2" || r.ProtocolSource != "--protocol" {
		t.Errorf("got %s (%s), want 0.2 (--protocol)", r.Protocol, r.ProtocolSource)
	}
	if !strings.Contains(r.Text(), "Protocol: 0.2 (source: --protocol)") {
		t.Errorf("the report must name the flag:\n%s", r.Text())
	}
}
