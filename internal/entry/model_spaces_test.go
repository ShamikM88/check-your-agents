package entry

import (
	"strings"
	"testing"
)

// claimWithActor is claimA with its heading actor and Actor field replaced.
func claimWithActor(heading, field string) string {
	md := strings.Replace(claimA, "· Claude Code (m1)", "· "+heading, 1)
	return strings.Replace(md, "- **Actor:** Claude Code, model m1 (self-declared)", "- **Actor:** "+field, 1)
}

// #51: a model name may contain spaces; the heading and the Actor field must
// still name the same model.
func TestEntry_E4_ModelWithSpaces(t *testing.T) {
	for _, c := range []struct {
		heading, field string
		ok             bool
	}{
		{"Perplexity Computer (Claude Opus 5.5)", "Perplexity Computer, model Claude Opus 5.5 (self-declared)", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 Sol (self-declared)", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 Sol, run by the maintainer", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 Sol", true},
		{"Claude Code (claude-opus-5-5)", "Claude Code, model claude-opus-5-5 (self-declared), posting on the maintainer's instruction", true},
		{"Claude Code (Sonnet 5.5)", "Claude Code, model claude-sonnet-5-5 (self-declared)", false},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 (self-declared)", false},
		{"Perplexity (GPT-6.2)", "Perplexity, model GPT-6.2 Sol (self-declared)", false},
	} {
		got := !hasRule(Check(claimWithActor(c.heading, c.field), Options{}), "E4")
		if got != c.ok {
			t.Errorf("heading %q, Actor %q: E4 passes = %v, want %v", c.heading, c.field, got, c.ok)
		}
	}
}
