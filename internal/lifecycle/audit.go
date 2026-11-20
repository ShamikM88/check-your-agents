package lifecycle

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/entry"
	"github.com/ShamikM88/check-your-agents/internal/ledger"
)

var (
	liveRepositoryRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	staleIntervalLineRE = regexp.MustCompile(`(?m)^\s*- \*\*Stale interval:\*\*\s*([^\r\n]+?)\s*$`)
	entryRuleRE = regexp.MustCompile(`\b(E[1-9]):`)
	lineNumberRE = regexp.MustCompile(`^line ([0-9]+):`)
)

// LiveSnapshot is a complete, offline copy of one GitHub issue ledger.
// CommentCount is copied from the issue record so an incomplete paginated
// export cannot be mistaken for a complete ledger.
type LiveSnapshot struct {
	Repository  string        `json:"repository"`
	Issue       int           `json:"issue"`
	IssueBody   string        `json:"issue_body"`
	CapturedAt  string        `json:"captured_at"`
	CommentCount int          `json:"comment_count"`
	Comments    []LiveComment `json:"comments"`
}

// LiveComment is one GitHub issue comment. Its ID supplies the ledger order;
// CreatedAt is the authoritative protocol Time and HTMLURL the Source URI.
type LiveComment struct {
	ID        int64  `json:"id"`
	HTMLURL   string `json:"html_url"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// AuditOptions controls an offline live-ledger audit.
type AuditOptions struct {
	AsOf               string
	StaleInterval      string
	AllowExternalCites bool
}

// AuditFinding is one deterministic blocker or advisory.
type AuditFinding struct {
	Rule     string   `json:"rule"`
	Severity string   `json:"severity"`
	TaskID   string   `json:"task_id,omitempty"`
	EntryIDs []string `json:"entry_ids,omitempty"`
	Reason   string   `json:"reason"`
}

// AuditReport is the stable machine-readable result of an audit.
type AuditReport struct {
	Repository    string         `json:"repository"`
	Issue         int            `json:"issue"`
	AsOf          string         `json:"as_of"`
	StaleInterval string         `json:"stale_interval"`
	IntervalSource string        `json:"stale_interval_source"`
	Blockers      int            `json:"blockers"`
	Advisories    int            `json:"advisories"`
	Findings      []AuditFinding `json:"findings"`
}

// ExportViaGh reads exactly one issue and all of its comments using the
// user's existing gh authentication. It never reads, stores or prints a token.
func ExportViaGh(ownerRepo string, issue int, path string) error {
	if !liveRepositoryRE.MatchString(ownerRepo) || strings.Contains(ownerRepo, "..") {
		return fmt.Errorf("repository must be owner/repo")
	}
	if issue < 1 {
		return fmt.Errorf("issue number must be positive")
	}
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("snapshot output path is required")
	}

	issueCmd := exec.Command("gh", "api", fmt.Sprintf("repos/%s/issues/%d", ownerRepo, issue))
	var issueOut bytes.Buffer
	issueCmd.Stdout = &issueOut
	if err := issueCmd.Run(); err != nil {
		return fmt.Errorf("could not read issue metadata with gh api")
	}
	var meta struct {
		Number   int    `json:"number"`
		Body     string `json:"body"`
		Comments int    `json:"comments"`
	}
	if err := json.Unmarshal(issueOut.Bytes(), &meta); err != nil {
		return fmt.Errorf("could not decode issue metadata: %w", err)
	}
	if meta.Number != issue || meta.Comments < 0 {
		return fmt.Errorf("issue metadata is incomplete or does not match issue %d", issue)
	}

	commentsCmd := exec.Command("gh", "api", "--paginate",
		fmt.Sprintf("repos/%s/issues/%d/comments?per_page=100", ownerRepo, issue))
	var commentsOut bytes.Buffer
	commentsCmd.Stdout = &commentsOut
	if err := commentsCmd.Run(); err != nil {
		return fmt.Errorf("could not read all comments with gh api")
	}
	var raw []struct {
		ID        int64  `json:"id"`
		HTMLURL   string `json:"html_url"`
		Body      string `json:"body"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}
	if err := json.Unmarshal(commentsOut.Bytes(), &raw); err != nil {
		return fmt.Errorf("could not decode issue comments: %w", err)
	}
	if len(raw) != meta.Comments {
		return fmt.Errorf("incomplete snapshot: issue reports %d comments but gh api returned %d", meta.Comments, len(raw))
	}

	snap := LiveSnapshot{
		Repository: ownerRepo, Issue: issue, IssueBody: meta.Body,
		CapturedAt: time.Now().UTC().Format(time.RFC3339), CommentCount: meta.Comments,
		Comments: make([]LiveComment, 0, len(raw)),
	}
	for _, c := range raw {
		if c.ID < 1 || strings.TrimSpace(c.HTMLURL) == "" || c.Body == "" ||
			!validRFC3339(c.CreatedAt) || !validRFC3339(c.UpdatedAt) {
			return fmt.Errorf("incomplete snapshot: comment metadata is missing or invalid")
		}
		snap.Comments = append(snap.Comments, LiveComment{
			ID: c.ID, HTMLURL: c.HTMLURL, Body: c.Body,
			CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		})
	}
	sort.Slice(snap.Comments, func(i, j int) bool { return snap.Comments[i].ID < snap.Comments[j].ID })
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write snapshot %s: %w", path, err)
	}
	return nil
}

