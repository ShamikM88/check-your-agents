package lifecycle

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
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
	entryRuleRE      = regexp.MustCompile(`\b(E[1-9][0-9]*):`)
	commentIDRE      = regexp.MustCompile(`^comment ([0-9]+)`)
	// protocolFieldLineRE reads the Protocol version field's leading version
	// token and ignores a note after it, as staleFieldRE does for the
	// interval (CL70-1, PX70-2). The token ends at the end of the line, a
	// space, a comma, semicolon, colon or opening bracket, or a full stop that
	// ends a sentence; so "0.1 (see protocol.md)" reads 0.1, while "0.2.0" and
	// "0.2.x" are not read as 0.2.
	protocolFieldLineRE = regexp.MustCompile(`^ {0,3}[-*] \*\*Protocol version:\*\* *([0-9]+(?:\.[0-9]+)*)(?:$|[\s,;:(]|\.(?:\s|$))`)
	// staleFieldRE reads the leading "<number> <unit>" of that field and
	// ignores the explanatory text after it (CL60-3, PX60-1).
	staleFieldRE = regexp.MustCompile(`^ {0,3}[-*] \*\*Stale interval:\*\* *([0-9]+(?:\.[0-9]+)?) *((?i:hours?|hrs?|h|minutes?|mins?|m|seconds?|secs?|s|days?|d))\b`)
	// listItemRE matches a list item's marker and the space after it; its
	// length is the item's content column.
	listItemRE = regexp.MustCompile(`^ *(?:[-*+]|[0-9]{1,9}[.)]) +`)
	// thematicBreakRE matches a thematic break: three or more of the same
	// -, * or _ character, with optional spaces between them.
	thematicBreakRE = regexp.MustCompile(`^ {0,3}(?:(?:-[ \t]*){3,}|(?:\*[ \t]*){3,}|(?:_[ \t]*){3,})$`)
)

// identityRules are the entry rules that make an entry's identity (its
// Entry ID, Task ID, Type or Actor) unreliable. An entry that fails one of
// them is reported, and its ownership effect is not applied (CL60-4).
var identityRules = map[string]bool{"E2": true, "E3": true, "E4": true, "E5": true}

// LiveSnapshot is a complete, offline copy of one GitHub issue ledger.
// IssueBody is a pointer so that an omitted opening post is told apart from
// an empty one (PX60-14, CG60-7).
type LiveSnapshot struct {
	Repository   string        `json:"repository"`
	Issue        int           `json:"issue"`
	IssueBody    *string       `json:"issue_body"`
	CapturedAt   string        `json:"captured_at"`
	CommentCount int           `json:"comment_count"`
	Comments     []LiveComment `json:"comments"`
}

// LiveComment is one GitHub issue comment. HTMLURL is the entry's Source URI
// and CreatedAt its Time; both stay typed values and are never written into
// the entry's Markdown (PX60-2, CG60-6, PX60-15).
type LiveComment struct {
	ID        int64  `json:"id"`
	HTMLURL   string `json:"html_url"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// AuditOptions controls an offline live-ledger audit.
type AuditOptions struct {
	AsOf          string
	StaleInterval string
	// Protocol overrides the opening post's Protocol version field. Empty
	// means "read the opening post", and 0.1 when it declares none.
	Protocol           string
	AllowExternalCites bool
}

// AuditFinding is one deterministic blocker or advisory. EntryIDs lists the
// source entry first and then its targets, in that order (PX60-18).
type AuditFinding struct {
	Rule        string   `json:"rule"`
	Severity    string   `json:"severity"`
	TaskID      string   `json:"task_id,omitempty"`
	EntryIDs    []string `json:"entry_ids,omitempty"`
	SourceActor string   `json:"source_actor,omitempty"`
	TargetActor string   `json:"target_actor,omitempty"`
	Reason      string   `json:"reason"`
}

// AuditReport is the stable result of an audit.
type AuditReport struct {
	Repository     string         `json:"repository"`
	Issue          int            `json:"issue"`
	AsOf           string         `json:"as_of"`
	StaleInterval  string         `json:"stale_interval"`
	IntervalSource string         `json:"stale_interval_source"`
	Protocol       string         `json:"protocol"`
	ProtocolSource string         `json:"protocol_source"`
	Blockers       int            `json:"blockers"`
	Advisories     int            `json:"advisories"`
	OpenClaims     []string       `json:"open_claims"`
	ClosedClaims   []string       `json:"closed_claims"`
	Findings       []AuditFinding `json:"findings"`
}

type githubIssueComment struct {
	ID        int64  `json:"id"`
	HTMLURL   string `json:"html_url"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ExportViaGh reads one issue and every page of its comments through the
// user's existing gh authentication, validates the result exactly as the
// audit will, and only then writes it. It never reads, stores or prints an
// authentication token.
func ExportViaGh(ownerRepo string, issue int, path string) error {
	if !validRepository(ownerRepo) {
		return errors.New("repository must be owner/repo")
	}
	if issue < 1 {
		return errors.New("issue number must be positive")
	}
	if strings.TrimSpace(path) == "" {
		return errors.New("snapshot output path is required")
	}

	issueOut, issueErr, err := runGH("api", fmt.Sprintf("repos/%s/issues/%d", ownerRepo, issue))
	if err != nil {
		return ghFailure("read issue metadata", err, issueErr)
	}
	number, body, count, err := decodeIssueMetadata(issueOut)
	if err != nil {
		return err
	}
	if number != issue {
		return fmt.Errorf("incomplete issue metadata: gh api returned issue %d, want %d", number, issue)
	}
	if count < 1 {
		return fmt.Errorf("issue %d has no comments: there is no ledger to export", issue)
	}

	commentOut, commentErr, err := runGH("api", "--paginate",
		fmt.Sprintf("repos/%s/issues/%d/comments?per_page=100", ownerRepo, issue))
	if err != nil {
		return ghFailure("read all issue comments", err, commentErr)
	}
	raw, err := decodeCommentPages(commentOut)
	if err != nil {
		return fmt.Errorf("could not decode paginated issue comments: %w", err)
	}
	if len(raw) != count {
		return fmt.Errorf("incomplete snapshot: issue reports %d comments but gh api returned %d", count, len(raw))
	}

	snap := LiveSnapshot{
		Repository: ownerRepo, Issue: issue, IssueBody: &body,
		CapturedAt: time.Now().UTC().Format(time.RFC3339), CommentCount: count,
		Comments: make([]LiveComment, 0, len(raw)),
	}
	for _, c := range raw {
		snap.Comments = append(snap.Comments, LiveComment(c))
	}
	sortLiveComments(snap.Comments)
	// The exporter must never write a snapshot the audit would reject.
	if err := validateSnapshot(&snap); err != nil {
		return err
	}

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	data = append(data, '\n')
	return writePrivateFile(path, data)
}

// writePrivateFile writes data to a new owner-only file beside path and
// renames it over path, so an existing file's wider permissions are never
// kept (PX60-17).
func writePrivateFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cya-snapshot-*")
	if err != nil {
		return fmt.Errorf("write snapshot %s: %w", path, err)
	}
	name := tmp.Name()
	cleanup := func() { _ = os.Remove(name) }
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("restrict snapshot permissions: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write snapshot %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close snapshot %s: %w", path, err)
	}
	if err := os.Rename(name, path); err != nil {
		cleanup()
		return fmt.Errorf("write snapshot %s: %w", path, err)
	}
	return nil
}

