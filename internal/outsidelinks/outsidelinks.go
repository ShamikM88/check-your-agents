// Package outsidelinks writes the dated outside-link report. It is never run
// in CI: criteria about outside links are graded against the committed
// report, so the same commit always gives the same answer.
package outsidelinks

import "time"

// Result is the outcome of one fetch.
type Result struct {
	URL      string
	Status   string
	FinalURL string
}

// Collect returns every outside http(s) link found in the given Markdown
// files, de-duplicated, in first-appearance order.
func Collect(paths []string) []string {
	return nil // TODO: implement (build commit)
}

// Fetch GETs each URL once with the given timeout and retries (a retry is
// made on a transport error or a 5xx status) and returns the results in
// input order.
func Fetch(urls []string, timeout time.Duration, retries int) []Result {
	return nil // TODO: implement (build commit)
}

// Report renders the results as a Markdown report dated now.
func Report(results []Result, now time.Time) string {
	return "" // TODO: implement (build commit)
}