// AuditFile reads a previously exported snapshot and runs the offline audit.
func AuditFile(path string, opt AuditOptions) (*AuditReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var snap LiveSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("parse snapshot %s: %w", path, err)
	}
	return AuditSnapshot(&snap, opt)
}

// AuditSnapshot audits a complete issue snapshot against protocol 0.1.
// It reuses ledger.CheckComments, entry.Check and lifecycle.ComputeState;
// no expected-state file or network access is involved.
func AuditSnapshot(snap *LiveSnapshot, opt AuditOptions) (*AuditReport, error) {
	if snap == nil {
		return nil, errors.New("snapshot is nil")
	}
	if !liveRepositoryRE.MatchString(snap.Repository) || strings.Contains(snap.Repository, "..") || snap.Issue < 1 {
		return nil, errors.New("snapshot repository or issue number is invalid")
	}
	if snap.CommentCount < 0 || snap.CommentCount != len(snap.Comments) {
		return nil, fmt.Errorf("incomplete snapshot: issue declares %d comments but snapshot contains %d", snap.CommentCount, len(snap.Comments))
	}
	if len(snap.Comments) == 0 {
		return nil, errors.New("incomplete snapshot: no comments were exported")
	}
	if !validRFC3339(snap.CapturedAt) && strings.TrimSpace(opt.AsOf) == "" {
		return nil, errors.New("snapshot has no valid captured_at; supply --as-of")
	}

	comments := append([]LiveComment(nil), snap.Comments...)
	sort.Slice(comments, func(i, j int) bool { return comments[i].ID < comments[j].ID })
	rawComments := make([]ledger.Comment, 0, len(comments))
	exportedParts := make([]string, 0, len(comments))
	commentForLine := make([]LiveComment, 0, len(comments))
	seenCommentIDs := map[int64]bool{}
	for _, c := range comments {
		if c.ID < 1 || seenCommentIDs[c.ID] || strings.TrimSpace(c.HTMLURL) == "" ||
			c.Body == "" || !validRFC3339(c.CreatedAt) || !validRFC3339(c.UpdatedAt) {
			return nil, fmt.Errorf("incomplete snapshot: comment %d has missing, duplicate or invalid metadata", c.ID)
		}
		seenCommentIDs[c.ID] = true
		rawComments = append(rawComments, ledger.Comment{ID: c.ID, Body: c.Body})
		exportedParts = append(exportedParts, exportedComment(c))
		commentForLine = append(commentForLine, c)
	}
	// Validate comment boundaries before flattening, so plain text or two
	// entries in one GitHub comment cannot disappear during parsing.
	boundaryProblems := ledger.CheckComments(rawComments, ledger.Options{AllowExternalCites: opt.AllowExternalCites})

	md := strings.Join(exportedParts, "\n\n") + "\n"
	entries := entry.Parse(md)
	if len(entries) == 0 {
		return nil, errors.New("incomplete snapshot: no protocol entries could be parsed")
	}
	entryProblems := entry.Check(md, entry.Options{
		Exported: true, AllowExternalCites: opt.AllowExternalCites,
	})

	asOf := strings.TrimSpace(opt.AsOf)
	if asOf == "" {
		asOf = snap.CapturedAt
	}
	if !validRFC3339(asOf) {
		return nil, fmt.Errorf("as_of %q is not a valid RFC3339 time", asOf)
	}
	interval, source, err := selectedStaleInterval(snap.IssueBody, opt.StaleInterval)
	if err != nil {
		return nil, err
	}

	report := &AuditReport{
		Repository: snap.Repository, Issue: snap.Issue, AsOf: asOf,
		StaleInterval: durationLabel(interval), IntervalSource: source,
		Findings: []AuditFinding{},
	}
	add := func(rule, severity, task string, ids []string, reason string) {
		ids = uniqueSorted(ids)
		report.Findings = append(report.Findings, AuditFinding{
			Rule: rule, Severity: severity, TaskID: task, EntryIDs: ids, Reason: reason,
		})
	}

	// Keep boundary failures separate from E1-E9. Those are checked again
	// against the exported representation below, which additionally enforces E8.
	for _, problem := range boundaryProblems {
		if entryRuleRE.MatchString(problem) {
			continue
		}
		add("COMMENT-BOUNDARY", "blocker", "", nil, problem)
	}
	for _, problem := range entryProblems {
		rule := "ENTRY-CHECK"
		if m := entryRuleRE.FindStringSubmatch(problem); m != nil {
			rule = m[1]
		}
		ids := entryIDsForProblem(problem, entries, commentForLine)
		add(rule, "blocker", taskForIDs(ids, entries), ids, problem)
	}

	if len(boundaryProblems) > 0 || len(entryProblems) > 0 {
		// Continue with parsed, valid-enough entries so the report can still
		// surface independent lifecycle findings; malformed times are caught below.
	}

	parsedTimes := make([]time.Time, len(entries))
	for i, e := range entries {
		t, ok := time.Parse(time.RFC3339, strings.TrimSpace(e.Fields["Time"]))
		if !okTime(ok) {
			return nil, fmt.Errorf("incomplete snapshot: entry %s has invalid Time", e.Fields["Entry ID"])
		}
		parsedTimes[i] = t
	}
	intervalValue := interval.String()
	// The state engine compares the literal Actor field. Replace only the
	// in-memory copy with equivalence keys derived by the exact E4 matcher,
	// keeping persisted entry data untouched.
	stateEntries := normalizeAuditActors(entries)
	if malformed := invalidTakeovers(stateEntries, parsedTimes, interval, asOfTime); len(malformed) > 0 {
		for _, f := range malformed {
			add(f.rule, f.severity, f.task, []string{f.source, f.target}, f.reason)
			if f.severity == "blocker" && f.sourceIndex >= 0 && f.sourceIndex < len(stateEntries) {
				// An invalid Supersedes must not make the target appear closed.
				stateEntries[f.sourceIndex].Fields["Supersedes"] = removeID(
					stateEntries[f.sourceIndex].Fields["Supersedes"], f.target)
			}
		}
	}
	// The state machine itself is reused after holder identity is normalised.
	state, err := ComputeState(stateEntries, asOf, intervalValue)
	if err != nil {
		return nil, fmt.Errorf("compute lifecycle: %w", err)
	}

	byID := map[string]int{}
	for i, e := range entries {
		id := strings.TrimSpace(e.Fields["Entry ID"])
		if id != "" {
			if _, ok := byID[id]; !ok {
				byID[id] = i
			}
		}
	}
	asOfTime, _ := time.Parse(time.RFC3339, asOf)

	// A mismatched closure is visible but must not close the holder's claim.
	// The actor-normalised state copy is corrected for non-holder events.
	for i, e := range entries {
		if e.Type != "RELEASE" && e.Type != "OUTCOME" {
			continue
		}
		cited := citedClaims(e, entries, byID)
		if e.Type == "OUTCOME" && len(strings.TrimSpace(e.Fields["Cites"])) == 0 {
			continue
		}
		if len(cited) == 0 {
			continue
		}
		sameHolder := false
		sameProduct := false
		var sameTaskIDs []string
		for _, ci := range cited {
			claim := entries[ci]
			if claim.TaskID != e.TaskID {
				continue
			}
			sameTaskIDs = append(sameTaskIDs, claim.Fields["Entry ID"])
			product, model := actorRelation(claim, e)
			if product && model {
				sameHolder = true
			}
			if product {
				sameProduct = true
			}
		}
		if sameHolder {
			continue
		}
		if sameProduct {
			add("HOLDER-MODEL-MISMATCH", "advisory", e.TaskID, append(sameTaskIDs, e.Fields["Entry ID"]),
				fmt.Sprintf("%s by the same product on a different model does not close the cited holder's claim", e.Type))
		} else {
			rule := "NON-HOLDER-OUTCOME"
			if e.Type == "RELEASE" {
				rule = "NON-HOLDER-RELEASE"
			}
			add(rule, "blocker", e.TaskID, append(sameTaskIDs, e.Fields["Entry ID"]),
				fmt.Sprintf("%s cites same-task CLAIM(s) but its product/model is not the holder", e.Type))
			stateEntries[i].Fields["Actor"] = "non-holder:" + strings.TrimSpace(e.Fields["Entry ID"])
		}
	}

	// Recompute after rejected non-holder closure attempts have been prevented.
	state, err = ComputeState(stateEntries, asOf, intervalValue)
	if err != nil {
		return nil, fmt.Errorf("compute lifecycle: %w", err)
	}

	// Multiple active claims on one task are conflicts. Different task IDs
	// are not mechanically compared: protocol 0.1 requires a human scope read.
	openByTask := map[string][]string{}
	openClaims := make([]int, 0)
	for i, e := range entries {
		if e.Type != "CLAIM" || parsedTimes[i].After(asOfTime) {
			continue
		}
		stateName := state.Claims[strings.TrimSpace(e.Fields["Entry ID"])]
		if stateName != "open" && stateName != "stale" {
			continue
		}
		openByTask[e.TaskID] = append(openByTask[e.TaskID], e.Fields["Entry ID"])
		openClaims = append(openClaims, i)

		last := lastHolderEntry(stateEntries, parsedTimes, stateEntries[i].Fields["Actor"], e.TaskID, i, asOfTime)
		age := asOfTime.Sub(last)
		freshness := "fresh"
		if age > interval {
			freshness = "stale"
		}
		add("OPEN-CLAIM", "advisory", e.TaskID, []string{e.Fields["Entry ID"]},
			fmt.Sprintf("claim remains %s after %s without a holder entry; an open claim is not a protocol blocker", freshness, age.Round(time.Second)))
	}
	for task, ids := range openByTask {
		if len(ids) < 2 {
			continue
		}
		holders := map[string]bool{}
		for _, id := range ids {
			if i, ok := byID[id]; ok {
				holders[stateEntries[i].Fields["Actor"]] = true
			}
		}
		if len(holders) == 1 {
			add("SAME-HOLDER-REVISED-CLAIM", "advisory", task, ids,
				"same-holder CLAIMs share a Task ID; narrowed-claim treatment remains advisory pending issue #20 item 4")
		} else {
			add("SAME-TASK-CONFLICT", "blocker", task, ids,
				"more than one holder has an open or stale CLAIM for this Task ID")
		}
	}
	if len(openClaims) > 1 {
		tasks := map[string][]string{}
		for _, i := range openClaims {
			tasks[entries[i].TaskID] = append(tasks[entries[i].TaskID], entries[i].Fields["Entry ID"])
		}
		if len(tasks) > 1 {
			var ids []string
			for _, group := range tasks {
				ids = append(ids, group...)
			}
			add("SCOPE-REVIEW", "advisory", "", ids,
				"open claims use different Task IDs; protocol 0.1 requires a person to compare their declared scopes")
		}
	}

	// A handed-off OUTCOME must point to a later next-holder CLAIM for the same task.
	for i, e := range entries {
		if e.Type != "OUTCOME" || !strings.EqualFold(strings.TrimSpace(e.Fields["Result"]), "handed off") ||
			parsedTimes[i].After(asOfTime) {
			continue
		}
		found := false
		external := false
		for _, id := range splitCites(e.Fields["Cites"]) {
			if ni, ok := byID[id]; ok {
				next := entries[ni]
				if next.Type == "CLAIM" && next.TaskID == e.TaskID && parsedTimes[ni].After(parsedTimes[i]) &&
					!sameAuditHolder(entries[i], next) {
					found = true
				}
			} else if opt.AllowExternalCites {
				external = true
			}
		}
		if !found && !external {
			add("HANDOVER-MISSING-CLAIM", "blocker", e.TaskID, []string{e.Fields["Entry ID"]},
				"Result is handed off but Cites does not identify a later CLAIM by the next holder for this task")
		}
	}

	// A DECISION cannot change lifecycle state in protocol 0.1.
	for i, e := range entries {
		if e.Type != "DECISION" || parsedTimes[i].After(asOfTime) {
			continue
		}
		decision := strings.TrimSpace(e.Fields["Decision"])
		decision = strings.TrimSpace(strings.SplitN(decision, ",", 2)[0])
		if strings.EqualFold(decision, "close") {
			add("DECISION-CLOSE-NO-EFFECT", "advisory", e.TaskID, []string{e.Fields["Entry ID"]},
				"DECISION close has no lifecycle effect in protocol 0.1; issue #20 item 3 remains open")
		}
	}

	sort.Slice(report.Findings, func(i, j int) bool {
		a, b := report.Findings[i], report.Findings[j]
		if a.Severity != b.Severity {
			return a.Severity < b.Severity
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		if a.TaskID != b.TaskID {
			return a.TaskID < b.TaskID
		}
		if strings.Join(a.EntryIDs, ",") != strings.Join(b.EntryIDs, ",") {
			return strings.Join(a.EntryIDs, ",") < strings.Join(b.EntryIDs, ",")
		}
		return a.Reason < b.Reason
	})
	seenFindings := map[string]bool{}
	deduped := report.Findings[:0]
	for _, f := range report.Findings {
		key := f.Severity + "|" + f.Rule + "|" + f.TaskID + "|" + strings.Join(f.EntryIDs, ",") + "|" + f.Reason
		if !seenFindings[key] {
			seenFindings[key] = true
			deduped = append(deduped, f)
		}
	}
	report.Findings = deduped
	for _, f := range report.Findings {
		if f.Severity == "blocker" {
			report.Blockers++
		} else {
			report.Advisories++
		}
	}
	return report, nil
}

// Text returns the stable human-readable form printed by cya-check.
func (r *AuditReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Live ledger: %s#%d\nAs of: %s\nStale interval: %s (source: %s)\n",
		r.Repository, r.Issue, r.AsOf, r.StaleInterval, r.IntervalSource)
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "%s %s task=%s entries=%s: %s\n",
			strings.ToUpper(f.Severity), f.Rule, valueOrDash(f.TaskID),
			strings.Join(f.EntryIDs, ","), f.Reason)
	}
	fmt.Fprintf(&b, "Blockers: %d\nAdvisories: %d\n", r.Blockers, r.Advisories)
	return b.String()
}

