package lifecycle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Maintainer decision 3 of 2026-11-22 (#20): the audit keeps its own
// posting-order engine instead of ComputeState, on condition that a test runs
// it on the existing lifecycle reference fixtures and checks that it reports
// the same open and closed claims as the expected files.
//
// Each testdata/lifecycle/<name>.md with a <name>.expected.json is checked,
// plus ledger.md against expected-ok.json, its expected file in
// lifecycle_test.go. The fixtures are only read.

var (
	refSourceURI = regexp.MustCompile(`^- \*\*Source URI:\*\* https://github\.com/[^/]+/[^/]+/issues/\d+#issuecomment-(\d+)\s*$`)
	refTime      = regexp.MustCompile(`^- \*\*Time:\*\* (\S+)\s*$`)
	refEntryID   = regexp.MustCompile(`^- \*\*Entry ID:\*\* \S+-(\d{8}T\d{6}Z)\s*$`)
)

// referenceSnapshot converts an exported markdown ledger into the live form.
// In a live snapshot, Source URI and Time are comment metadata, not entry
// text, so they move out of the body into html_url and created_at. Every
// comment is placed on one synthetic issue, keeping its comment number. An
// entry with no Time line gets its Entry ID's time as created_at.
func referenceSnapshot(t *testing.T, md, asOf, staleInterval string) *LiveSnapshot {
	t.Helper()
	const repo, issue = "example/app", 1
	var blocks [][]string
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "### ") {
			blocks = append(blocks, nil)
		}
		if len(blocks) > 0 {
			blocks[len(blocks)-1] = append(blocks[len(blocks)-1], line)
		}
	}
	var comments []LiveComment
	for i, block := range blocks {
		id := int64(1000 + i)
		at, idTime := "", ""
		var body []string
		for _, line := range block {
			if m := refSourceURI.FindStringSubmatch(line); m != nil {
				n, err := strconv.ParseInt(m[1], 10, 64)
				if err != nil {
					t.Fatalf("comment number %q: %v", m[1], err)
				}
				id = n
				continue
			}
			if m := refTime.FindStringSubmatch(line); m != nil {
				at = m[1]
				continue
			}
			if m := refEntryID.FindStringSubmatch(line); m != nil {
				ts, err := time.Parse("20060102T150405Z", m[1])
				if err != nil {
					t.Fatalf("entry ID time %q: %v", m[1], err)
				}
				idTime = ts.UTC().Format(time.RFC3339)
			}
			body = append(body, line)
		}
		if at == "" {
			at = idTime
		}
		if at == "" {
			t.Fatalf("entry %d has neither a Time line nor an Entry ID time", i+1)
		}
		comments = append(comments, LiveComment{
			ID:        id,
			HTMLURL:   fmt.Sprintf("https://github.com/%s/issues/%d#issuecomment-%d", repo, issue, id),
			Body:      strings.TrimSpace(strings.Join(body, "\n")) + "\n",
			CreatedAt: at,
			UpdatedAt: at,
		})
	}
	issueBody := "- **Stale interval:** " + staleInterval
	return &LiveSnapshot{Repository: repo, Issue: issue, IssueBody: &issueBody,
		CapturedAt: asOf, CommentCount: len(comments), Comments: comments}
}

func TestAuditMatchesLifecycleReferenceFixtures(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "lifecycle")
	pairs := map[string]string{"ledger.md": "expected-ok.json"}
	mds, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, md := range mds {
		name := strings.TrimSuffix(filepath.Base(md), ".md")
		if _, err := os.Stat(filepath.Join(dir, name+".expected.json")); err == nil {
			pairs[name+".md"] = name + ".expected.json"
		}
	}
	if len(pairs) < 9 {
		t.Fatalf("found %d reference fixtures, want at least 9: %v", len(pairs), pairs)
	}
	names := make([]string, 0, len(pairs))
	for md := range pairs {
		names = append(names, md)
	}
	sort.Strings(names)
	for _, md := range names {
		md, expFile := md, pairs[md]
		t.Run(md, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(dir, md))
			if err != nil {
				t.Fatal(err)
			}
			var exp struct {
				AsOf          string            `json:"as_of"`
				StaleInterval string            `json:"stale_interval"`
				Claims        map[string]string `json:"claims"`
			}
			expRaw, err := os.ReadFile(filepath.Join(dir, expFile))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(expRaw, &exp); err != nil {
				t.Fatalf("%s: %v", expFile, err)
			}
			wantOpen, wantClosed := []string{}, []string{}
			for id, state := range exp.Claims {
				switch state {
				case "open", "stale":
					wantOpen = append(wantOpen, id)
				case "closed", "released", "superseded":
					wantClosed = append(wantClosed, id)
				default:
					t.Fatalf("%s: claim %s has unknown state %q", expFile, id, state)
				}
			}
			sort.Strings(wantOpen)
			sort.Strings(wantClosed)

			snap := referenceSnapshot(t, string(raw), exp.AsOf, exp.StaleInterval)
			r, err := AuditSnapshot(snap, AuditOptions{AsOf: exp.AsOf})
			if err != nil {
				t.Fatalf("AuditSnapshot: %v", err)
			}
			if strings.Join(r.OpenClaims, ",") != strings.Join(wantOpen, ",") ||
				strings.Join(r.ClosedClaims, ",") != strings.Join(wantClosed, ",") {
				t.Fatalf("%s against %s at %s:\n  audit open   %v, closed %v\n  expected open %v, closed %v\n%s",
					md, expFile, exp.AsOf, r.OpenClaims, r.ClosedClaims, wantOpen, wantClosed, r.Text())
			}
		})
	}
}
