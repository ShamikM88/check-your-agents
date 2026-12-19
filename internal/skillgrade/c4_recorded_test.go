package skillgrade

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var gradeExitRe = regexp.MustCompile(`(?m)^grade exit (\d+)\s*$`)

// Every recorded C4 run is graded again against the committed key and the
// skill's current fixed blocks. A run recorded as a pass must still pass and a
// run recorded as a fail must still fail, so the C4 record cannot drift from
// what the grader says (#95, round 2).
func TestRecordedC4RunsGradeAsRecorded(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "..", "results", "runs", "C4", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) < 9 {
		t.Fatalf("found %d recorded C4 runs, want at least 9", len(dirs))
	}
	for _, dir := range dirs {
		dir := dir
		t.Run(filepath.Base(filepath.Dir(dir))+"/"+filepath.Base(dir), func(t *testing.T) {
			recorded, err := os.ReadFile(filepath.Join(dir, "grade.txt"))
			if err != nil {
				t.Fatal(err)
			}
			m := gradeExitRe.FindSubmatch(recorded)
			if m == nil {
				t.Fatal("grade.txt has no \"grade exit\" line")
			}
			reply, err := os.ReadFile(filepath.Join(dir, "reply.md"))
			if err != nil {
				t.Fatal(err)
			}
			problems := gradePrompt(t, string(reply))
			if wantPass := string(m[1]) == "0"; wantPass != (len(problems) == 0) {
				t.Errorf("recorded grade exit %s, but the grader now reports %d problem(s): %v", m[1], len(problems), problems)
			}
		})
	}
}

var (
	c4RowRe   = regexp.MustCompile(`(?m)^\| ([a-z0-9-]+) \| (Claude Code|Codex|Perplexity) \| (pass|fail) \|`)
	c4TotalRe = regexp.MustCompile(`(Claude Code|Codex|Perplexity) ([0-9]+) of ([0-9]+)`)
)

// CG125-3: the C4 record's tables and totals agree with the run folders. Each
// run folder has exactly one table row, the row's grade is the folder's
// recorded grade, and each round's bold totals count the passing rows.
func TestC4RecordMatchesRunFolders(t *testing.T) {
	root := filepath.Join("..", "..")
	b, err := os.ReadFile(filepath.Join(root, "results", "c4-agent-prompt.md"))
	if err != nil {
		t.Fatal(err)
	}
	record := strings.ReplaceAll(string(b), "\r\n", "\n")
	dirs, err := filepath.Glob(filepath.Join(root, "results", "runs", "C4", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]string{}
	for _, m := range c4RowRe.FindAllStringSubmatch(record, -1) {
		if _, dup := rows[m[1]]; dup {
			t.Errorf("run %s has more than one row", m[1])
		}
		rows[m[1]] = m[3]
	}
	for _, dir := range dirs {
		run := filepath.Base(dir)
		got, ok := rows[run]
		if !ok {
			t.Errorf("run %s has no row in the record", run)
			continue
		}
		g, err := os.ReadFile(filepath.Join(dir, "grade.txt"))
		if err != nil {
			t.Fatal(err)
		}
		m := gradeExitRe.FindSubmatch(g)
		if m == nil {
			t.Fatalf("%s: grade.txt has no \"grade exit\" line", run)
		}
		want := "fail"
		if string(m[1]) == "0" {
			want = "pass"
		}
		if got != want {
			t.Errorf("run %s: the record says %s, grade.txt says %s", run, got, want)
		}
	}
	if len(rows) != len(dirs) {
		t.Errorf("the record has %d rows for %d run folders", len(rows), len(dirs))
	}

	sections := strings.Split(record, "\n## Round")[1:]
	if len(sections) < 2 {
		t.Fatalf("found %d round sections, want at least 2", len(sections))
	}
	for i, sec := range sections {
		passes, runs := map[string]int{}, map[string]int{}
		for _, m := range c4RowRe.FindAllStringSubmatch(sec, -1) {
			runs[m[2]]++
			if m[3] == "pass" {
				passes[m[2]]++
			}
		}
		totals := 0
		for _, line := range strings.Split(sec, "\n") {
			if !strings.HasPrefix(line, "**") {
				continue
			}
			for _, m := range c4TotalRe.FindAllStringSubmatch(line, -1) {
				totals++
				n, _ := strconv.Atoi(m[2])
				of, _ := strconv.Atoi(m[3])
				if n != passes[m[1]] || of != runs[m[1]] {
					t.Errorf("round %d: the record says %s %d of %d, its table has %d of %d", i+1, m[1], n, of, passes[m[1]], runs[m[1]])
				}
			}
		}
		if totals == 0 {
			t.Errorf("round %d has no bold total", i+1)
		}
	}
}