func exportedComment(c LiveComment) string {
	body := strings.ReplaceAll(c.Body, "\r\n", "\n")
	first, rest, hasRest := strings.Cut(body, "\n")
	if !entry.IsHeading(first) {
		return body
	}
	fields := fmt.Sprintf("%s\n- **Source URI:** %s\n- **Time:** %s", first, c.HTMLURL, c.CreatedAt)
	if hasRest {
		return fields + "\n" + rest
	}
	return fields
}

func validRFC3339(value string) bool {
	_, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	return err == nil
}

func okTime(ok bool) bool { return ok }

func selectedStaleInterval(issueBody, override string) (time.Duration, string, error) {
	if strings.TrimSpace(override) != "" {
		d, err := parseInterval(override)
		if err != nil {
			return 0, "", fmt.Errorf("--stale-interval %q is invalid: %w", override, err)
		}
		return d, "--stale-interval", nil
	}
	matches := staleIntervalLineRE.FindAllStringSubmatch(issueBody, -1)
	if len(matches) > 1 {
		return 0, "", errors.New("issue opening post contains more than one Stale interval line")
	}
	if len(matches) == 1 {
		d, err := parseInterval(strings.TrimSpace(strings.TrimSuffix(matches[0][1], ".")))
		if err != nil {
			return 0, "", fmt.Errorf("issue opening post has an invalid Stale interval: %w", err)
		}
		return d, "issue body", nil
	}
	return 24 * time.Hour, "protocol default", nil
}

