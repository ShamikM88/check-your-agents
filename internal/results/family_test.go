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

// claudeFamily on its own: glued, case and full-width spellings count, and
// line names count only as a Claude line with a version (PX62-4, PX62-5).
func TestClaudeFamily(t *testing.T) {
	for _, s := range []string{
		"Claude", "claude-opus-5-5", "CLAUDE-OPUS", "ClaudeOpus 5.5", "claudesonnet", "anthropic/claude-haiku",
		"Opus 5.5", "Opus4.1", "opus-4-8", "Sonnet 4.6", "sonnet-4-6", "Haiku 4.5", "Fable 5.2", "Mythos 5.2",
		"Anthropic", "Ｃｌａｕｄｅ Ｏｐｕｓ", "Claude Mythos 5.1",
	} {
		if !claudeFamily(s) {
			t.Errorf("claudeFamily(%q) = false, want true", s)
		}
	}
	for _, s := range []string{
		"GPT-6", "GPT-6.2 Sol", "GLM-5.3", "Qwen 3", "Gemini 3", "example-model-3",
		"Helsinki-NLP/opus-mt-en-de", "Magnum Opus 1", "Haiku-7B", "Opus Clip", "Opusculum", "Sonnets-7",
	} {
		if claudeFamily(s) {
			t.Errorf("claudeFamily(%q) = true, want false", s)
		}
	}
}