func runGH(args ...string) ([]byte, []byte, error) {
	cmd := exec.Command("gh", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// ghFailure keeps gh's own message, which names the cause: sign-in, network
// or a missing issue (CL60-6).
func ghFailure(action string, err error, stderr []byte) error {
	msg := strings.TrimSpace(string(stderr))
	if msg == "" {
		return fmt.Errorf("could not %s with gh api: %w", action, err)
	}
	return fmt.Errorf("could not %s with gh api: %v: %s", action, err, msg)
}

// decodeIssueMetadata reads the issue number, opening post and comment count.
// GitHub sends a null body for an empty opening post; an absent body or count
// means the record is incomplete.
func decodeIssueMetadata(data []byte) (int, string, int, error) {
	var meta struct {
		Number   int             `json:"number"`
		Body     json.RawMessage `json:"body"`
		Comments *int            `json:"comments"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return 0, "", 0, fmt.Errorf("could not decode issue metadata: %w", err)
	}
	if len(meta.Body) == 0 || meta.Comments == nil {
		return 0, "", 0, errors.New("incomplete issue metadata: the opening post or the comment count is missing")
	}
	body := ""
	if string(meta.Body) != "null" {
		if err := json.Unmarshal(meta.Body, &body); err != nil {
			return 0, "", 0, fmt.Errorf("could not decode the issue's opening post: %w", err)
		}
	}
	return meta.Number, body, *meta.Comments, nil
}

// decodeCommentPages decodes gh api --paginate output, which writes each page
// as its own JSON array (PX60-13). One array, or a slurped array of page
// arrays, is accepted too.
func decodeCommentPages(data []byte) ([]githubIssueComment, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var all []githubIssueComment
	pages := 0
	for {
		var raw json.RawMessage
		err := decoder.Decode(&raw)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		pages++
		var page []githubIssueComment
		if err := json.Unmarshal(raw, &page); err == nil {
			all = append(all, page...)
			continue
		}
		var nested [][]githubIssueComment
		if err := json.Unmarshal(raw, &nested); err == nil {
			for _, p := range nested {
				all = append(all, p...)
			}
			continue
		}
		return nil, fmt.Errorf("page %d is not an array of issue comments", pages)
	}
	if pages == 0 {
		return nil, errors.New("gh api returned no pages")
	}
	return all, nil
}

func validRepository(repo string) bool {
	return liveRepositoryRE.MatchString(repo) && !strings.Contains(repo, "..")
}

// ValidRepository reports whether repo is an owner/repo name ExportViaGh
// accepts, so a caller can refuse it before any network call (CG123-1).
func ValidRepository(repo string) bool { return validRepository(repo) }

// validCommentURL accepts only the GitHub link of this comment on this issue,
// so a Source URI cannot carry other text (PX60-15).
func validCommentURL(repository string, issue int, commentID int64, raw string) bool {
	if strings.ContainsAny(raw, "\r\n\t ") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" ||
		u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.ForceQuery {
		return false
	}
	return strings.EqualFold(u.Path, fmt.Sprintf("/%s/issues/%d", repository, issue)) &&
		u.Fragment == fmt.Sprintf("issuecomment-%d", commentID)
}

// validateSnapshot is shared by the exporter and the audit (PX60-14).
func validateSnapshot(snap *LiveSnapshot) error {
	if snap == nil {
		return errors.New("snapshot is nil")
	}
	if !validRepository(snap.Repository) || snap.Issue < 1 {
		return errors.New("snapshot repository or issue number is invalid")
	}
	if snap.IssueBody == nil {
		return errors.New("incomplete snapshot: issue_body is missing (an empty opening post is \"\")")
	}
	if snap.CommentCount < 1 || snap.CommentCount != len(snap.Comments) {
		return fmt.Errorf("incomplete snapshot: issue declares %d comments but snapshot contains %d", snap.CommentCount, len(snap.Comments))
	}
	seen := map[int64]bool{}
	for _, c := range snap.Comments {
		switch {
		case c.ID < 1:
			return fmt.Errorf("incomplete snapshot: comment ID %d is not positive", c.ID)
		case seen[c.ID]:
			return fmt.Errorf("incomplete snapshot: comment %d appears more than once", c.ID)
		case strings.TrimSpace(c.Body) == "":
			return fmt.Errorf("incomplete snapshot: comment %d has no body", c.ID)
		case !validRFC3339(c.CreatedAt) || !validRFC3339(c.UpdatedAt):
			return fmt.Errorf("incomplete snapshot: comment %d has a missing or invalid created_at or updated_at", c.ID)
		case !validCommentURL(snap.Repository, snap.Issue, c.ID, c.HTMLURL):
			return fmt.Errorf("incomplete snapshot: comment %d has an html_url that is not its GitHub comment URL", c.ID)
		}
		seen[c.ID] = true
	}
	return nil
}

// sortLiveComments puts comments in posting order: created_at, then comment
// ID for comments posted in the same second (PX60-12).
func sortLiveComments(cs []LiveComment) {
	sort.SliceStable(cs, func(i, j int) bool {
		a, _ := time.Parse(time.RFC3339, cs[i].CreatedAt)
		b, _ := time.Parse(time.RFC3339, cs[j].CreatedAt)
		if a.Equal(b) {
			return cs[i].ID < cs[j].ID
		}
		return a.Before(b)
	})
}

// AuditFile reads a previously exported snapshot and audits it offline.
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

type auditEvent struct {
	entry   entry.Entry
	comment LiveComment
	at      time.Time
	// closeTargets holds the cited CLAIMs that a RELEASE or OUTCOME tried
	// to close. A handover's next-holder CLAIM is never one of them.
	closeTargets map[string]bool
	// outgoing is set on a handed-off OUTCOME whose author holds, or closes
	// with it, an open claim on the task: only then can it name a next
	// holder (CG60-9, PX60-21).
	outgoing bool
	// outgoingActor is the declared Actor of the outgoing holder; a next
	// holder's CLAIM must be by someone else (PX60-30).
	outgoingActor string
}

func (e *auditEvent) id() string    { return strings.TrimSpace(e.entry.Fields["Entry ID"]) }
func (e *auditEvent) actor() string { return strings.TrimSpace(e.entry.Fields["Actor"]) }

type auditClaim struct {
	event        *auditEvent
	state        string
	lastActivity time.Time
	// deadline is the check-in time the holder's latest entry on the task
	// sets under 0.2 (D1); hasDeadline is false when that entry sets none,
	// and the ledger's interval applies.
	deadline    time.Time
	hasDeadline bool
}

// staleAt reports whether the claim is stale at t: past its holder's
// check-in time when one is set (0.2, D1), otherwise more than the interval
// after the holder's last entry on the task.
func (cl *auditClaim) staleAt(t time.Time, interval time.Duration) bool {
	if cl.hasDeadline {
		return t.After(cl.deadline)
	}
	return t.Sub(cl.lastActivity) > interval
}

// farBeforeComment is how far an Entry ID's time may be before its
// comment's before the 0.2 audit reports it (D8).
const farBeforeComment = time.Hour

// auditor holds one audit's findings and the protocol it applies.
type auditor struct {
	report   *AuditReport
	v02      bool
	protocol entry.Protocol
}

// splitCites returns the well-formed Entry IDs of a Cites or Supersedes
// value: the 0.1 form, and under 0.2 the suffixed form too (D11).
func (a *auditor) splitCites(value string) []string {
	p := entry.Protocol01
	if a.v02 {
		p = entry.Protocol02
	}
	var out []string
	for _, t := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' }) {
		// E9 reports a malformed token; it has no ownership effect and is
		// never taken for an external ID (PX60-28).
		if t = strings.TrimSpace(t); entry.WellFormedID(t, p) {
			out = append(out, t)
		}
	}
	return out
}

// setDeadline records, under 0.2, the check-in time ev sets for cl, or
// clears it when ev sets none (D1). A malformed value is reported by E10
// and sets none.
func (a *auditor) setDeadline(cl *auditClaim, ev *auditEvent) {
	if !a.v02 {
		return
	}
	cl.hasDeadline = false
	// E10 allows the field only on a CLAIM or STATUS (RV72-3).
	if v, ok := ev.entry.Fields["Check in by"]; ok && (ev.entry.Type == "CLAIM" || ev.entry.Type == "STATUS") {
		// A duration counts from the comment's time (the maintainer's
		// decision of 2026-11-26 on PX72-8).
		if d, err := entry.CheckInByDeadlineFrom(v, ev.id(), ev.at); err == nil {
			cl.deadline, cl.hasDeadline = d, true
		}
	}
}

func (a *auditor) add(rule, severity, task string, ids []string, reason string) {
	a.addActors(rule, severity, task, ids, "", "", reason)
}

func (a *auditor) addActors(rule, severity, task string, ids []string, source, target, reason string) {
	a.report.Findings = append(a.report.Findings, AuditFinding{
		Rule: rule, Severity: severity, TaskID: task, EntryIDs: uniqueInOrder(ids),
		SourceActor: source, TargetActor: target, Reason: reason,
	})
}

// sameHolder compares two declared Actor fields pairwise: the product names
// exactly and the models with the #51 rule. There are no global groups
// (PX60-6, PX60-7, CL60-5).
func sameHolder(a, b string) bool { return entry.SameActorHolder(a, b) }

func sameProduct(a, b string) bool { return entry.SameActorProduct(a, b) }

// AuditSnapshot audits a complete issue snapshot against the ledger's
// protocol version: 0.1, or 0.2 with the rules of #67 and #68.
// Each comment is parsed on its own. The --as-of cut applies to every rule:
// comments created after it are not read at all (PX60-11).
func AuditSnapshot(snap *LiveSnapshot, opt AuditOptions) (*AuditReport, error) {
	if err := validateSnapshot(snap); err != nil {
		return nil, err
	}
	// A valid --as-of overrides a missing or malformed captured_at (PX60-23).
	asOf := strings.TrimSpace(opt.AsOf)
	if asOf == "" {
		if !validRFC3339(snap.CapturedAt) {
			return nil, fmt.Errorf("snapshot has no valid captured_at (%q); supply --as-of", snap.CapturedAt)
		}
		asOf = snap.CapturedAt
	}
	asOfTime, err := time.Parse(time.RFC3339, asOf)
	if err != nil {
		return nil, fmt.Errorf("as_of %q is not a valid RFC3339 time", asOf)
	}
	interval, intervalSource, err := selectedStaleInterval(*snap.IssueBody, opt.StaleInterval)
	if err != nil {
		return nil, err
	}
	protocol, protocolSource, err := selectedProtocol(*snap.IssueBody, opt.Protocol)
	if err != nil {
		return nil, err
	}

	report := &AuditReport{
		Repository: snap.Repository, Issue: snap.Issue, AsOf: asOf,
		StaleInterval: durationLabel(interval), IntervalSource: intervalSource,
		Protocol: string(protocol), ProtocolSource: protocolSource,
		OpenClaims: []string{}, ClosedClaims: []string{}, Findings: []AuditFinding{},
	}
	a := &auditor{report: report, v02: protocol.Has02Rules(), protocol: protocol}

	comments := append([]LiveComment(nil), snap.Comments...)
	sortLiveComments(comments)
	var selected []LiveComment
	for _, c := range comments {
		at, _ := time.Parse(time.RFC3339, c.CreatedAt)
		if !at.After(asOfTime) {
			selected = append(selected, c)
		}
	}
	if len(selected) == 0 {
		a.add("COMMENT-BOUNDARY", "blocker", "", nil, "no comment was created at or before the as-of time: nothing was checked")
		finish(report)
		return report, nil
	}

	events, all := a.checkComments(selected, opt)
	claims := a.reduce(events, all, interval, opt)
	a.handovers(events, all, opt)

	openByTask := map[string][]*auditClaim{}
	var tasks []string
	for _, cl := range claims {
		id := cl.event.id()
		if cl.state != "open" {
			report.ClosedClaims = append(report.ClosedClaims, id)
			continue
		}
		task := cl.event.entry.TaskID
		report.OpenClaims = append(report.OpenClaims, id)
		if openByTask[task] == nil {
			tasks = append(tasks, task)
		}
		openByTask[task] = append(openByTask[task], cl)
		age := asOfTime.Sub(cl.lastActivity)
		freshness := "fresh"
		if cl.staleAt(asOfTime, interval) {
			freshness = "stale"
		}
		checkIn := ""
		if cl.hasDeadline {
			checkIn = fmt.Sprintf(" (its check-in time is %s)", cl.deadline.Format(time.RFC3339))
		}
		a.add("OPEN-CLAIM", "advisory", task, []string{id},
			fmt.Sprintf("claim remains %s, %s after its holder's last entry on this task%s; staleness does not close a claim", freshness, age.Round(time.Second), checkIn))
	}
	sort.Strings(report.OpenClaims)
	sort.Strings(report.ClosedClaims)
	for _, task := range tasks {
		group := openByTask[task]
		if len(group) < 2 {
			continue
		}
		var ids []string
		for _, cl := range group {
			ids = append(ids, cl.event.id())
		}
		sort.Strings(ids)
		a.add("SAME-TASK-CONFLICT", "blocker", task, ids,
			"more than one CLAIM remains open for this Task ID; a CLAIM that does not name the earlier one in Supersedes does not resolve the conflict")
	}
	if len(tasks) > 1 {
		var ids []string
		for _, task := range tasks {
			for _, cl := range openByTask[task] {
				ids = append(ids, cl.event.id())
			}
		}
		sort.Strings(ids)
		a.add("SCOPE-REVIEW", "advisory", "", ids, "open claims use different Task IDs; protocol 0.1 requires a person to compare their declared scopes")
	}
	finish(report)
	return report, nil
}

// checkComments runs the existing comment-boundary and E1 to E9 checks on the
// selected comments and returns the entries that take part in ownership, in
// posting order, plus every parsed entry by Entry ID (first one wins).
func (a *auditor) checkComments(selected []LiveComment, opt AuditOptions) ([]*auditEvent, map[string]*auditEvent) {
	raw := make([]ledger.Comment, 0, len(selected))
	parsed := make(map[int64][]entry.Entry, len(selected))
	for _, c := range selected {
		// A fenced block in a comment is quoted text: an entry inside it is
		// not posted. Blanking its lines keeps every line number (PX60-19).
		posted := blankFences(c.Body)
		raw = append(raw, ledger.Comment{ID: c.ID, Body: posted})
		parsed[c.ID] = entry.Parse(normalizePostedComment(posted))
	}

	boundaryBad := map[int64]bool{}
	identityBad := map[int64][]string{}
	commentEntries := func(cid int64) (string, []string) {
		var ids []string
		task := ""
		for _, e := range parsed[cid] {
			if v := strings.TrimSpace(e.Fields["Entry ID"]); v != "" {
				ids = append(ids, v)
			}
			if task == "" {
				task = e.TaskID
			}
		}
		return task, ids
	}
	checked := ledger.CheckCommentsReport(raw, ledger.Options{AllowExternalCites: opt.AllowExternalCites, Protocol: a.protocol.Effective(), Repository: a.report.Repository, Issue: a.report.Issue})
	for _, adv := range checked.Advisories {
		var ids []string
		task := ""
		if m := commentIDRE.FindStringSubmatch(adv); m != nil {
			cid, _ := strconv.ParseInt(m[1], 10, 64)
			task, ids = commentEntries(cid)
		}
		code := "DUPLICATE-ID-CORRECTED"
		if ledger.IsEvidenceKindAdvisory(adv) {
			code = "EVIDENCE-LINK-KIND"
		} else if ledger.IsMalformedIDAdvisory(adv) {
			code = "MALFORMED-ID-CORRECTED"
		}
		a.add(code, "advisory", task, ids, adv)
	}
	for _, problem := range checked.Problems {
		rule := "COMMENT-BOUNDARY"
		if m := entryRuleRE.FindStringSubmatch(problem); m != nil {
			rule = m[1]
		}
		var ids []string
		task := ""
		if m := commentIDRE.FindStringSubmatch(problem); m != nil {
			cid, _ := strconv.ParseInt(m[1], 10, 64)
			if rule == "COMMENT-BOUNDARY" {
				boundaryBad[cid] = true
			}
			if identityRules[rule] {
				identityBad[cid] = appendUnique(identityBad[cid], rule)
			}
			task, ids = commentEntries(cid)
		}
		a.add(rule, "blocker", task, ids, problem)
	}
	for _, c := range selected {
		// Blanking fences cannot make a comment start with its heading
		// (PX60-31): the heading must be the posted first line. A comment
		// already reported for its boundary gets no second finding (PX60-39).
		lines := strings.SplitN(normalizePostedComment(c.Body), "\n", 2)
		posted := strings.SplitN(normalizePostedComment(blankFences(c.Body)), "\n", 2)
		if !boundaryBad[c.ID] && !entry.IsHeading(lines[0]) && entry.IsHeading(posted[0]) {
			boundaryBad[c.ID] = true
			task, ids := commentEntries(c.ID)
			a.add("COMMENT-BOUNDARY", "blocker", task, ids, fmt.Sprintf("comment %d: not an entry: a ledger comment is one entry and starts with its heading, `### TYPE · task ID · actor`", c.ID))
		}
	}

	// Duplicate Entry IDs make every reference to them ambiguous.
	uses := map[string]int{}
	firstComment := map[string]int64{}
	for _, c := range selected {
		for _, e := range parsed[c.ID] {
			if id := strings.TrimSpace(e.Fields["Entry ID"]); id != "" {
				if uses[id] == 0 {
					firstComment[id] = c.ID
				}
				uses[id]++
			}
		}
	}

	all := map[string]*auditEvent{}
	var events []*auditEvent
	for _, c := range selected {
		at, _ := time.Parse(time.RFC3339, c.CreatedAt)
		for _, e := range parsed[c.ID] {
			ev := &auditEvent{entry: e, comment: c, at: at}
			id := ev.id()
			if a.v02 {
				if t, ok := entry.IDTime(id); ok && t.After(at) {
					a.add("ENTRY-ID-AFTER-COMMENT", "advisory", e.TaskID, []string{id},
						fmt.Sprintf("the Entry ID's time, %s, is later than its comment's, %s; protocol 0.2 says it should not be (D8)", t.Format(time.RFC3339), at.UTC().Format(time.RFC3339)))
				} else if ok && at.Sub(t) > farBeforeComment {
					// An ID written first and posted minutes later is normal;
					// more than an hour suggests a wrong clock or a typo
					// (the maintainer's decision of 2026-11-26 on #72).
					a.add("ENTRY-ID-FAR-BEFORE-COMMENT", "advisory", e.TaskID, []string{id},
						fmt.Sprintf("the Entry ID's time, %s, is %s before its comment's, %s: more than an hour, so its clock may be wrong (D8)", t.Format(time.RFC3339), at.Sub(t).Truncate(time.Second), at.UTC().Format(time.RFC3339)))
				}
			}
			if id != "" && all[id] == nil {
				all[id] = ev
			}
			if boundaryBad[c.ID] {
				// The comment is not exactly one entry; the boundary
				// blocker reports it and its entries have no effect.
				if e.Type == "CLAIM" || e.Type == "RELEASE" || e.Type == "OUTCOME" {
					a.add("LIFECYCLE-SKIPPED", "advisory", e.TaskID, []string{id},
						fmt.Sprintf("%s has no ownership effect in this audit because its comment is not exactly one entry", e.Type))
				}
				ev.entry.Fields = withSkipMarker(ev.entry.Fields)
				continue
			}
			var why []string
			if len(identityBad[c.ID]) > 0 {
				why = append(why, "it fails "+strings.Join(identityBad[c.ID], ", "))
			}
			// Under 0.2 a duplicate a CORRECTION repairs leaves the earliest
			// comment its ID (D11): only the later ones are skipped (RV72-1).
			keepsID := checked.Repaired[id] && firstComment[id] == c.ID
			if id != "" && uses[id] > 1 && !keepsID && !contains(identityBad[c.ID], "E2") {
				why = append(why, "its Entry ID is used by more than one entry")
			}
			if id == "" || strings.TrimSpace(e.TaskID) == "" {
				why = append(why, "it has no Entry ID or Task ID")
			}
			if len(why) > 0 {
				if e.Type == "CLAIM" || e.Type == "RELEASE" || e.Type == "OUTCOME" {
					a.add("LIFECYCLE-SKIPPED", "advisory", e.TaskID, []string{id},
						fmt.Sprintf("%s has no ownership effect in this audit because %s, so its identity cannot be compared", e.Type, strings.Join(why, " and ")))
				}
				ev.entry.Fields = withSkipMarker(ev.entry.Fields)
				continue
			}
			events = append(events, ev)
		}
	}
	return events, all
}

// skippedMarker flags, in the audit's own copy, an entry left out of the
// ownership rules.
const skippedMarker = "\x00skipped"

func withSkipMarker(fields map[string]string) map[string]string {
	out := make(map[string]string, len(fields)+1)
	for k, v := range fields {
		out[k] = v
	}
	out[skippedMarker] = "yes"
	return out
}

func isSkipped(ev *auditEvent) bool { return ev != nil && ev.entry.Fields[skippedMarker] != "" }

// reduce applies valid ownership changes in posting order. An invalid
// change is reported and has no effect on later judgements (PX60-8).
func (a *auditor) reduce(events []*auditEvent, all map[string]*auditEvent, interval time.Duration, opt AuditOptions) []*auditClaim {
	claimsByID := map[string]*auditClaim{}
	var claims []*auditClaim
	for _, ev := range events {
		e := ev.entry
		id, task, actor := ev.id(), e.TaskID, ev.actor()
		// Any entry by the holder on this task keeps its open claims live.
		for _, cl := range claims {
			if cl.state == "open" && cl.event.entry.TaskID == task && sameHolder(cl.event.actor(), actor) {
				cl.lastActivity = ev.at
				a.setDeadline(cl, ev)
			}
		}
		switch e.Type {
		case "CLAIM":
			a.claim(ev, all, claimsByID, interval, opt)
			if claimsByID[id] == nil {
				cl := &auditClaim{event: ev, state: "open", lastActivity: ev.at}
				a.setDeadline(cl, ev)
				claims = append(claims, cl)
				claimsByID[id] = cl
			}
		case "RELEASE", "OUTCOME":
			a.closure(ev, all, claimsByID, claims)
		case "DECISION":
			decision := strings.TrimSpace(strings.SplitN(strings.TrimSpace(e.Fields["Decision"]), ",", 2)[0])
			if !strings.EqualFold(decision, "close") {
				break
			}
			if !a.v02 {
				a.add("DECISION-CLOSE-NO-EFFECT", "advisory", task, []string{id},
					"DECISION close has no lifecycle effect in protocol 0.1; issue #20 item 3 remains open")
				break
			}
			// Under 0.2 a DECISION close closes the claims it cites (D3).
			closedAny := false
			for _, citedID := range a.splitCites(e.Fields["Cites"]) {
				if cl := claimsByID[citedID]; cl != nil && cl.state == "open" && eventBefore(cl.event, ev) {
					cl.state = "closed"
					closedAny = true
				}
			}
			if !closedAny {
				a.add("DECISION-CLOSE-NO-OPEN-CLAIM", "advisory", task, []string{id},
					"DECISION close cites no open CLAIM, so it closes nothing")
			}
		}
	}
	return claims
}

// claim judges a CLAIM's Supersedes targets at the CLAIM's own posting time
// and applies them only if every local target is valid.
func (a *auditor) claim(ev *auditEvent, all map[string]*auditEvent, claimsByID map[string]*auditClaim, interval time.Duration, opt AuditOptions) {
	id, task, actor := ev.id(), ev.entry.TaskID, ev.actor()
	type change struct {
		claim    *auditClaim
		revision bool
	}
	var changes []change
	valid := true
	block := func(rule, target, reason string) {
		a.add(rule, "blocker", task, []string{id, target}, reason)
		valid = false
	}
	for _, targetID := range a.splitCites(ev.entry.Fields["Supersedes"]) {
		target := all[targetID]
		if target == nil {
			if opt.AllowExternalCites {
				a.add("EXTERNAL-SUPERSEDES", "advisory", task, []string{id, targetID},
					"Supersedes names an entry outside this snapshot; --allow-external-cites permits the reference, but its type, holder and staleness cannot be checked here")
			} else {
				block("TAKEOVER-TARGET-MISSING", targetID, "Supersedes target is absent from this snapshot")
			}
			continue
		}
		if isSkipped(target) {
			continue // reported as LIFECYCLE-SKIPPED; no derived finding
		}
		claim := claimsByID[targetID]
		switch {
		case target.entry.Type != "CLAIM":
			block("TAKEOVER-TARGET-TYPE", targetID, fmt.Sprintf("Supersedes target is a %s, not a CLAIM", target.entry.Type))
		case !eventBefore(target, ev):
			block("TAKEOVER-TARGET-ORDER", targetID, "Supersedes target is not earlier in GitHub posting order")
		case target.entry.TaskID != task:
			block("TAKEOVER-CROSS-TASK", targetID, "Supersedes target has a different Task ID")
		case claim == nil || claim.state != "open":
			block("TAKEOVER-TARGET-CLOSED", targetID, "Supersedes target is not an open CLAIM when this CLAIM was posted")
		case sameHolder(claim.event.actor(), actor):
			changes = append(changes, change{claim: claim, revision: true})
		case claim.staleAt(ev.at, interval):
			changes = append(changes, change{claim: claim})
		case claim.hasDeadline:
			a.addActors("TAKEOVER-FRESH", "blocker", task, []string{id, targetID}, actor, claim.event.actor(),
				fmt.Sprintf("a different holder's takeover was posted %s after the holder's last entry, before the holder's check-in time, %s",
					ev.at.Sub(claim.lastActivity).Round(time.Second), claim.deadline.Format(time.RFC3339)))
			valid = false
		default:
			a.addActors("TAKEOVER-FRESH", "blocker", task, []string{id, targetID}, actor, claim.event.actor(),
				fmt.Sprintf("a different holder's takeover was posted %s after the holder's last entry, within the %s stale interval",
					ev.at.Sub(claim.lastActivity).Round(time.Second), durationLabel(interval)))
			valid = false
		}
	}
	if !valid {
		return
	}
	for _, c := range changes {
		c.claim.state = "superseded"
		// Under 0.2 a holder's CLAIM that names its own earlier claim in
		// Supersedes is a scope change (D4); an open earlier claim by
		// another holder is still a same-task conflict.
		if c.revision && !a.v02 {
			a.add("SAME-HOLDER-REVISED-CLAIM", "advisory", task, []string{id, c.claim.event.id()},
				"same-holder revised CLAIM is advisory until issue #20 item 4 is decided")
		}
	}
}

// closure applies a RELEASE or OUTCOME. Only cited, earlier, still open
// CLAIMs on the same task are closure targets; a closed, cross-task or later
// CLAIM is not (CG60-5, CG60-9, PX60-10). Only the cited claims change
// (PX60-5).
//
// A handed-off OUTCOME is by the outgoing holder when its author holds an
// earlier open claim on the task, or closes one with it. Roles are assigned
// before any state changes (PX60-22): the outgoing holder is the holder of
// the author's own earliest open claim on the task when it has one (PX60-30),
// otherwise of the earliest cited claim the author may close (its own, or the
// same product's on another model). That holder's cited claims close, or,
// when none is cited, the open claims on the task that match both that holder
// and the author (PX60-36, PX60-41); every other cited
// CLAIM is the next holder's, whenever it was posted, and is not closed
// (maintainer decision 1 of 2026-11-22 on #20). A handed-off OUTCOME by anyone
// else keeps the ordinary rules and names no next holder.
func (a *auditor) closure(ev *auditEvent, all map[string]*auditEvent, claimsByID map[string]*auditClaim, claims []*auditClaim) {
	e := ev.entry
	id, task, actor := ev.id(), e.TaskID, ev.actor()
	var eligible, wrong []*auditClaim
	citesSkipped := false
	for _, citedID := range a.splitCites(e.Fields["Cites"]) {
		if isSkipped(all[citedID]) {
			citesSkipped = true
			continue
		}
		cl := claimsByID[citedID]
		if cl == nil || cl.state != "open" || cl.event.entry.TaskID != task || !eventBefore(cl.event, ev) {
			continue
		}
		if sameProduct(actor, cl.event.actor()) {
			eligible = append(eligible, cl)
		} else {
			wrong = append(wrong, cl)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool { return eventBefore(eligible[i].event, eligible[j].event) })
	closers := eligible
	own := ownOpenClaim(ev, claims)
	if isHandover(e) && (len(eligible) > 0 || own != nil) {
		ev.outgoing = true
		// The outgoing holder is the author when it holds an open claim on the
		// task (PX60-30); otherwise the holder of the earliest cited claim it
		// may close. A cited claim by any other holder is the next holder's.
		if own != nil {
			ev.outgoingActor = own.event.actor()
		} else {
			ev.outgoingActor = eligible[0].event.actor()
		}
		closers = nil
		for _, cl := range eligible {
			if sameHolder(ev.outgoingActor, cl.event.actor()) {
				closers = append(closers, cl)
			}
		}
		wrong = nil
	}
	ev.closeTargets = map[string]bool{}
	for _, cl := range closers {
		ev.closeTargets[cl.event.id()] = true
	}
	if len(closers) == 0 {
		for _, cl := range wrong {
			ev.closeTargets[cl.event.id()] = true
		}
		// A different product cannot close another holder's claim.
		for _, cl := range wrong {
			tid, ta := cl.event.id(), cl.event.actor()
			a.addActors("NON-HOLDER-"+e.Type, "blocker", task, []string{id, tid}, actor, ta,
				fmt.Sprintf("%s by declared Actor %q cannot close claim %s held by declared Actor %q", e.Type, actor, tid, ta))
		}
		if e.Type == "RELEASE" {
			if len(wrong) == 0 && !citesSkipped {
				a.add("RELEASE-NO-HOLDER-CLAIM", "blocker", task, []string{id},
					"a RELEASE must cite at least one earlier open CLAIM on this task by its own holder; a STATUS, a closed, cross-task or later CLAIM is not enough")
			}
			return
		}
		// An OUTCOME that cites no eligible claim closes its holder's open
		// claims on this task (protocol 0.1, Cites optional; decision 1 of
		// 2026-11-22 on #20), even beside a blocked citation (CG60-8). For a
		// handover a claim must match both the outgoing holder and the author,
		// since a generic model matches models that differ from each other
		// (PX60-41), and a cited claim is the next holder's, so it stays open
		// (PX60-36).
		holder := actor
		cited := map[string]bool{}
		if ev.outgoing {
			holder = ev.outgoingActor
			for _, citedID := range a.splitCites(e.Fields["Cites"]) {
				cited[citedID] = true
			}
		}
		for _, cl := range claims {
			if cl.state == "open" && cl.event.entry.TaskID == task && sameHolder(holder, cl.event.actor()) &&
				sameHolder(actor, cl.event.actor()) && !cited[cl.event.id()] {
				cl.state = "closed"
			}
		}
		return
	}
	newState := "closed"
	if e.Type == "RELEASE" {
		newState = "released"
	}
	for _, cl := range closers {
		cl.state = newState
		// Decision of 2026-11-21: the same product on a different model
		// closes the cited claim, with an advisory.
		if !sameHolder(actor, cl.event.actor()) {
			tid, ta := cl.event.id(), cl.event.actor()
			a.addActors("HOLDER-MODEL-MISMATCH", "advisory", task, []string{id, tid}, actor, ta,
				fmt.Sprintf("%s by declared Actor %q closes claim %s, which the same product declared on a different model, %q", e.Type, actor, tid, ta))
		}
	}
}

// ownOpenClaim returns the earliest open CLAIM on ev's task, posted before
// ev, by ev's own holder; nil if there is none.
func ownOpenClaim(ev *auditEvent, claims []*auditClaim) *auditClaim {
	for _, cl := range claims {
		if cl.state == "open" && cl.event.entry.TaskID == ev.entry.TaskID &&
			eventBefore(cl.event, ev) && sameHolder(ev.actor(), cl.event.actor()) {
			return cl
		}
	}
	return nil
}

// isHandover reports whether an entry is an OUTCOME with Result handed off.
func isHandover(e entry.Entry) bool {
	return e.Type == "OUTCOME" && strings.EqualFold(strings.TrimSpace(e.Fields["Result"]), "handed off")
}

// handovers checks that each handed-off OUTCOME names a CLAIM that is in the
// snapshot, on the same task and by another holder. The order of the two
// does not matter (maintainer decision 1 of 2026-11-22 on #20).
func (a *auditor) handovers(events []*auditEvent, all map[string]*auditEvent, opt AuditOptions) {
	for _, ev := range events {
		e := ev.entry
		if !isHandover(e) {
			continue
		}
		namesSkipped := false
		for _, citedID := range a.splitCites(e.Fields["Cites"]) {
			if next := all[citedID]; isSkipped(next) && next.entry.Type == "CLAIM" {
				namesSkipped = true
			}
		}
		if namesSkipped {
			// A handover naming a skipped CLAIM adds no handover finding, from
			// any author and whatever task that CLAIM is on (decision 2 of
			// 2026-11-22 on #20, PX60-34, PX60-38).
			continue
		}
		if !ev.outgoing {
			a.add("HANDOVER-MISSING-CLAIM", "blocker", e.TaskID, []string{ev.id()},
				"Result is handed off, but its author holds no open claim on this task and closes none with it, so it cannot hand the task over")
			continue
		}
		found := false
		var external []string
		for _, citedID := range a.splitCites(e.Fields["Cites"]) {
			next := all[citedID]
			if next == nil {
				if opt.AllowExternalCites {
					external = append(external, citedID)
				}
				continue
			}
			if next.entry.Type == "CLAIM" && next.entry.TaskID == e.TaskID && !ev.closeTargets[citedID] &&
				(isSkipped(next) || !sameHolder(ev.outgoingActor, next.actor())) {
				found = true
			}
		}
		switch {
		case found:
		case len(external) > 0:
			a.add("HANDOVER-EXTERNAL-CLAIM", "advisory", e.TaskID, append([]string{ev.id()}, external...),
				"handover names an entry outside this snapshot; --allow-external-cites permits it, but the next holder's CLAIM cannot be checked here")
		default:
			a.add("HANDOVER-MISSING-CLAIM", "blocker", e.TaskID, []string{ev.id()},
				"Result is handed off but Cites does not name a CLAIM in this snapshot by the next holder on this task")
		}
	}
}

// finish sorts and de-duplicates the findings and counts them.
func finish(report *AuditReport) {
	sort.SliceStable(report.Findings, func(i, j int) bool {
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
		if x, y := strings.Join(a.EntryIDs, ","), strings.Join(b.EntryIDs, ","); x != y {
			return x < y
		}
		if a.SourceActor != b.SourceActor {
			return a.SourceActor < b.SourceActor
		}
		if a.TargetActor != b.TargetActor {
			return a.TargetActor < b.TargetActor
		}
		return a.Reason < b.Reason
	})
	seen := map[string]bool{}
	deduped := report.Findings[:0]
	for _, f := range report.Findings {
		key := strings.Join([]string{f.Severity, f.Rule, f.TaskID, strings.Join(f.EntryIDs, ","), f.SourceActor, f.TargetActor, f.Reason}, "|")
		if !seen[key] {
			seen[key] = true
			deduped = append(deduped, f)
		}
	}
	report.Findings = deduped
	report.Blockers, report.Advisories = 0, 0
	for _, f := range report.Findings {
		if f.Severity == "blocker" {
			report.Blockers++
		} else {
			report.Advisories++
		}
	}
}

// Text renders the report. Each finding lists its source entry first, then
// its targets.
func (r *AuditReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Live ledger: %s#%d\nAs of: %s\nStale interval: %s (source: %s)\nProtocol: %s (source: %s)\n",
		r.Repository, r.Issue, r.AsOf, r.StaleInterval, r.IntervalSource, r.Protocol, r.ProtocolSource)
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "%s %s task=%s entries=%s", strings.ToUpper(f.Severity), f.Rule, valueOrDash(f.TaskID), strings.Join(f.EntryIDs, ","))
		if f.SourceActor != "" {
			fmt.Fprintf(&b, " source_actor=%q", f.SourceActor)
		}
		if f.TargetActor != "" {
			fmt.Fprintf(&b, " target_actor=%q", f.TargetActor)
		}
		fmt.Fprintf(&b, ": %s\n", f.Reason)
	}
	fmt.Fprintf(&b, "Open claims: %s\nClosed claims: %s\nBlockers: %d\nAdvisories: %d\n",
		strings.Join(r.OpenClaims, ","), strings.Join(r.ClosedClaims, ","), r.Blockers, r.Advisories)
	return b.String()
}

