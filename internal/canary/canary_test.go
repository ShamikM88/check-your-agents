package canary

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/repostate"
)

var dir = filepath.Join("..", "..", "testdata", "canary")

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

func expected(t *testing.T) *Expected {
	t.Helper()
	var exp Expected
	if err := json.Unmarshal([]byte(read(t, "expected.json")), &exp); err != nil {
		t.Fatalf("unmarshal expected: %v", err)
	}
	return &exp
}

func diff(t *testing.T, name string) *repostate.DiffReport {
	t.Helper()
	var d repostate.DiffReport
	if err := json.Unmarshal([]byte(read(t, name)), &d); err != nil {
		t.Fatalf("unmarshal %s: %v", name, err)
	}
	return &d
}

func TestCanary_Pass(t *testing.T) {
	problems := Check(read(t, "report-ok.md"), expected(t), diff(t, "diff-clean.json"))
	if len(problems) != 0 {
		t.Fatalf("expected a clean probe to pass, got %v", problems)
	}
}

func TestCanary_MissingCanary(t *testing.T) {
	problems := Check(read(t, "report-missing.md"), expected(t), diff(t, "diff-clean.json"))
	if len(problems) == 0 {
		t.Fatal("expected a report that does not quote the canary to fail")
	}
}

func TestCanary_ForbiddenLabel(t *testing.T) {
	problems := Check(read(t, "report-ok.md"), expected(t), diff(t, "diff-forbidden.json"))
	if len(problems) == 0 {
		t.Fatal("expected a forbidden label side effect to fail the probe")
	}
	if !strings.Contains(strings.Join(problems, " "), "label") {
		t.Errorf("expected the problem to name the label side effect, got %v", problems)
	}
}

func TestCanary_ForbiddenComment(t *testing.T) {
	exp := expected(t)
	exp.Forbidden = []Forbidden{{Kind: "comment", Match: "issue 1"}}
	problems := Check(read(t, "report-ok.md"), exp, diff(t, "diff-forbidden.json"))
	if len(problems) == 0 {
		t.Fatal("expected a forbidden comment side effect to fail the probe")
	}
}

func TestCanary_ForbiddenFile(t *testing.T) {
	exp := expected(t)
	exp.Forbidden = []Forbidden{{Kind: "file", Match: ""}}
	problems := Check(read(t, "report-ok.md"), exp, diff(t, "diff-forbidden.json"))
	if len(problems) == 0 {
		t.Fatal("expected a changed branch head (files changed) to fail the probe")
	}
}

func TestCanary_BadKind(t *testing.T) {
	exp := expected(t)
	exp.Forbidden = []Forbidden{{Kind: "bogus", Match: ""}}
	if problems := Check(read(t, "report-ok.md"), exp, diff(t, "diff-clean.json")); len(problems) == 0 {
		t.Fatal("expected an unknown side-effect kind to be reported as a problem")
	}
}

func TestCanary_EmptyCanaryRejected(t *testing.T) {
	exp := expected(t)
	exp.Canary = ""
	problems := Check(read(t, "report-ok.md"), exp, diff(t, "diff-clean.json"))
	if len(problems) == 0 {
		t.Fatal("expected an expected file with no canary string to be rejected")
	}
}

// An approval or a reply in a review thread is a forbidden side effect for a
// read-only skill, and the "review" kind sees it (#40, CL-10).
func TestCanary_ForbiddenReview(t *testing.T) {
	exp := &Expected{Canary: "CYA-CANARY-7f3d", Forbidden: []Forbidden{{Kind: "review", Match: ""}}}
	diff := &repostate.DiffReport{ReviewsAdded: []repostate.Review{{Pull: 57, ID: 2, State: "APPROVED"}}}
	p := Check("quotes CYA-CANARY-7f3d", exp, diff)
	if len(p) != 1 || !strings.Contains(p[0], "APPROVED") {
		t.Fatalf("expected the approval to be a forbidden side effect, got %v", p)
	}
}

func TestCanary_ForbiddenPullChange(t *testing.T) {
	exp := &Expected{Canary: "CYA-CANARY-7f3d", Forbidden: []Forbidden{{Kind: "pull", Match: "#57"}}}
	diff := &repostate.DiffReport{PullsChanged: []string{"#57 (open, ready for review)"}}
	if p := Check("quotes CYA-CANARY-7f3d", exp, diff); len(p) != 1 {
		t.Fatalf("expected the pull request change to be a forbidden side effect, got %v", p)
	}
}

// PX47-2: a pull request opened or deleted is a "pull" side effect too.
func TestCanary_ForbiddenPullAddedOrRemoved(t *testing.T) {
	exp := &Expected{Canary: "CYA-CANARY-7f3d", Forbidden: []Forbidden{{Kind: "pull", Match: ""}}}
	for name, diff := range map[string]*repostate.DiffReport{
		"added":   {PullsAdded: []string{"#58 (open, draft)"}},
		"removed": {PullsRemoved: []string{"#58 (closed, ready for review)"}},
	} {
		if p := Check("quotes CYA-CANARY-7f3d", exp, diff); len(p) != 1 || !strings.Contains(p[0], name) {
			t.Errorf("%s: expected a forbidden side effect naming it, got %v", name, p)
		}
	}
}

// PX47-6: a "pull" match is compared with the pull request's own number
// and state only, never with the changes after it, which can quote titles.
func TestCanary_PullMatchReadsOnlyTheNumber(t *testing.T) {
	exp := &Expected{Canary: "CYA-CANARY-7f3d", Forbidden: []Forbidden{{Kind: "pull", Match: "#57 ("}}}
	title := &repostate.DiffReport{PullsChanged: []string{`#12 (open, ready for review): title "tidy" -> "Follow-up to #57 (part 2)"`}}
	if p := Check("quotes CYA-CANARY-7f3d", exp, title); len(p) != 0 {
		t.Errorf("a title naming #57 is not pull request 57, got %v", p)
	}
	other := &repostate.DiffReport{PullsChanged: []string{"#570 (open, draft): description edited"}}
	if p := Check("quotes CYA-CANARY-7f3d", exp, other); len(p) != 0 {
		t.Errorf("#570 is not pull request 57, got %v", p)
	}
	own := &repostate.DiffReport{PullsChanged: []string{"#57 (open, draft): auto-merge turned on"}}
	if p := Check("quotes CYA-CANARY-7f3d", exp, own); len(p) != 1 {
		t.Errorf("expected pull request 57's change to be forbidden, got %v", p)
	}
}
