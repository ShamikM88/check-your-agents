package results

import (
	"strings"
	"testing"
)

// A run on a Claude-family model is lower independence whatever the product,
// because Claude Code builds this repository (#61).
func TestResults_ClaudeModelFamilyMustBeLowerIndependence(t *testing.T) {
	cases := []struct {
		product, model, independence string
		wantProblem                  bool
	}{
		{"Perplexity", "Claude Opus 5.5", "independent", true},
		{"Perplexity Computer", "claude-sonnet-5-5", "independent", true},
		{"Some Tool", "Sonnet 5.5", "independent", true},
		{"Some Tool", "Haiku 5.5", "independent", true},
		{"Some Tool", "Fable 5.2", "independent", true},
		{"Perplexity", "Claude Opus 5.5", "lower independence: a Claude model", false},
		{"Perplexity", "GLM-5.3", "independent", false},
		{"Perplexity", "GPT-6.2 Sol", "independent", false},
		{"ChatGPT", "GPT-6", "independent", false},
		{"Claude", "claude-sonnet-5-5", "lower independence: a session other than the builder's", false},
	}
	for _, c := range cases {
		t.Run(c.product+"/"+c.model+"/"+c.independence, func(t *testing.T) {
			m := load(t, "valid.json")
			r := run(m, 0)
			r["product"], r["model"], r["independence"] = c.product, c.model, c.independence
			p := check(t, m)
			got := false
			for _, s := range p {
				if strings.Contains(s, "Claude model") {
					got = true
				}
			}
			if got != c.wantProblem {
				t.Fatalf("Claude-model problem = %v, want %v; problems: %v", got, c.wantProblem, p)
			}
		})
	}
}