func parseInterval(value string) (time.Duration, error) {
	if d, err := time.ParseDuration(value); err == nil && d > 0 {
		return d, nil
	}
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(value)))
	if len(parts) != 2 {
		return 0, fmt.Errorf("want a positive Go duration or '<number> hours|minutes|seconds|days'")
	}
	n, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("interval must be positive")
	}
	var unit time.Duration
	switch strings.TrimSuffix(parts[1], "s") {
	case "hour":
		unit = time.Hour
	case "minute":
		unit = time.Minute
	case "second":
		unit = time.Second
	case "day":
		unit = 24 * time.Hour
	default:
		return 0, fmt.Errorf("unsupported interval unit %q", parts[1])
	}
	d := time.Duration(n * float64(unit))
	if d <= 0 {
		return 0, fmt.Errorf("interval is too small")
	}
	return d, nil
}

func durationLabel(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "h0m0s") {
		return strings.TrimSuffix(s, "0m0s")
	}
	return s
}

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func entryIDsForProblem(problem string, entries []entry.Entry, comments []LiveComment) []string {
	m := lineNumberRE.FindStringSubmatch(problem)
	if m == nil {
		return nil
	}
	line, _ := strconv.Atoi(m[1])
	var current int
	for _, e := range entries {
		if e.Line <= line {
			current = e.Line
		} else {
			break
		}
	}
	if current == 0 {
		return nil
	}
	for i, e := range entries {
		if e.Line == current && i < len(comments) {
			return []string{strings.TrimSpace(e.Fields["Entry ID"])}
		}
	}
	return nil
}

