// Package outsidelinks writes the dated outside-link report. It is never run
// in CI: criteria about outside links are graded against the committed
// report, so the same commit always gives the same answer.
package outsidelinks

import (
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

var linkRe = regexp.MustCompile(`!?\[[^\]]*\]\((https?://[^)\s]+)\)`)

// Result is the outcome of one fetch.
type Result struct {
	URL      string
	Status   string
	FinalURL string
}

// Collect returns every outside http(s) link found in the given Markdown
// files, de-duplicated, in first-appearance order.
func Collect(paths []string) []string {
	var urls []string
	seen := map[string]bool{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, m := range linkRe.FindAllStringSubmatch(string(data), -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				urls = append(urls, m[1])
			}
		}
	}
	return urls
}

// Fetch GETs each URL once with the given timeout and retries (a retry is
// made on a transport error or a 5xx status) and returns the results in
// input order.
func Fetch(urls []string, timeout time.Duration, retries int) []Result {
	client := &http.Client{Timeout: timeout}
	var results []Result
	for _, url := range urls {
		r := Result{URL: url, Status: "error: not fetched"}
		var lastErr error
		for attempt := 0; attempt <= retries; attempt++ {
			req, err := http.NewRequest(http.MethodGet, url, nil)
			if err != nil {
				lastErr = err
				break
			}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			r.Status = fmt.Sprintf("%d", resp.StatusCode)
			r.FinalURL = resp.Request.URL.String()
			if resp.StatusCode >= 500 && attempt < retries {
				resp.Body.Close()
				continue
			}
			resp.Body.Close()
			lastErr = nil
			break
		}
		if r.Status == "error: not fetched" && lastErr != nil {
			r.Status = "error: " + lastErr.Error()
			r.FinalURL = ""
		}
		results = append(results, r)
	}
	return results
}

// Report renders the results as a Markdown report dated now.
func Report(results []Result, now time.Time) string {
	sorted := make([]Result, len(results))
	copy(sorted, results)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].URL < sorted[j].URL })
	var b strings.Builder
	fmt.Fprintf(&b, "# Outside-link report\n\nDate: %s\n\n", now.UTC().Format("2006-01-02"))
	fmt.Fprintf(&b, "| URL | Status | Final URL |\n|---|---|---|\n")
	for _, r := range sorted {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", r.URL, r.Status, r.FinalURL)
	}
	return b.String()
}
