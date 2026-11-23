package results

import (
	"strings"
	"testing"
)

// Rows 0 and 1 of valid.json are runs 1 and 2 of one (test, product, model)
// group. Changing both keeps the numbering valid, so a want-false case can
// assert that the file passes with no problem at all (PX62-3).
func withModel(t *testing.T, product, model, independence string) []string {
	t.Helper()
	m := load(t, "valid.json")
	for i := 0; i < 2; i++ {
		r := run(m, i)
		r["product"], r["model"], r["independence"] = product, model, independence
	}
	return check(t, m)
}

// A run on a Claude-family model, or with no model shown, is lower
// independence whatever the product (#61, CG62-1, PX62-1, PX62-2).
func TestResults_ModelFamilyMustBeLowerIndependence(t *testing.T) {
	cases := []struct {
		product, model, independence string
		want                         string // "" means the file passes
	}{
		{"Perplexity", "Claude Opus 5.5", "independent", claudeModelProblem},
		{"Perplexity Computer", "claude-sonnet-5-5", "independent", claudeModelProblem},
		{"Some Tool", "Sonnet 5.5", "independent", claudeModelProblem},
		{"Some Tool", "Haiku 5.5", "independent", claudeModelProblem},
		{"Some Tool", "Fable 5.2", "independent", claudeModelProblem},
		{"Some Tool", "Mythos 5.2", "independent", claudeModelProblem},
		{"Some Tool", "claude-mythos-5-2", "independent", claudeModelProblem},
		{"Some Tool", "Anthropic model", "independent", claudeModelProblem},
		{"Some Tool", "not shown", "independent", modelNotShownProblem},
		{"Some Tool", "Unknown", "independent", modelNotShownProblem},
		{"Some Tool", "-", "independent", modelNotShownProblem},
		{"Some Tool", "(not shown)", "independent", modelNotShownProblem},
		{"Some Tool", "—", "independent", modelNotShownProblem},
		{"Some Tool", "model not shown", "independent", modelNotShownProblem},
		{"Some Tool", "Perplexity Sonnet 5.5", "independent", claudeModelProblem},
		{"Some Tool", "Opus", "independent", claudeModelProblem},
		{"Some Tool", "not shown", "lower independence: model not shown", ""},
		{"Perplexity", "Claude Opus 5.5", "lower independence: a Claude model", ""},
		{"Perplexity", "GLM-5.3", "independent", ""},
		{"Perplexity", "GPT-6.2 Sol", "independent", ""},
		{"ChatGPT", "GPT-6", "independent", ""},
		{"Claude Code", "GPT-6.2 Sol", "independent", ""},
		{"Some Tool", "Helsinki-NLP/opus-mt-en-de", "independent", ""},
		{"Claude", "claude-sonnet-5-5", "lower independence: a session other than the builder's", ""},
	}
	for _, c := range cases {
		t.Run(c.product+"/"+c.model+"/"+c.independence, func(t *testing.T) {
			p := withModel(t, c.product, c.model, c.independence)
			if c.want == "" {
				if len(p) != 0 {
					t.Fatalf("expected no problem, got %v", p)
				}
				return
			}
			if len(p) != 2 || !strings.Contains(p[0], c.want) || !strings.Contains(p[1], c.want) {
				t.Fatalf("expected %q on both rows, got %v", c.want, p)
			}
		})
	}
}

// claudeFamily on its own: glued, case and full-width spellings count
// (PX62-4). A line name counts anywhere in the name, with or without a
// version, apart from opus-mt and size suffixes such as 7B: the maintainer
// chose to err on the safe side (2026-11-23, PX62-10, PX62-12).
func TestClaudeFamily(t *testing.T) {
	for _, s := range []string{
		"Claude", "claude-opus-5-5", "CLAUDE-OPUS", "ClaudeOpus 5.5", "claudesonnet", "anthropic/claude-haiku",
		"Opus 5.5", "Opus4.1", "opus-4-8", "Sonnet 4.6", "sonnet-4-6", "Haiku 4.5", "Fable 5.2", "Mythos 5.2",
		"Anthropic", "Ｃｌａｕｄｅ Ｏｐｕｓ", "Claude Mythos 5.1",
		"Opus", "Sonnet", "Haiku", "Fable", "Opus Max", "opus (thinking)", "Opus v4.1", "Sonnet v4",
		"Perplexity Sonnet 5.5", "Thinking Opus 4.1", "openrouter/opus-4", "Bedrock opus-4",
		"Sonnet.4.5", "sonnet:4.5", "Opus　4.1",
		// Known over-matches, accepted on the safe side and stated in Check 11.
		"Opus Clip", "Magnum Opus 1", "Claudette 2",
		// Round 4 (CG62-17): a letter outside a-z next to a line name is a
		// word break, also a known over-match.
		"Sonneté", "éSonnet",
		// Round 3 (PX62-16, PX62-17): MT is an exception for Opus only, and a
		// size suffix must be glued to its number.
		"Perplexity Sonnet 5.5 MT", "Haiku MT", "Haiku 4.5 MT", "Sonnet 4.5 (B)",
		// Round 5 (CG62-18, PX62-23): a size counts only as a true suffix, after
		// a space, underscore, dot, dash or opening bracket; anything else
		// before it, or any text after it, leaves the line name counted.
		"Sonnet\u200b7B", "Sonnet (7B tokens processed)", "Sonnet 7B tokens", "Haiku-7B-Instruct", "Sonnet:7B",
	} {
		if !claudeFamily(s) {
			t.Errorf("claudeFamily(%q) = false, want true", s)
		}
	}
	for _, s := range []string{
		"GPT-6", "GPT-6.2 Sol", "GLM-5.3", "Qwen 3", "Gemini 3", "example-model-3",
		"Helsinki-NLP/opus-mt-en-de", "opus-2-mt-en-de", "Haiku-7B", "Haiku 4.5B", "Haiku v4.5B", "Opusculum", "Sonnets-7",
		// Round 4 (PX62-21): any punctuation or dash may come before a glued size.
		"Sonnet.4.5B", "Haiku\u20117B", "Haiku—7B", "Sonnet (7B)",
	} {
		if claudeFamily(s) {
			t.Errorf("claudeFamily(%q) = true, want false", s)
		}
	}
}

// modelNotShown on its own: placeholders written in other ways count
// (PX62-11).
func TestModelNotShown(t *testing.T) {
	for _, s := range []string{
		"not shown", "Not Shown", "not-shown", "not shown.", "(not shown)", "not  shown", "NA", "n/a", "n.a.",
		"-", "--", "—", "–", "?", "unknown", "none", "null", "unspecified", "hidden", "not stated",
		"model not shown", "not shown by the product",
		"not.shown", "Model:not shown", "N / A", "model unknown",
		// Round 5 (PX62-22): combining marks and format characters are dropped
		// first, so a variation selector or an accent hides no placeholder.
		"\u26a0\ufe0f N/A", "Not \u2716\ufe0f shown", "\u26a0\ufe0f", "not\u0301 shown", "not shown\u0301", "N\u0301A",
		"not\u200b shown",
	} {
		if !modelNotShown(s) {
			t.Errorf("modelNotShown(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"GPT-6", "GLM-5.3", "claude-sonnet-5-5", "example-model-3", "Nano", "Model not Shownet 2", "Nana 2",
		// Round 4 (PX62-20): a letter is not punctuation.
		"NαA"} {
		if modelNotShown(s) {
			t.Errorf("modelNotShown(%q) = true, want false", s)
		}
	}
}