func taskForIDs(ids []string, entries []entry.Entry) string {
	for _, id := range ids {
		for _, e := range entries {
			if strings.TrimSpace(e.Fields["Entry ID"]) == id {
				return e.TaskID
			}
		}
	}
	return ""
}

func splitCites(value string) []string {
	var out []string
	for _, token := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' }) {
		if token = strings.TrimSpace(token); token != "" {
			out = append(out, token)
		}
	}
	return out
}

func citedClaims(e entry.Entry, entries []entry.Entry, byID map[string]int) []int {
	var out []int
	for _, id := range splitCites(e.Fields["Cites"]) {
		if i, ok := byID[id]; ok && entries[i].Type == "CLAIM" {
			out = append(out, i)
		}
	}
	return out
}

// actorRelation returns (same product, same product and model) by asking the
// existing E4 matcher to compare a synthetic heading/Actor pair. This keeps
// the #51 holder semantics in one place instead of copying its normaliser.
func actorRelation(claim, event entry.Entry) (bool, bool) {
	product := strings.TrimSpace(claim.Actor)
	if i := strings.Index(product, " ("); i >= 0 {
		product = strings.TrimSpace(product[:i])
	}
	return actorPairMatches(product, event.Fields["Actor"]), actorPairMatches(claim.Actor, event.Fields["Actor"])
}

