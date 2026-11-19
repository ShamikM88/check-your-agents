package links

import "testing"

func TestSection(t *testing.T) {
	md := "# Title\n\n## First run\n\nalpha\n\n### An entry\n\nbeta\n\n```markdown\n## Not a heading\n```\n\n## Second run\n\ngamma\n\n## First run\n\ndelta\n"
	got, ok := Section(md, "first-run")
	if !ok {
		t.Fatal("section not found")
	}
	want := "\nalpha\n\n### An entry\n\nbeta\n\n```markdown\n## Not a heading\n```\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// A lower-level heading and a heading inside a fence do not end it; the
	// repeated heading takes -1, as on GitHub.
	if got, ok := Section(md, "first-run-1"); !ok || got != "\ndelta\n" {
		t.Errorf("repeated heading: got %q, %v", got, ok)
	}
	if _, ok := Section(md, "not-a-heading"); ok {
		t.Error("a heading inside a fenced block must not be found")
	}
	if _, ok := Section(md, "missing"); ok {
		t.Error("a missing anchor must not be found")
	}
}
