package agentprompt

// scripts/assemble.py prints the skill's two fixed files with their
// placeholders filled, so an agent pastes them instead of retyping them
// (#95, decision 1A after C4 round 1: every run reworded some fixed lines).

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var assembleSkillDir = filepath.Join("..", "..", "skills", "agent-prompt")

var assembleValues = map[string]string{
	"PRODUCT":         "Example Product",
	"PREFIX":          "EX",
	"LEDGER_ISSUE":    "example/repo#1",
	"PROTECTED_FILES": "LICENSE",
	"PROMPT_FILES":    "none named",
	"ISSUE_LINK":      "Part of #N",
	"REVIEW_SURFACE":  "a pull request review",
}

// findPython returns a command that really runs Python 3. On Windows,
// python3 can be a Microsoft Store stub that prints an error, so each
// candidate is tried, not just looked up.
func findPython(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"python3", "python"} {
		if _, err := exec.LookPath(name); err != nil {
			continue
		}
		out, err := exec.Command(name, "-c", "import sys; print(sys.version_info[0])").Output()
		if err == nil && strings.TrimSpace(string(out)) == "3" {
			return name
		}
	}
	t.Skip("no working Python 3 on this machine")
	return ""
}

func runAssemble(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	py := findPython(t)
	script := filepath.Join(assembleSkillDir, "scripts", "assemble.py")
	cmd := exec.Command(py, append([]string{"-I", script}, args...)...)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run assemble.py: %v", err)
	}
	return stdout.String(), stderr.String(), code
}

func setArgs(values map[string]string) []string {
	var args []string
	for k, v := range values {
		args = append(args, "--set", k+"="+v)
	}
	return args
}

// fill is the expected output: the file's text, line endings normalised,
// with each placeholder replaced.
func fill(t *testing.T, name string, values map[string]string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(assembleSkillDir, name))
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	for k, v := range values {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return strings.TrimRight(s, "\n") + "\n"
}

func TestAssemblePrintsTheGuardrailsVerbatim(t *testing.T) {
	out, errOut, code := runAssemble(t, setArgs(assembleValues)...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := fill(t, "guardrails.md", assembleValues); out != want {
		t.Fatalf("output differs from guardrails.md with the placeholders filled\n--- got\n%s\n--- want\n%s", out, want)
	}
}

func TestAssembleReviewAddsTheReviewBlockVerbatim(t *testing.T) {
	out, errOut, code := runAssemble(t, append(setArgs(assembleValues), "--review")...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := fill(t, "guardrails.md", assembleValues) + "\n" + fill(t, "review-block.md", assembleValues)
	if out != want {
		t.Fatalf("output differs from guardrails.md and review-block.md with the placeholders filled\n--- got\n%s\n--- want\n%s", out, want)
	}
	if placeholderRe.MatchString(out) {
		t.Fatalf("a placeholder is left in the output: %q", placeholderRe.FindString(out))
	}
}

func TestAssembleRefusesAnUnfilledPlaceholder(t *testing.T) {
	values := map[string]string{}
	for k, v := range assembleValues {
		if k != "PREFIX" {
			values[k] = v
		}
	}
	values["PRODUCT"] = ""
	out, errOut, code := runAssemble(t, setArgs(values)...)
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("printed output although a placeholder is unfilled:\n%s", out)
	}
	for _, name := range []string{"{PREFIX}", "{PRODUCT}"} {
		if !strings.Contains(errOut, name) {
			t.Errorf("the error does not name %s: %s", name, errOut)
		}
	}
}

func TestAssembleRefusesAnUnknownPlaceholder(t *testing.T) {
	values := map[string]string{"PRODUKT": "typo"}
	for k, v := range assembleValues {
		values[k] = v
	}
	_, errOut, code := runAssemble(t, setArgs(values)...)
	if code != 2 || !strings.Contains(errOut, "PRODUKT") {
		t.Fatalf("exit %d, stderr %q: want 2, naming PRODUKT", code, errOut)
	}
}

// The help text is what an agent reads if it runs the script with --help, so
// it must name the install-path form step 5 uses (CG122-2 on #122).
func TestAssembleHelpNamesTheInstallPath(t *testing.T) {
	out, errOut, code := runAssemble(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := "python3 .claude/skills/agent-prompt/scripts/assemble.py --set NAME=VALUE"
	if !strings.Contains(out, want) {
		t.Fatalf("--help does not show %q:\n%s", want, out)
	}
	if !strings.Contains(out, "from the repository root") {
		t.Fatalf("--help does not say to run it from the repository root:\n%s", out)
	}
}

func TestAssembleRefusesAMalformedSet(t *testing.T) {
	for _, bad := range []string{"PRODUCT", "=value", ""} {
		args := append(setArgs(assembleValues), "--set", bad)
		out, errOut, code := runAssemble(t, args...)
		if code != 2 || out != "" || errOut == "" {
			t.Errorf("--set %q: exit %d, %d bytes printed, stderr %q: want 2, no output, an error", bad, code, len(out), errOut)
		}
	}
}

func TestAssembleRefusesARepeatedName(t *testing.T) {
	args := append(setArgs(assembleValues), "--set", "PRODUCT=Another Product")
	out, errOut, code := runAssemble(t, args...)
	if code != 2 || out != "" || !strings.Contains(errOut, "PRODUCT") {
		t.Fatalf("exit %d, %d bytes printed, stderr %q: want 2, no output, naming PRODUCT", code, len(out), errOut)
	}
}

func TestAssembleRefusesAPlaceholderInAValue(t *testing.T) {
	values := map[string]string{}
	for k, v := range assembleValues {
		values[k] = v
	}
	values["PRODUCT"] = "{UNKNOWN}"
	out, errOut, code := runAssemble(t, setArgs(values)...)
	if code != 2 || out != "" || !strings.Contains(errOut, "PRODUCT") {
		t.Fatalf("exit %d, %d bytes printed, stderr %q: want 2, no output, naming PRODUCT", code, len(out), errOut)
	}
}

func TestAssembleWritesNoFile(t *testing.T) {
	before := listFiles(t, assembleSkillDir)
	if _, errOut, code := runAssemble(t, append(setArgs(assembleValues), "--review")...); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if after := listFiles(t, assembleSkillDir); after != before {
		t.Fatalf("the skill folder changed:\nbefore %s\nafter  %s", before, after)
	}
}

func listFiles(t *testing.T, dir string) string {
	t.Helper()
	var names []string
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		entry := p
		if !info.IsDir() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			entry += fmt.Sprintf(" %x %s", sha256.Sum256(b), info.ModTime().UTC().Format("2006-01-02T15:04:05.000000000"))
		}
		names = append(names, entry)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(names, "\n")
}