func actorPairMatches(headingActor, actorField string) bool {
	md := fmt.Sprintf("### STATUS · ledger:actor-match · %s\n- **Entry ID:** CG-20000101T000000Z\n- **Task ID:** ledger:actor-match\n- **Type:** STATUS\n- **Actor:** %s\n", headingActor, actorField)
	return len(entry.Check(md, entry.Options{})) == 0
}

func sameAuditHolder(a, b entry.Entry) bool {
	product, model := actorRelation(a, b)
	return product && model
}

func normalizeAuditActors(entries []entry.Entry) []entry.Entry {
	out := make([]entry.Entry, len(entries))
	for i, e := range entries {
		out[i] = e
		out[i].Fields = make(map[string]string, len(e.Fields))
		for k, v := range e.Fields {
			out[i].Fields[k] = v
		}
	}
	type representative struct {
		entry entry.Entry
		key   string
	}
	var reps []representative
	for i := range out {
		e := out[i]
		if !actorPairMatches(e.Actor, e.Fields["Actor"]) {
			out[i].Fields["Actor"] = "invalid-actor:" + strings.TrimSpace(e.Fields["Entry ID"])
			continue
		}
		matched := ""
		for _, r := range reps {
			if sameAuditHolder(r.entry, e) {
				matched = r.key
				break
			}
		}
		if matched == "" {
			matched = fmt.Sprintf("holder-%d", len(reps)+1)
			reps = append(reps, representative{entry:e,key:matched})
		}
		out[i].Fields["Actor"] = matched
	}
	return out
}

