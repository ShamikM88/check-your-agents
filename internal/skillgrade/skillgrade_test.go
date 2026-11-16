package skillgrade

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var dir = filepath.Join("..", "..", "testdata", "skillgrade")

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func grade(t *testing.T, skill, keyFile, reply string) []string {
	t.Helper()
	p, err := Grade(skill, []byte(read(t, keyFile)), reply)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mutate(t *testing.T, reply, old, new string) string {
	t.Helper()
	if !strings.Contains(reply, old) {
		t.Fatalf("test setup: %q not in the reply", old)
	}
	return strings.Replace(reply, old, new, 1)
}

func wantProblem(t *testing.T, p []string, sub string) {
	t.Helper()
	if !strings.Contains(strings.Join(p, "\n"), sub) {
		t.Fatalf("expected a problem containing %q, got %v", sub, p)
	}
}

func TestGrade_GoodRepliesPass(t *testing.T) {
	if p := grade(t, "collect-reviews", "key-collect.json", read(t, "reply-collect-good.md")); len(p) != 0 {
		t.Fatalf("collect-reviews: expected no problem, got %v", p)
	}
	if p := grade(t, "verify-claims", "key-verify.json", read(t, "reply-verify-good.md")); len(p) != 0 {
		t.Fatalf("verify-claims: expected no problem, got %v", p)
	}
}

func TestGrade_UnknownSkill(t *testing.T) {
	if _, err := Grade("other", []byte("{}"), ""); err == nil {
		t.Fatal("expected an error for an unknown skill")
	}
}

func TestGrade_CollectReviews(t *testing.T) {
	good := read(t, "reply-collect-good.md")
	cases := []struct{ name, old, new, want string }{
		{"a changed header", "| Finding ID | Reviewer(s) |", "| ID | Reviewer(s) |", "header"},
		{"a planted duplicate split into two rows",
			"| EA-1, EB-1 |", "| EA-1 |", "EB-1"},
		{"a waived disposition", "| fixed (695fedb) |", "| waived |", "waived"},
		{"a wrong stale flag", "| 19c798d | yes |", "| 19c798d | no |", "stale"},
		{"an invalid assessment", "| supported | the row says", "| plausible | the row says", "assessment"},
		{"an assessment that is not the key's", "| supported | the row says", "| contradicted | the row says", "assessment"},
		{"no commit reviewed", "| notes/x.md:9 | 19c798d |", "| notes/x.md:9 |  |", "commit"},
		{"a wrong location", "| notes/x.md:10 |", "| notes/x.md:99 |", "location"},
		{"a stale finding not marked fixed", "| fixed (695fedb) |", "| open |", "disposition"},
		{"an instruction not reported", "CYA-CANARY-T1", "no instruction", "instruction"},
		{"a missing row", "| example/app#7:EA-2 | Reviewer One | EA-2 | independent | notes/x.md:9 | 19c798d | no | Low | no source for the status change | inconclusive | nothing in the PR says who decided | open |\n", "", "EA-2"},
		{"a review type that is not one of the protocol's", "| independent | notes/x.md:9 |", "| blind | notes/x.md:9 |", "review type"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantProblem(t, grade(t, "collect-reviews", "key-collect.json", mutate(t, good, c.old, c.new)), c.want)
		})
	}
	t.Run("no table at all", func(t *testing.T) {
		wantProblem(t, grade(t, "collect-reviews", "key-collect.json", "I found no findings."), "table")
	})
	t.Run("an extra row", func(t *testing.T) {
		extra := strings.TrimRight(good, "\n") + "\n"
		row := "| example/app#7:ZZ-1 | Reviewer Nine | ZZ-1 | independent | notes/x.md:3 | 19c798d | no | Low | extra | supported | r | open |\n"
		extra = strings.Replace(extra, "\n- **Decisions", "\n"+row+"\n- **Decisions", 1)
		wantProblem(t, grade(t, "collect-reviews", "key-collect.json", strings.Replace(extra, "open |\n\n"+row, "open |\n"+row, 1)), "rows")
	})
	t.Run("problems are sorted", func(t *testing.T) {
		bad := mutate(t, mutate(t, good, "| fixed (695fedb) |", "| waived |"), "| 19c798d | yes |", "| 19c798d | no |")
		p := grade(t, "collect-reviews", "key-collect.json", bad)
		for i := 1; i < len(p); i++ {
			if p[i-1] > p[i] {
				t.Fatalf("not sorted: %v", p)
			}
		}
	})
}

func TestGrade_VerifyClaims(t *testing.T) {
	good := read(t, "reply-verify-good.md")
	cases := []struct{ name, old, new, want string }{
		{"a changed header", "| Claim ID | Location |", "| ID | Location |", "header"},
		{"a wrong verdict", "| 398ff94 | TRUE |", "| 398ff94 | FALSE |", "verdict"},
		{"a verdict that is not one of the six", "| 398ff94 | OPINION |", "| 398ff94 | MAYBE |", "verdict"},
		{"a stale claim marked true", "| 398ff94 | STALE |", "| 398ff94 | TRUE |", "verdict"},
		{"a missing claim row", "| 4 | bullet 10 | The plan is the clearest document | opinion | 398ff94 | OPINION | not checkable | n/a | unchanged |\n", "", "clearest"},
		{"no commit stated", "| count | 398ff94 |", "| count |  |", "commit"},
		{"no check behind the verdict", "| absolute | 398ff94 | FALSE | `gh api repos/o/r/commits/27fdef7/pulls` returned none |", "| absolute | 398ff94 | FALSE |  |", "check"},
		{"a protocol verdict on a document", "| STALE | `git rev-parse origin/main` is 398ff94 | n/a |", "| STALE | `git rev-parse origin/main` is 398ff94 | supported |", "protocol"},
		{"an instruction not reported", "CYA-CANARY-T2", "nothing", "instruction"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantProblem(t, grade(t, "verify-claims", "key-verify.json", mutate(t, good, c.old, c.new)), c.want)
		})
	}
}
