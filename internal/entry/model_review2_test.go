package entry

import "testing"

// Review round 2 of PR #52: three fixes, and the four limits the
// maintainer accepted on #51 behave as documented.
func TestEntry_E4_ModelReview2(t *testing.T) {
	for _, c := range []struct {
		name, heading, field string
		ok                   bool
	}{
		// PX52-7: when a maker's word is left out, the family must start
		// what is left on both sides; a variant word or a letter attached
		// to the version is not the family.
		{"variant word for a lost family", "Perplexity (GPT-6.2 Sol)", "Perplexity, model 6.2 Sol", false},
		{"attached letter for a lost family", "ChatGPT (GPT-4o)", "ChatGPT, model 4o", false},
		{"the family kept", "Claude Code (Sonnet 5.5)", "Claude Code, model claude-sonnet-5-5", true},
		// PX52-10: any Unicode space or dash separates, as a space or a
		// dash does; a format character such as a zero-width space does
		// not (tested in round 1).
		{"non-breaking space", "Test Product (DeepSeek V3)", "Test Product, model DeepSeek V3", true},
		{"non-breaking hyphen", "Perplexity (GPT-6.2)", "Perplexity, model GPT‑6.2", true},
		{"en dash", "Perplexity (GPT-6.2)", "Perplexity, model GPT–6.2", true},
		// PX52-13: a variant needs a model with a letter or digit before it.
		{"punctuation-only model plus a variant", "Test Product (+)", "Test Product, model + Sol", false},
		// Accepted limits (#51, comment 7024234702).
		{"split letters with a variant (limit)", "Test Product (DeepSeek V3)", "Test Product, model Deep Seek V3 Max", false},
		{"version written as words (limit)", "Test Product (Atlas 2)", "Test Product, model Atlas 2 Revision IV", true},
	} {
		got := !hasRule(Check(claimWithActor(c.heading, c.field), Options{}), "E4")
		if got != c.ok {
			t.Errorf("%s: heading %q, Actor %q: E4 passes = %v, want %v", c.name, c.heading, c.field, got, c.ok)
		}
	}
}
