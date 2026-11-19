package entry

import "testing"

// Review round 1 of PR #52: pairs that name different models fail E4, pairs
// that name the same model pass, and the two limits the maintainer accepted
// on #51 behave as documented.
func TestEntry_E4_ModelReview1(t *testing.T) {
	for _, c := range []struct {
		name, heading, field string
		ok                   bool
	}{
		// CU52-1, CG52-1, PX52-1: a dropped leading word must leave the
		// model family on both sides.
		{"family lost", "Claude Code (Opus 5.5)", "Claude Code, model 5.5", false},
		{"family lost, the other side", "Claude Code (5.5)", "Claude Code, model Sonnet 5.5", false},
		{"maker and family lost", "Perplexity (GPT-6.2)", "Perplexity, model 6.2", false},
		// PX52-2, CG52-1: a variant is a separate word.
		{"letters attached to a version", "ChatGPT (GPT-4)", "ChatGPT, model GPT-4o", false},
		{"one letter attached", "Perplexity (GPT-6.2)", "Perplexity, model GPT-6.2a", false},
		{"variant word with a number", "Perplexity (GPT-6.2)", "Perplexity, model GPT-6.2 Sol 2", false},
		// CG52-2, PX52-4: only spaces, dots and dashes are ignored.
		{"slash and underscore", "ChatGPT (GPT-6.2)", "ChatGPT, model GPT/6_2", false},
		{"slash in the heading", "ChatGPT (GPT/6.2)", "ChatGPT, model GPT-6.2 (self-declared)", false},
		{"zero-width space", "ChatGPT (GPT-6.2)", "ChatGPT, model GPT​6.2", false},
		{"superscript", "Test Product (Atlas 2)", "Test Product, model Atlas 2²", false},
		// PX52-6: the model is declared as ", model X" right after the
		// product.
		{"submodel", "Perplexity (GPT-6.2 Sol)", "Perplexity, submodel GPT-6.2 Sol", false},
		{"model in a parenthesis", "Perplexity (GPT-6.2 Sol)", "Perplexity (previous model GPT-6.2 Sol)", false},
		{"model later in the field", "Perplexity (GPT-6.2 Sol)", "Perplexity, run on model GPT-6.2 Sol", false},
		// CG52-4: the product match stops at a word boundary.
		{"product prefix", "PM (a person)", "PMX, a person", false},
		// PX52-5: Unicode case folding.
		{"Greek final sigma", "Test Product (Σ-6)", "Test Product, model ς-6", true},
		// PX52-3, decision 3B: letters split by a space, dot or dash.
		{"split letters", "Test Product (DeepSeek V3)", "Test Product, model Deep Seek V3", true},
		{"dotted letters", "ChatGPT (GPT-6.2)", "ChatGPT, model G.P.T-6.2", true},
		// Decisions 1A and 2A on #51: accepted limits, documented.
		{"wrong maker's word (limit)", "Claude Code (Sonnet 5.5)", "Claude Code, model OpenAI Sonnet 5.5", true},
		{"variant that is another family (limit)", "Perplexity (GPT-6.2)", "Perplexity, model GPT-6.2 Opus", true},
	} {
		got := !hasRule(Check(claimWithActor(c.heading, c.field), Options{}), "E4")
		if got != c.ok {
			t.Errorf("%s: heading %q, Actor %q: E4 passes = %v, want %v", c.name, c.heading, c.field, got, c.ok)
		}
	}
}