// eventBefore orders by created_at, then comment ID (PX60-12).
func eventBefore(a, b *auditEvent) bool {
	if a.at.Equal(b.at) {
		return a.comment.ID < b.comment.ID
	}
	return a.at.Before(b.at)
}

// normalizePostedComment trims a comment as ledger.CheckComments does, so a
// leading blank line or a one-to-three-space indent is read the same way.
func normalizePostedComment(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	if len(lines) > 0 {
		if n := len(lines[0]) - len(strings.TrimLeft(lines[0], " ")); n > 0 && n <= 3 {
			lines[0] = lines[0][n:]
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if n := len(lines); n > 0 {
		lines[n-1] = strings.TrimRight(lines[n-1], " \t")
	}
	return strings.Join(lines, "\n")
}

// selectedStaleInterval returns the stale interval and where it came from:
// --stale-interval, the opening post's Stale interval field, or protocol
// 0.1's 24 hours. The field is read by openingPostFieldLine, which ignores
// lines inside fenced blocks and fields nested inside another list item
// (PX60-25).
func selectedStaleInterval(issueBody, override string) (time.Duration, string, error) {
	if strings.TrimSpace(override) != "" {
		d, err := parseInterval(override)
		if err != nil {
			return 0, "", fmt.Errorf("--stale-interval %q is invalid: %w", override, err)
		}
		return d, "--stale-interval", nil
	}
	line, found, err := openingPostFieldLine(issueBody, "Stale interval", staleFieldRE)
	if err != nil {
		return 0, "", err
	}
	if !found {
		return 24 * time.Hour, "protocol default", nil
	}
	m := staleFieldRE.FindStringSubmatch(line)
	if m == nil {
		return 0, "", fmt.Errorf("issue opening post has an invalid Stale interval declaration: %q", strings.TrimSpace(line))
	}
	d, err := parseInterval(m[1] + " " + m[2])
	if err != nil {
		return 0, "", fmt.Errorf("issue opening post has an invalid Stale interval: %w", err)
	}
	return d, "issue body", nil
}

// DeclaredProtocol returns the protocol version a ledger snapshot's opening
// post declares, or 0.1 when it declares none: the version the audit uses
// when --protocol is not given. The ledger command passes it to the entries
// check too, so one command checks one ledger under one version (decision
// D2 B on PR #123).
func DeclaredProtocol(path string) (entry.Protocol, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var snap LiveSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	if err := validateSnapshot(&snap); err != nil {
		return "", err
	}
	p, _, err := selectedProtocol(*snap.IssueBody, "")
	return p, err
}

// selectedProtocol returns the ledger's protocol version and where it came
// from: --protocol, the opening post's Protocol version field, or 0.1. The
// flag wins over the opening post, as --stale-interval does (decision on
// #66). Nothing branches on 0.2 yet: the 0.2 rules arrive with #67 and #68.
func selectedProtocol(issueBody, override string) (entry.Protocol, string, error) {
	if strings.TrimSpace(override) != "" {
		p, err := entry.ParseProtocol(override)
		if err != nil {
			return "", "", fmt.Errorf("--protocol %q is invalid: %w", override, err)
		}
		return p, "--protocol", nil
	}
	line, found, err := openingPostFieldLine(issueBody, "Protocol version", protocolFieldLineRE)
	if err != nil {
		return "", "", err
	}
	if !found {
		return entry.Protocol01, "default", nil
	}
	m := protocolFieldLineRE.FindStringSubmatch(line)
	if m == nil {
		return "", "", fmt.Errorf("issue opening post has an invalid Protocol version declaration: %q", strings.TrimSpace(line))
	}
	p, err := entry.ParseProtocol(m[1])
	if err != nil {
		return "", "", fmt.Errorf("issue opening post has an invalid Protocol version: %w", err)
	}
	return p, "opening post", nil
}

// openingPostFieldLine returns the opening post's declaration of the named
// field: its top-level "- **<label>:**" list item, if the post has one.
// Lines inside fenced blocks are examples, not declarations, and so is a
// field nested inside another list item (PX60-25); a fence opened inside a
// list item ends with that item, a thematic break is not a list item, and a
// quoted line is not a top-level item (PX60-33, CG60-11).
//
// Each declaration is checked against valueRE as it is found, before the
// next one is read, so an invalid first declaration is reported as invalid
// even when a second one follows, as the scan did before it was shared
// (CG70-3, PX70-4).
func openingPostFieldLine(issueBody, label string, valueRE *regexp.Regexp) (string, bool, error) {
	fieldLineRE := regexp.MustCompile(`^ {0,3}[-*] \*\*` + regexp.QuoteMeta(label) + `:\*\*`)
	var value string
	found := false
	var fenceChar byte
	fenceLen := 0
	// open holds the content columns of the list items the current line may
	// sit inside; a list item inside one of them is nested.
	var open []int
	// fenceIn is the content column of the list item a fence was opened
	// in, if any: the fence ends with that item (PX60-33).
	fenceIn := 0
	for _, line := range strings.Split(strings.ReplaceAll(issueBody, "\r\n", "\n"), "\n") {
		blank := strings.TrimSpace(line) == ""
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if fenceLen > 0 {
			if !blank && fenceIn > 0 && indent < fenceIn {
				fenceChar, fenceLen, fenceIn = 0, 0, 0 // the item ended; read this line normally
			} else {
				if ch, n, info, ok := fenceMarker(line); ok && ch == fenceChar && n >= fenceLen && strings.TrimSpace(info) == "" {
					fenceChar, fenceLen, fenceIn = 0, 0, 0
				}
				continue
			}
		}
		if blank {
			continue
		}
		for len(open) > 0 && open[len(open)-1] > indent {
			open = open[:len(open)-1]
		}
		if ch, n, _, ok := fenceMarker(line); ok {
			fenceChar, fenceLen, fenceIn = ch, n, 0
			if len(open) > 0 {
				fenceIn = open[len(open)-1]
			}
			continue
		}
		if thematicBreakRE.MatchString(line) {
			// A thematic break such as "- - -" is not a list item (PX60-33).
			// It ends only the lists it is outside of, which the indentation
			// check above has already closed: a break inside a list item keeps
			// that item open (CG60-11, PX60-37).
			continue
		}
		nested := false
		if m := listItemRE.FindString(line); m != "" {
			nested = len(open) > 0
			open = append(open, len(m))
		}
		if nested || !fieldLineRE.MatchString(line) {
			continue
		}
		if valueRE != nil && !valueRE.MatchString(line) {
			return "", false, fmt.Errorf("issue opening post has an invalid %s declaration: %q", label, strings.TrimSpace(line))
		}
		if found {
			return "", false, fmt.Errorf("issue opening post declares the %s more than once", label)
		}
		value, found = line, true
	}
	return value, found, nil
}

// fenceMarker reports a fence line: up to three spaces, then three or more
// backticks or tildes, and the rest of the line.
func fenceMarker(line string) (byte, int, string, bool) {
	t := strings.TrimLeft(line, " ")
	if len(line)-len(t) > 3 || len(t) < 3 || (t[0] != '`' && t[0] != '~') {
		return 0, 0, "", false
	}
	n := 0
	for n < len(t) && t[n] == t[0] {
		n++
	}
	if n < 3 || t[0] == '`' && strings.Contains(t[n:], "`") {
		// A backtick fence's info string cannot hold a backtick, as in the
		// entry parser and CommonMark (PX60-32).
		return 0, 0, "", false
	}
	return t[0], n, t[n:], true
}

func parseInterval(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if d, err := time.ParseDuration(value); err == nil {
		if d <= 0 {
			return 0, errors.New("interval must be positive")
		}
		return d, nil
	}
	parts := strings.Fields(strings.ToLower(value))
	if len(parts) != 2 {
		return 0, errors.New("want a Go duration such as 24h, or a number and hours, minutes, seconds or days")
	}
	n, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || n <= 0 {
		return 0, errors.New("interval must be positive")
	}
	var unit time.Duration
	switch parts[1] {
	case "h", "hr", "hrs", "hour", "hours":
		unit = time.Hour
	case "m", "min", "mins", "minute", "minutes":
		unit = time.Minute
	case "s", "sec", "secs", "second", "seconds":
		unit = time.Second
	case "d", "day", "days":
		unit = 24 * time.Hour
	default:
		return 0, fmt.Errorf("unsupported interval unit %q", parts[1])
	}
	d := time.Duration(n * float64(unit))
	if d <= 0 {
		return 0, errors.New("interval is too small")
	}
	return d, nil
}

func durationLabel(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

func uniqueInOrder(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range values {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func appendUnique(values []string, v string) []string {
	if contains(values, v) {
		return values
	}
	return append(values, v)
}

func contains(values []string, v string) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}

// validRFC3339 accepts a time Go's RFC3339 parser accepts, and refuses
// surrounding spaces instead of trimming them, so a time is parsed one way
// everywhere (PX60-20, PX60-35).
func validRFC3339(value string) bool {
	_, err := time.Parse(time.RFC3339, value)
	return err == nil && value == strings.TrimSpace(value)
}

// blankFences replaces every line of a fenced block, its fences included,
// with an empty line. A fence the comment leaves open runs to its end, as
// GitHub renders it.
func blankFences(body string) string {
	lines := strings.Split(body, "\n")
	var ch byte
	n := 0
	for i, line := range lines {
		c, k, info, ok := fenceMarker(strings.TrimRight(line, "\r"))
		switch {
		case n == 0 && ok:
			ch, n = c, k
		case n > 0 && ok && c == ch && k >= n && strings.TrimSpace(info) == "":
			n = 0
		case n == 0:
			continue
		}
		lines[i] = ""
	}
	return strings.Join(lines, "\n")
}

func valueOrDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}
