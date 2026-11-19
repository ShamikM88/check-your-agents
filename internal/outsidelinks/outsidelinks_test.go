package outsidelinks

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOutsideLinks_Collect(t *testing.T) {
	dir := t.TempDir()
	readme := filepath.Join(dir, "README.md")
	content := "# Test\n\n[one](https://example.test/a) and [two](https://example.test/b) and [one](https://example.test/a)\n\n[inside](docs/x.md)\n"
	if err := os.WriteFile(readme, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	urls := Collect([]string{readme})
	if len(urls) != 2 || urls[0] != "https://example.test/a" || urls[1] != "https://example.test/b" {
		t.Errorf("expected the two outside links de-duplicated in order, got %v", urls)
	}
}

func TestOutsideLinks_Report(t *testing.T) {
	var missing int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			missing++
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	results := Fetch([]string{srv.URL + "/ok", srv.URL + "/missing"}, 5*time.Second, 2)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Status != "200" {
		t.Errorf("ok: status = %q, want 200", results[0].Status)
	}
	if results[1].Status != "404" {
		t.Errorf("missing: status = %q, want 404", results[1].Status)
	}
	if missing != 1 {
		t.Errorf("a 4xx must not be retried, got %d requests", missing)
	}

	report := Report(results, time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC))
	if !strings.Contains(report, "2026-11-09") {
		t.Errorf("expected the report to be dated, got:\n%s", report)
	}
	for _, want := range []string{"/ok", "/missing", "200", "404"} {
		if !strings.Contains(report, want) {
			t.Errorf("expected the report to mention %q, got:\n%s", want, report)
		}
	}
}

func TestOutsideLinks_Retry(t *testing.T) {
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	results := Fetch([]string{srv.URL + "/flaky"}, 5*time.Second, 2)
	if len(results) != 1 || results[0].Status != "200" {
		t.Fatalf("expected the third attempt to succeed, got %+v", results)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts (1 try + 2 retries), got %d", attempts)
	}
}

// The report is sorted by URL, so two runs over the same links give the
// same file (#40, CL-16: nothing tested the order).
func TestOutsideLinks_ReportIsSorted(t *testing.T) {
	report := Report([]Result{
		{URL: "https://example.org/b", Status: "200", FinalURL: "https://example.org/b"},
		{URL: "https://example.org/a", Status: "200", FinalURL: "https://example.org/a"},
	}, time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC))
	if a, b := strings.Index(report, "/a |"), strings.Index(report, "/b |"); a < 0 || b < 0 || a > b {
		t.Fatalf("expected /a before /b, got:\n%s", report)
	}
}