type takeoverProblem struct {
	rule        string
	severity    string
	task        string
	source      string
	target      string
	reason      string
	sourceIndex int
}

func invalidTakeovers(entries []entry.Entry, times []time.Time, interval time.Duration, asOf time.Time) []takeoverProblem {
	byID := map[string]int{}
	for i, e := range entries {
		id := strings.TrimSpace(e.Fields["Entry ID"])
		if id != "" {
			if _, exists := byID[id]; !exists {
				byID[id] = i
			}
		}
	}
	var problems []takeoverProblem
	for i, e := range entries {
		if e.Type != "CLAIM" || times[i].After(asOf) {
			continue
		}
		sourceID := strings.TrimSpace(e.Fields["Entry ID"])
		for _, targetID := range splitCites(e.Fields["Supersedes"]) {
			// Supersedes is a separate field from Cites; do not infer targets
			// from arbitrary text or accept references to a rotated ledger.
			targetIndex, ok := byID[targetID]
			fail := func(rule, reason string) {
				problems = append(problems, takeoverProblem{rule:rule,severity:"blocker",task:e.TaskID,source:sourceID,target:targetID,reason:reason,sourceIndex:i})
			}
			if !ok {
				fail("TAKEOVER-TARGET-MISSING", "Supersedes target is absent from this snapshot; external takeover targets are not verifiable")
				continue
			}
			target := entries[targetIndex]
			switch {
			case target.Type != "CLAIM":
				fail("TAKEOVER-TARGET-TYPE", "Supersedes target is not a CLAIM")
			case targetIndex >= i || !times[targetIndex].Before(times[i]):
				fail("TAKEOVER-TARGET-ORDER", "Supersedes target is not earlier than the new CLAIM")
			case target.TaskID != e.TaskID:
				fail("TAKEOVER-CROSS-TASK", "Supersedes target has a different Task ID")
			default:
				// Was the target still open at the instant the new claim was posted?
				asOf := times[i].Format(time.RFC3339)
				prefix := append([]entry.Entry(nil), entries[:i]...)
				st, err := ComputeState(prefix, asOf, interval.String())
				if err != nil {
					fail("TAKEOVER-TARGET-STATE", "could not compute the target CLAIM state at takeover time: "+err.Error())
					continue
				}
				state := st.Claims[targetID]
				if state != "open" && state != "stale" {
					fail("TAKEOVER-TARGET-CLOSED", "Supersedes target was already "+state+" when the new CLAIM was posted")
					continue
				}
				if sameAuditHolder(target, e) {
					// A same-holder revision is valid history, but narrowed-claim
					// conflict treatment is advisory until issue #20 item 4.
					problems = append(problems, takeoverProblem{
						rule:"SAME-HOLDER-REVISED-CLAIM", severity:"advisory",
						task:e.TaskID, source:sourceID, target:targetID,
						reason:"same-holder revised CLAIM is advisory until issue #20 item 4 is decided",
						sourceIndex:i,
					})
					continue
				}
				if state != "stale" {
					fail("TAKEOVER-FRESH", "different-holder takeover was posted before the target holder's stale interval elapsed")
				}
			}
		}
	}
	return problems
}

func removeID(value, target string) string {
	var kept []string
	for _, id := range splitCites(value) {
		if id != target {
			kept = append(kept, id)
		}
	}
	return strings.Join(kept, ", ")
}

func lastHolderEntry(entries []entry.Entry, times []time.Time, holderKey, task string, claimIndex int, asOf time.Time) time.Time {
	last := times[claimIndex]
	for i, e := range entries {
		if i < claimIndex || e.TaskID != task || times[i].After(asOf) || e.Fields["Actor"] != holderKey {
			continue
		}
		if times[i].After(last) {
			last = times[i]
		}
	}
	return last
}

func valueOrDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}
