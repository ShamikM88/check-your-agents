package skillgrade

import (
	"os"
	"path/filepath"
	"regexp"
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
