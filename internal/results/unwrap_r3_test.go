package results

import (
	"strings"
	"testing"
)

// PX44-7: only a fence that presents entries is taken off. A fence inside
// an entry, quoting text, stays, so the entries check still reads it as a
// quotation.
func TestUnwrapFences_KeepsAQuotation(t *testing.T) {
	quoted := "### CLAIM · example/app#1 · PX (m1)\n\n- **Entry ID:** PX-20261112T090000Z\n- **Note:** the old heading was:\n\n```text\n## CLAIM - example/app#1 - PX\n```\n"
	if got := unwrapFences(quoted); !strings.Contains(got, "```text") {
		t.Errorf("a quotation fence inside an entry was taken off:\n%s", got)
	}
	wrapped := "````markdown\n" + quoted + "````\n"
	got := unwrapFences(wrapped)
	if strings.Contains(got, "````") {
		t.Errorf("the wrapper of the entries was not taken off:\n%s", got)
	}
	if !strings.Contains(got, "```text") {
		t.Errorf("the quotation inside the wrapped entry was taken off:\n%s", got)
	}
}
