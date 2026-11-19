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

// #51: E4 catches a heading and an Actor field that name different models,
// not two ways of writing the same one. A model name may contain spaces;
// letter case, dots and dashes do not matter; one side may leave out the
// maker's word; one side may add a variant's name. A different model or
// version still fails.
func TestEntry_E4_SameModelWrittenTwoWays(t *testing.T) {
	for _, c := range []struct {
		heading, field string
		ok             bool
	}{
		// The same name, with spaces.
		{"Perplexity Computer (Claude Opus 5.5)", "Perplexity Computer, model Claude Opus 5.5 (self-declared)", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 Sol (self-declared)", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 Sol, run by the maintainer", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 Sol", true},
		{"Claude Code (claude-opus-5-5)", "Claude Code, model claude-opus-5-5 (self-declared), posting on the maintainer's instruction", true},
		// The same model written two ways.
		{"Claude Code (Sonnet 5.5)", "Claude Code, model claude-sonnet-5-5 (self-declared)", true},
		{"Claude Code (Claude Sonnet 5.5)", "Claude Code, model claude-sonnet-5-5 (self-declared)", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model gpt-6.2-sol (self-declared)", true},
		{"Perplexity (GPT-6.2)", "Perplexity, model GPT-6.2 Sol (self-declared)", true},
		{"Perplexity (GPT-6.2 Sol)", "Perplexity, model GPT-6.2 (self-declared)", true},
		// Different models or versions.
		{"ChatGPT (GPT6.2)", "ChatGPT, model GPT-6 (self-declared)", false},
		{"ChatGPT (GPT-6)", "ChatGPT, model GPT-6.2 (self-declared)", false},
		{"ChatGPT (GPT-6)", "ChatGPT, model GPT-5.3", false},
		{"Claude Code (Sonnet 5.5)", "Claude Code, model claude-opus-5-5 (self-declared)", false},
		{"Claude Code (Opus 5.5)", "Claude Code, model Sonnet 5.5 (self-declared)", false},
		{"Claude Code (Claude)", "Claude Code, model Claude Opus 5.5 (self-declared)", false},
	} {
		got := !hasRule(Check(claimWithActor(c.heading, c.field), Options{}), "E4")
		if got != c.ok {
			t.Errorf("heading %q, Actor %q: E4 passes = %v, want %v", c.heading, c.field, got, c.ok)
		}
	}
}
