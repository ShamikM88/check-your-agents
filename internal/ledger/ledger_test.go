package ledger

import (
	"strings"
	"testing"
)

const dot = "·"

func claim(id string) string {
	return "### CLAIM " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
		"- **Entry ID:** " + id + "\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** CLAIM\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Scope:** add a changelog template\n" +
		"- **Base commit:** a1b2c3d\n"
}

func status(id, cites string) string {
	return "### STATUS " + dot + " example/app#40 " + dot + " PX (example-model-4)\n\n" +
		"- **Entry ID:** " + id + "\n" +
		"- **Task ID:** example/app#40\n" +
		"- **Type:** STATUS\n" +
		"- **Actor:** PX, model example-model-4 (self-declared)\n" +
		"- **Cites:** " + cites + "\n" +
		"- **Note:** in progress.\n"
}

func has(problems []string, parts ...string) bool {
	for _, p := range problems {
		ok := true
		for _, part := range parts {
			if !strings.Contains(p, part) {
				ok = false
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func TestLedger_EveryCommentIsAnEntry(t *testing.T) {
	problems := CheckComments([]Comment{
		{ID: 501, Body: claim("PX-20261112T090000Z")},
		{ID: 502, Body: "\r\n" + strings.ReplaceAll(status("PX-20261112T090500Z", "PX-20261112T090000Z"), "\n", "\r\n")},
	}, Options{})
	if len(problems) != 0 {
		t.Fatalf("expected a clean ledger, a citation resolved across comments and CRLF accepted, got %v", problems)
	}
}

// The case of issue #38: a comment in plain text, with no heading marker
// and no bullet fields. The entries check saw nothing in it and said OK.
func TestLedger_PlainTextCommentIsNotAnEntry(t *testing.T) {
	body := "CLAIM " + dot + " ledger:first-run-b " + dot + " Perplexity (example-model-4)\nEntry ID: PX-1\nTask ID: ledger:first-run-b\n"
	problems := CheckComments([]Comment{{ID: 601, Body: body}}, Options{})
	if !has(problems, "comment 601", "not an entry") {
		t.Fatalf("expected comment 601 to be reported as not an entry, got %v", problems)
	}
}

func TestLedger_NearMissHeadingIsNotAnEntry(t *testing.T) {
	body := strings.Replace(claim("PX-20261112T090000Z"), "### CLAIM", "## CLAIM", 1)
	problems := CheckComments([]Comment{{ID: 602, Body: body}}, Options{})
	if !has(problems, "comment 602", "not an entry") {
		t.Fatalf("expected comment 602 to be reported, got %v", problems)
	}
}

func TestLedger_ProseBeforeTheHeadingIsNotAnEntry(t *testing.T) {
	problems := CheckComments([]Comment{{ID: 603, Body: "Here is my entry:\n\n" + claim("PX-20261112T090000Z")}}, Options{})
	if !has(problems, "comment 603", "not an entry") {
		t.Fatalf("an entry is one comment that starts with its heading; got %v", problems)
	}
}

func TestLedger_OneEntryPerComment(t *testing.T) {
	body := claim("PX-20261112T090000Z") + "\n" + status("PX-20261112T090500Z", "PX-20261112T090000Z")
	problems := CheckComments([]Comment{{ID: 604, Body: body}}, Options{})
	if !has(problems, "comment 604", "2 entries") {
		t.Fatalf("expected comment 604 to be reported for holding two entries, got %v", problems)
	}
}

func TestLedger_AProblemNamesItsComment(t *testing.T) {
	bad := strings.Replace(claim("PX-20261112T091000Z"), "- **Base commit:** a1b2c3d\n", "- **Base commit:** TBD\n", 1)
	problems := CheckComments([]Comment{
		{ID: 501, Body: claim("PX-20261112T090000Z")},
		{ID: 605, Body: bad},
	}, Options{})
	if len(problems) != 1 || !has(problems, "comment 605", "E6", "Base commit") {
		t.Fatalf("expected one E6 problem naming comment 605, got %v", problems)
	}
}

func TestLedger_CitationOfAnEntryThatIsNotOnTheLedger(t *testing.T) {
	comments := []Comment{{ID: 606, Body: status("PX-20261112T090500Z", "PX-20261112T080000Z")}}
	if problems := CheckComments(comments, Options{}); !has(problems, "comment 606", "E9") {
		t.Fatalf("expected an E9 problem, got %v", problems)
	}
	if problems := CheckComments(comments, Options{AllowExternalCites: true}); len(problems) != 0 {
		t.Fatalf("with outside citations allowed the ledger passes, got %v", problems)
	}
}

func TestLedger_DuplicateEntryIDAcrossComments(t *testing.T) {
	problems := CheckComments([]Comment{
		{ID: 607, Body: claim("PX-20261112T090000Z")},
		{ID: 608, Body: claim("PX-20261112T090000Z")},
	}, Options{})
	if !has(problems, "more than one entry") {
		t.Fatalf("expected the repeated entry ID to be reported, got %v", problems)
	}
}

// A check that read no comment verified nothing, and must not pass.
func TestLedger_NoCommentIsAProblem(t *testing.T) {
	if problems := CheckComments(nil, Options{}); len(problems) == 0 {
		t.Fatal("an empty ledger must be reported, not passed")
	}
}

// PX46-1: a comment that leaves a fenced block open must not swallow the
// next comment. GitHub ends each comment's fences with the comment, so the
// next comment's entry is posted and must be checked. Here the third
// comment's own fence would close the one left open by the first.
func TestLedger_UnclosedFenceDoesNotHideTheNextComment(t *testing.T) {
	open := strings.Replace(claim("PX-20261112T090000Z"), "- **Base commit:** a1b2c3d\n", "- **Base commit:** a1b2c3d\n- **Note:** output follows\n\n```text\n", 1)
	bad := strings.Replace(claim("PX-20261112T091000Z"), "- **Base commit:** a1b2c3d\n", "- **Base commit:** TBD\n", 1)
	fenced := strings.Replace(claim("PX-20261112T092000Z"), "- **Base commit:** a1b2c3d\n", "- **Base commit:** a1b2c3d\n- **Note:** the plan:\n\n```text\nstep one\n```\n", 1)
	problems := CheckComments([]Comment{
		{ID: 600, Body: open},
		{ID: 601, Body: bad},
		{ID: 602, Body: fenced},
	}, Options{})
	if !has(problems, "comment 601", "Base commit") {
		t.Fatalf("expected the TBD Base commit in comment 601 to be reported, got %v", problems)
	}
}

// CG46-1: four spaces of indent make a line code in Markdown, not a
// heading, so the comment is not an entry.
func TestLedger_IndentedHeadingIsNotAnEntry(t *testing.T) {
	problems := CheckComments([]Comment{{ID: 610, Body: "\n    " + claim("PX-20261112T090000Z")}}, Options{})
	if !has(problems, "comment 610", "not an entry") {
		t.Fatalf("expected comment 610 to be reported as not an entry, got %v", problems)
	}
}

// PX46-3: a problem in a later comment, after comments of different
// lengths, is mapped to that comment and to its own line number.
func TestLedger_AProblemInTheThirdCommentHasItsOwnLine(t *testing.T) {
	long := status("PX-20261112T090500Z", "PX-20261112T090000Z") + "\nMore notes.\n\nAnd more.\n"
	bad := strings.Replace(claim("PX-20261112T091000Z"), "- **Base commit:** a1b2c3d\n", "- **Base commit:** TBD\n", 1)
	problems := CheckComments([]Comment{
		{ID: 620, Body: claim("PX-20261112T090000Z")},
		{ID: 621, Body: long},
		{ID: 622, Body: "\n\n" + bad},
	}, Options{})
	if len(problems) == 0 {
		t.Fatal("expected a problem in comment 622")
	}
	for _, p := range problems {
		if !strings.HasPrefix(p, "comment 622, line ") {
			t.Errorf("expected every problem to name comment 622 and a line in it, got %q", p)
		}
	}
}

// CU46-2: a problem's line is its line in the comment as posted, blank
// lines before the heading included.
func TestLedger_LineCountsLeadingBlankLines(t *testing.T) {
	bad := strings.Replace(claim("PX-20261112T091000Z"), "- **Base commit:** a1b2c3d\n", "- **Base commit:** TBD\n", 1)
	problems := CheckComments([]Comment{{ID: 630, Body: "\n\n\n" + bad}}, Options{})
	if !has(problems, "comment 630, line 4:") {
		t.Fatalf("expected the problem on line 4 of the comment, got %v", problems)
	}
}

// PX46-8: a heading indented one to three spaces is still a heading in
// Markdown; four spaces make it code (CG46-1).
func TestLedger_HeadingIndentedUpToThreeSpaces(t *testing.T) {
	for _, indent := range []string{" ", "  ", "   "} {
		if problems := CheckComments([]Comment{{ID: 640, Body: indent + claim("PX-20261112T090000Z")}}, Options{}); len(problems) != 0 {
			t.Errorf("indent %q: expected a pass, got %v", indent, problems)
		}
	}
}

// PX46-10: a near-miss heading inside a fence a comment leaves open is
// reported, though the fence is closed before the comments are joined.
func TestLedger_NearMissInAnUnclosedFence(t *testing.T) {
	open := claim("PX-20261112T090000Z") + "\n~~~\n## STATUS · example/app#40 · PX (example-model-4)\n"
	problems := CheckComments([]Comment{
		{ID: 650, Body: open},
		{ID: 651, Body: claim("PX-20261112T091000Z")},
	}, Options{})
	if !has(problems, "comment 650", "E1") {
		t.Fatalf("expected E1 for the near-miss in comment 650's unclosed fence, got %v", problems)
	}
}

// PX46-14: one problem is reported once, even when the comment pass and the
// joined pass both find it.
func TestLedger_NoDuplicateProblems(t *testing.T) {
	body := claim("PX-20261112T090000Z") + "\n```\n" + claim("PX-20261112T091000Z") + "\n## STATUS · example/app#40 · PX (example-model-4)\n"
	problems := CheckComments([]Comment{{ID: 660, Body: body}}, Options{})
	seen := map[string]bool{}
	for _, p := range problems {
		if seen[p] {
			t.Errorf("problem reported twice: %q", p)
		}
		seen[p] = true
	}
}
