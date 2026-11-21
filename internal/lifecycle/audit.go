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
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ShamikM88/check-your-agents/internal/entry"
	"github.com/ShamikM88/check-your-agents/internal/ledger"
)

var (
	liveRepositoryRE = regexp.MustCompile("^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")
	entryRuleRE      = regexp.MustCompile("\\b(E[1-9]):")
	commentIDRE      = regexp.MustCompile("^comment ([0-9]+)")
	staleFieldRE     = regexp.MustCompile("^ *- \\*\\*Stale interval:\\*\\* *([0-9]+(?:\\.[0-9]+)?) +(hours?|minutes?|seconds?|days?)\\b")
	fenceStartRE     = regexp.MustCompile("^ {0,3}([\\x60]{3,}|~{3,})")
)

type LiveSnapshot struct {
	Repository   string        `json:"repository"`
	Issue        int           `json:"issue"`
	IssueBody    *string       `json:"issue_body"`
	CapturedAt   string        `json:"captured_at"`
	CommentCount int           `json:"comment_count"`
	Comments     []LiveComment `json:"comments"`
}

type LiveComment struct {
	ID        int64  `json:"id"`
	HTMLURL   string `json:"html_url"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AuditOptions struct {
	AsOf               string
	StaleInterval      string
	AllowExternalCites bool
}

type AuditFinding struct {
	Rule        string   `json:"rule"`
	Severity    string   `json:"severity"`
	TaskID      string   `json:"task_id,omitempty"`
	EntryIDs    []string `json:"entry_ids,omitempty"`
	SourceActor string   `json:"source_actor,omitempty"`
	TargetActor string   `json:"target_actor,omitempty"`
	Reason      string   `json:"reason"`
}

type AuditReport struct {
	Repository     string         `json:"repository"`
	Issue          int            `json:"issue"`
	AsOf           string         `json:"as_of"`
	StaleInterval  string         `json:"stale_interval"`
	IntervalSource string         `json:"stale_interval_source"`
	Blockers       int            `json:"blockers"`
	Advisories     int            `json:"advisories"`
	OpenClaims     []string       `json:"open_claims"`
	ClosedClaims   []string       `json:"closed_claims"`
	Findings       []AuditFinding `json:"findings"`
}

type githubIssueMetadata struct {
	Number   int     `json:"number"`
	Body     *string `json:"body"`
	Comments int     `json:"comments"`
}
type githubIssueComment struct {
	ID        int64  `json:"id"`
	HTMLURL   string `json:"html_url"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
type auditEvent struct {
	entry   entry.Entry
	comment LiveComment
	at      time.Time
}
type auditClaim struct {
	event        *auditEvent
	state        string
	lastActivity time.Time
}

// ExportViaGh reads one issue and all its pages through the user's gh auth.
// It never reads, stores or prints an authentication token.
func ExportViaGh(ownerRepo string, issue int, path string) error {
	if !liveRepositoryRE.MatchString(ownerRepo) || strings.Contains(ownerRepo, "..") {
		return errors.New("repository must be owner/repo")
	}
	if issue < 1 { return errors.New("issue number must be positive") }
	if strings.TrimSpace(path) == "" { return errors.New("snapshot output path is required") }

	issueOut, issueErr, err := runGH("api", fmt.Sprintf("repos/%s/issues/%d", ownerRepo, issue))
	if err != nil { return ghFailure("read issue metadata", err, issueErr) }
	var meta githubIssueMetadata
	if err := json.Unmarshal(issueOut, &meta); err != nil {
		return fmt.Errorf("could not decode issue metadata: %w", err)
	}
	if meta.Number != issue || meta.Body == nil || meta.Comments < 1 {
		return fmt.Errorf("incomplete issue metadata: expected issue %d with an opening body and at least one comment", issue)
	}

	commentOut, commentErr, err := runGH("api", "--paginate",
		fmt.Sprintf("repos/%s/issues/%d/comments?per_page=100", ownerRepo, issue))
	if err != nil { return ghFailure("read all issue comments", err, commentErr) }
	raw, err := decodeCommentPages(commentOut)
	if err != nil { return fmt.Errorf("could not decode paginated issue comments: %w", err) }
	if len(raw) != meta.Comments {
		return fmt.Errorf("incomplete snapshot: issue reports %d comments but gh api returned %d", meta.Comments, len(raw))
	}

	snap := LiveSnapshot{
		Repository: ownerRepo, Issue: issue, IssueBody: meta.Body,
		CapturedAt: time.Now().UTC().Format(time.RFC3339), CommentCount: meta.Comments,
		Comments: make([]LiveComment, 0, len(raw)),
	}
	seen := map[int64]bool{}
	for _, c := range raw {
		if c.ID < 1 || seen[c.ID] || strings.TrimSpace(c.Body) == "" ||
			!validRFC3339(c.CreatedAt) || !validRFC3339(c.UpdatedAt) ||
			!validCommentURL(ownerRepo, issue, c.ID, c.HTMLURL) {
			return fmt.Errorf("incomplete snapshot: comment %d has duplicate ID or missing/invalid body, URL or timestamps", c.ID)
		}
		seen[c.ID] = true
		snap.Comments = append(snap.Comments, LiveComment{
			ID: c.ID, HTMLURL: c.HTMLURL, Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		})
	}
	sortLiveComments(snap.Comments)

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil { return fmt.Errorf("encode snapshot: %w", err) }
	data = append(data, '\n')
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil { return fmt.Errorf("write snapshot %s: %w", path, err) }
	if err := f.Chmod(0600); err != nil { _ = f.Close(); return fmt.Errorf("restrict snapshot permissions: %w", err) }
	if _, err := f.Write(data); err != nil { _ = f.Close(); return fmt.Errorf("write snapshot %s: %w", path, err) }
	if err := f.Close(); err != nil { return fmt.Errorf("close snapshot %s: %w", path, err) }
	return nil
}

func runGH(args ...string) ([]byte, []byte, error) {
	cmd := exec.Command("gh", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}
func ghFailure(action string, err error, stderr []byte) error {
	msg := strings.TrimSpace(string(stderr))
	if msg == "" { return fmt.Errorf("could not %s with gh api: %w", action, err) }
	return fmt.Errorf("could not %s with gh api: %s", action, msg)
}

// decodeCommentPages accepts one array, a slurped array of arrays, or separate
// JSON arrays emitted for individual pages by gh api --paginate.
func decodeCommentPages(data []byte) ([]githubIssueComment, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var all []githubIssueComment
	for {
		var raw json.RawMessage
		err := decoder.Decode(&raw)
		if err == io.EOF { break }
		if err != nil { return nil, err }
		var page []githubIssueComment
		if err := json.Unmarshal(raw, &page); err == nil {
			all = append(all, page...)
			continue
		}
		var nested [][]githubIssueComment
		if err := json.Unmarshal(raw, &nested); err == nil {
			for _, p := range nested { all = append(all, p...) }
			continue
		}
		return nil, errors.New("paginated response was not an array of issue comments")
	}
	return all, nil
}

func validCommentURL(repository string, issue int, commentID int64, raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" ||
		u.User != nil || u.Opaque != "" || u.RawQuery != "" { return false }
	return u.Path == fmt.Sprintf("/%s/issues/%d", repository, issue) &&
		u.Fragment == fmt.Sprintf("issuecomment-%d", commentID)
}
func sortLiveComments(cs []LiveComment) {
	sort.Slice(cs, func(i,j int) bool {
		a,_:=time.Parse(time.RFC3339,cs[i].CreatedAt); b,_:=time.Parse(time.RFC3339,cs[j].CreatedAt)
		if a.Equal(b) { return cs[i].ID < cs[j].ID }; return a.Before(b)
	})
}

func AuditFile(path string, opt AuditOptions) (*AuditReport, error) {
	data, err := os.ReadFile(path)
	if err != nil { return nil, err }
	var snap LiveSnapshot
	if err := json.Unmarshal(data, &snap); err != nil { return nil, fmt.Errorf("parse snapshot %s: %w", path, err) }
	return AuditSnapshot(&snap, opt)
}

// AuditSnapshot parses each comment in isolation. GitHub Source URI and Time
// remain typed values and are never injected into entry Markdown.
func AuditSnapshot(snap *LiveSnapshot, opt AuditOptions) (*AuditReport, error) {
	if snap == nil { return nil, errors.New("snapshot is nil") }
	if !liveRepositoryRE.MatchString(snap.Repository) || strings.Contains(snap.Repository,"..") || snap.Issue<1 {
		return nil, errors.New("snapshot repository or issue number is invalid")
	}
	if snap.IssueBody == nil { return nil, errors.New("incomplete snapshot: issue_body is missing") }
	if snap.CommentCount < 1 || snap.CommentCount != len(snap.Comments) {
		return nil, fmt.Errorf("incomplete snapshot: issue declares %d comments but snapshot contains %d", snap.CommentCount,len(snap.Comments))
	}
	if !validRFC3339(snap.CapturedAt) && strings.TrimSpace(opt.AsOf)=="" {
		return nil, errors.New("snapshot has no valid captured_at; supply --as-of")
	}
	asOf:=strings.TrimSpace(opt.AsOf); if asOf=="" { asOf=snap.CapturedAt }
	asOfTime,err:=time.Parse(time.RFC3339,asOf); if err!=nil { return nil,fmt.Errorf("as_of %q is not a valid RFC3339 time",asOf) }
	interval,intervalSource,err:=selectedStaleInterval(*snap.IssueBody,opt.StaleInterval); if err!=nil{return nil,err}

	comments:=append([]LiveComment(nil),snap.Comments...)
	seenIDs:=map[int64]bool{}
	for _,c:=range comments {
		if c.ID<1 || seenIDs[c.ID] || strings.TrimSpace(c.Body)=="" ||
			!validRFC3339(c.CreatedAt) || !validRFC3339(c.UpdatedAt) ||
			!validCommentURL(snap.Repository,snap.Issue,c.ID,c.HTMLURL) {
			return nil,fmt.Errorf("incomplete snapshot: comment %d has duplicate ID or missing/invalid body, URL or timestamps",c.ID)
		}
		seenIDs[c.ID]=true
	}
	sortLiveComments(comments)

	report:=&AuditReport{
		Repository:snap.Repository,Issue:snap.Issue,AsOf:asOf,
		StaleInterval:durationLabel(interval),IntervalSource:intervalSource,
		OpenClaims:[]string{},ClosedClaims:[]string{},Findings:[]AuditFinding{},
	}
	add:=func(rule,severity,task string,ids []string,reason string){
		report.Findings=append(report.Findings,AuditFinding{Rule:rule,Severity:severity,TaskID:task,EntryIDs:uniqueInOrder(ids),Reason:reason})
	}
	addActors:=func(rule,severity,task string,ids []string,sourceActor,targetActor,reason string){
		report.Findings=append(report.Findings,AuditFinding{Rule:rule,Severity:severity,TaskID:task,EntryIDs:uniqueInOrder(ids),SourceActor:sourceActor,TargetActor:targetActor,Reason:reason})
	}

	// The as-of filter is applied before boundaries, E1-E9, and lifecycle rules.
	var selected []LiveComment
	for _,c:=range comments{
		at,_:=time.Parse(time.RFC3339,c.CreatedAt); if !at.After(asOfTime){selected=append(selected,c)}
	}
	raw:=make([]ledger.Comment,0,len(selected))
	parsed:=make(map[int64][]entry.Entry,len(selected))
	for _,c:=range selected{
		raw=append(raw,ledger.Comment{ID:c.ID,Body:c.Body})
		parsed[c.ID]=entry.Parse(normalizePostedComment(c.Body))
	}
	// Reuse ledger.CheckComments for per-comment shape and cross-entry E1-E9.
	// A malformed comment is reported and excluded from ownership processing,
	// preventing an E4 error from multiplying into lifecycle findings.
	problems:=ledger.CheckComments(raw,ledger.Options{AllowExternalCites:opt.AllowExternalCites})
	invalid:=map[int64]bool{}
	for _,problem:=range problems{
		m:=commentIDRE.FindStringSubmatch(problem)
		var ids []string; task:=""
		if m!=nil{
			cid,_:=strconv.ParseInt(m[1],10,64); invalid[cid]=true
			for _,e:=range parsed[cid]{if v:=strings.TrimSpace(e.Fields["Entry ID"]);v!=""{ids=append(ids,v)};if task==""{task=e.TaskID}}
		}
		rule:="COMMENT-BOUNDARY";if er:=entryRuleRE.FindStringSubmatch(problem);er!=nil{rule=er[1]}
		add(rule,"blocker",task,ids,problem)
	}
	// A duplicate Entry ID invalidates all comments carrying that identity.
	idComments:=map[string][]int64{}
	for cid,es:=range parsed{for _,e:=range es{if id:=strings.TrimSpace(e.Fields["Entry ID"]);id!=""{idComments[id]=append(idComments[id],cid)}}}
	for _,cids:=range idComments{if len(cids)>1{for _,cid:=range cids{invalid[cid]=true}}}

	var events []*auditEvent
	byID:=map[string]*auditEvent{}
	for _,c:=range selected{
		if invalid[c.ID]{continue}
		at,_:=time.Parse(time.RFC3339,c.CreatedAt)
		for _,e:=range parsed[c.ID]{
			id:=strings.TrimSpace(e.Fields["Entry ID"]);if id==""||strings.TrimSpace(e.TaskID)==""{continue}
			ev:=&auditEvent{entry:e,comment:c,at:at};events=append(events,ev);byID[id]=ev
		}
	}
	for _,ev:=range events{
		if !validCommentURL(snap.Repository,snap.Issue,ev.comment.ID,ev.comment.HTMLURL)||!validRFC3339(ev.comment.CreatedAt){
			add("E8","blocker",ev.entry.TaskID,[]string{ev.entry.Fields["Entry ID"]},"exported entry requires a valid typed Source URI and Time taken from the GitHub comment")
		}
	}
	if len(selected)==0{add("COMMENT-BOUNDARY","blocker","","","no comment exists at the requested as-of time")}

	claimsByID:=map[string]*auditClaim{}
	var claims []*auditClaim
	for _,ev:=range events{
		e:=ev.entry;id:=strings.TrimSpace(e.Fields["Entry ID"]);task:=e.TaskID;actor:=strings.TrimSpace(e.Fields["Actor"])
		// Each holder's own event resets its still-open claims on this task.
		for _,cl:=range claims{
			if cl.state=="open"&&cl.event.entry.TaskID==task&&entry.SameActorHolder(cl.event.entry.Fields["Actor"],actor){cl.lastActivity=ev.at}
		}
		switch e.Type{
		case "CLAIM":
			type action struct{claim *auditClaim; advisory bool}
			var actions []action; invalidTakeover:=false
			for _,targetID:=range splitCites(e.Fields["Supersedes"]){
				targetEvent,exists:=byID[targetID]
				if !exists{
					if opt.AllowExternalCites{add("EXTERNAL-SUPERSEDES","advisory",task,[]string{id,targetID},"Supersedes refers to a claim outside this snapshot; local ownership cannot be changed for that reference")}else{
						add("TAKEOVER-TARGET-MISSING","blocker",task,[]string{id,targetID},"Supersedes target is absent from this snapshot");invalidTakeover=true
					}
					continue
				}
				target:=claimsByID[targetID]
				switch{
				case targetEvent.entry.Type!="CLAIM":
					add("TAKEOVER-TARGET-TYPE","blocker",task,[]string{id,targetID},"Supersedes target is not a CLAIM");invalidTakeover=true
				case !eventBefore(targetEvent,ev):
					add("TAKEOVER-TARGET-ORDER","blocker",task,[]string{id,targetID},"Supersedes target is not earlier in GitHub posting order");invalidTakeover=true
				case targetEvent.entry.TaskID!=task:
					add("TAKEOVER-CROSS-TASK","blocker",task,[]string{id,targetID},"Supersedes target has a different Task ID");invalidTakeover=true
				case target==nil||target.state!="open":
					add("TAKEOVER-TARGET-CLOSED","blocker",task,[]string{id,targetID},"Supersedes target is not an open CLAIM at this posting time");invalidTakeover=true
				case entry.SameActorHolder(target.event.entry.Fields["Actor"],actor):
					actions=append(actions,action{claim:target,advisory:true})
				case ev.at.Sub(target.lastActivity)>interval:
					actions=append(actions,action{claim:target})
				default:
					add("TAKEOVER-FRESH","blocker",task,[]string{id,targetID},fmt.Sprintf("different-holder takeover was posted after %s, before the holder's stale interval elapsed",ev.at.Sub(target.lastActivity).Round(time.Second)));invalidTakeover=true
				}
			}
			// Do not apply any target changes unless every local target was valid.
			if !invalidTakeover{
				for _,a:=range actions{
					a.claim.state="superseded"
					if a.advisory{add("SAME-HOLDER-REVISED-CLAIM","advisory",task,[]string{id,a.claim.event.entry.Fields["Entry ID"]},"same-holder revised CLAIM is advisory until issue #20 item 4 is decided")}
				}
			}
			cl:=&auditClaim{event:ev,state:"open",lastActivity:ev.at};claims=append(claims,cl);claimsByID[id]=cl

		case "RELEASE","OUTCOME":
			handover:=e.Type=="OUTCOME"&&strings.EqualFold(strings.TrimSpace(e.Fields["Result"]),"handed off")
			var eligible,wrong []*auditClaim
			for _,citedID:=range splitCites(e.Fields["Cites"]){
				target:=claimsByID[citedID]
				if target==nil||target.event.entry.TaskID!=task||!eventBefore(target.event,ev){continue}
				// A later next-holder CLAIM is a handover destination, not a closure target.
				if handover&&!entry.SameActorHolder(actor,target.event.entry.Fields["Actor"])&&eventBefore(ev,target.event){continue}
				if entry.SameActorHolder(actor,target.event.entry.Fields["Actor"])||entry.SameActorProduct(actor,target.event.entry.Fields["Actor"]){
					eligible=append(eligible,target)
				}else{wrong=append(wrong,target)}
			}
			if e.Type=="RELEASE"&&len(eligible)==0{
				if len(wrong)>0{
					for _,target:=range wrong{
						tid:=target.event.entry.Fields["Entry ID"];ta:=target.event.entry.Fields["Actor"]
						addActors("NON-HOLDER-RELEASE","blocker",task,[]string{id,tid},actor,ta,fmt.Sprintf("RELEASE by declared Actor %q cannot close claim %s held by declared Actor %q",actor,tid,ta))
					}
				}else{
					add("RELEASE-NO-HOLDER-CLAIM","blocker",task,[]string{id},"RELEASE must cite at least one earlier same-task CLAIM by its declared holder; a STATUS or cross-task CLAIM is not sufficient")
				}
				continue
			}
			// Even if a RELEASE cites a competitor, it changes only its own
			// specifically cited CLAIMs. Other holders' claims remain open.
			for _,target:=range eligible{
				tid:=target.event.entry.Fields["Entry ID"];ta:=strings.TrimSpace(target.event.entry.Fields["Actor"])
				if entry.SameActorHolder(actor,ta){target.state="released"}else{
					target.state="closed"
					addActors("HOLDER-MODEL-MISMATCH","advisory",task,[]string{id,tid},actor,ta,
						fmt.Sprintf("%s by declared Actor %q closes claim %s from the same product on a different model; the holder declared %q",e.Type,actor,tid,ta))
				}
			}
			if e.Type=="OUTCOME"{
				for _,target:=range wrong{
					tid:=target.event.entry.Fields["Entry ID"];ta:=strings.TrimSpace(target.event.entry.Fields["Actor"])
					addActors("NON-HOLDER-OUTCOME","blocker",task,[]string{id,tid],actor,ta,
						fmt.Sprintf("OUTCOME by declared Actor %q cannot close claim %s held by declared Actor %q",actor,tid,ta))
				}
			}
		case "DECISION":
			decision:=strings.TrimSpace(e.Fields["Decision"]);decision=strings.TrimSpace(strings.SplitN(decision,",",2)[0])
			if strings.EqualFold(decision,"close"){add("DECISION-CLOSE-NO-EFFECT","advisory",task,[]string{id},"DECISION close has no lifecycle effect in protocol 0.1; issue #20 item 3 remains open")}
		}
	}

	for _,ev:=range events{
		e:=ev.entry
		if e.Type!="OUTCOME"||!strings.EqualFold(strings.TrimSpace(e.Fields["Result"]),"handed off"){continue}
		found,external:=false,false
		for _,citedID:=range splitCites(e.Fields["Cites"]){
			next:=byID[citedID]
			if next==nil{if opt.AllowExternalCites{external=true};continue}
			if next.entry.Type=="CLAIM"&&next.entry.TaskID==e.TaskID&&eventBefore(ev,next)&&!entry.SameActorHolder(e.Fields["Actor"],next.entry.Fields["Actor"]){found=true}
		}
		if found{continue}
		if external&&opt.AllowExternalCites{
			add("HANDOVER-EXTERNAL-CLAIM","advisory",e.TaskID,[]string{e.Fields["Entry ID"]},"handover names a next-holder CLAIM outside this snapshot; the allowed cross-ledger reference cannot be verified here")
		}else{
			add("HANDOVER-MISSING-CLAIM","blocker",e.TaskID,[]string{e.Fields["Entry ID"]},"Result is handed off but Cites does not identify a later next-holder CLAIM for this task")
		}
	}

	openByTask:=map[string][]*auditClaim{}
	for _,cl:=range claims{
		id:=cl.event.entry.Fields["Entry ID"]
		if cl.state=="open"{
			report.OpenClaims=append(report.OpenClaims,id);openByTask[cl.event.entry.TaskID]=append(openByTask[cl.event.entry.TaskID],cl)
			age:=asOfTime.Sub(cl.lastActivity);freshness:="fresh";if age>interval{freshness="stale"}
			add("OPEN-CLAIM","advisory",cl.event.entry.TaskID,[]string{id},fmt.Sprintf("claim remains %s after %s without a holder entry; staleness does not close a claim",freshness,age.Round(time.Second)))
		}else{report.ClosedClaims=append(report.ClosedClaims,id)}
	}
	sort.Strings(report.OpenClaims);sort.Strings(report.ClosedClaims)
	for task,group:=range openByTask{
		if len(group)<2{continue}
		var ids []string;for _,cl:=range group{ids=append(ids,cl.event.entry.Fields["Entry ID"])};sort.Strings(ids)
		add("SAME-TASK-CONFLICT","blocker",task,ids,"more than one CLAIM remains open for this Task ID; a revised scope without Supersedes does not resolve the conflict")
	}
	if len(openByTask)>1{
		var ids []string;for _,group:=range openByTask{for _,cl:=range group{ids=append(ids,cl.event.entry.Fields["Entry ID"])}};sort.Strings(ids)
		add("SCOPE-REVIEW","advisory","",ids,"open claims use different Task IDs; protocol 0.1 requires a person to compare their declared scopes")
	}

	sort.Slice(report.Findings,func(i,j int)bool{
		a,b:=report.Findings[i],report.Findings[j]
		if a.Severity!=b.Severity{return a.Severity<b.Severity};if a.Rule!=b.Rule{return a.Rule<b.Rule}
		if a.TaskID!=b.TaskID{return a.TaskID<b.TaskID}
		if strings.Join(a.EntryIDs,",")!=strings.Join(b.EntryIDs,","){return strings.Join(a.EntryIDs,",")<strings.Join(b.EntryIDs,",")}
		if a.SourceActor!=b.SourceActor{return a.SourceActor<b.SourceActor};if a.TargetActor!=b.TargetActor{return a.TargetActor<b.TargetActor}
		return a.Reason<b.Reason
	})
	seen:=map[string]bool{};deduped:=report.Findings[:0]
	for _,f:=range report.Findings{
		key:=f.Severity+"|"+f.Rule+"|"+f.TaskID+"|"+strings.Join(f.EntryIDs,",")+"|"+f.SourceActor+"|"+f.TargetActor+"|"+f.Reason
		if !seen[key]{seen[key]=true;deduped=append(deduped,f)}
	}
	report.Findings=deduped
	for _,f:=range report.Findings{if f.Severity=="blocker"{report.Blockers++}else{report.Advisories++}}
	return report,nil
}

func (r *AuditReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b,"Live ledger: %s#%d\nAs of: %s\nStale interval: %s (source: %s)\n",r.Repository,r.Issue,r.AsOf,r.StaleInterval,r.IntervalSource)
	for _,f:=range r.Findings{
		fmt.Fprintf(&b,"%s %s task=%s entries=%s",strings.ToUpper(f.Severity),f.Rule,valueOrDash(f.TaskID),strings.Join(f.EntryIDs,","))
		if f.SourceActor!=""{fmt.Fprintf(&b," source_actor=%q",f.SourceActor)}
		if f.TargetActor!=""{fmt.Fprintf(&b," target_actor=%q",f.TargetActor)}
		fmt.Fprintf(&b,": %s\n",f.Reason)
	}
	fmt.Fprintf(&b,"Open claims: %s\nClosed claims: %s\nBlockers: %d\nAdvisories: %d\n",
		strings.Join(r.OpenClaims,","),strings.Join(r.ClosedClaims,","),r.Blockers,r.Advisories)
	return b.String()
}

func eventBefore(a,b *auditEvent)bool{
	if a.at.Equal(b.at){return a.comment.ID<b.comment.ID};return a.at.Before(b.at)
}
func normalizePostedComment(body string)string{
	body=strings.ReplaceAll(body,"\r\n","\n");lines:=strings.Split(body,"\n")
	for len(lines)>0&&strings.TrimSpace(lines[0])==""{lines=lines[1:]}
	if len(lines)>0{n:=len(lines[0])-len(strings.TrimLeft(lines[0]," "));if n>0&&n<=3{lines[0]=lines[0][n:]}}
	for len(lines)>0&&strings.TrimSpace(lines[len(lines)-1])==""{lines=lines[:len(lines)-1]}
	if len(lines)>0{lines[len(lines)-1]=strings.TrimRight(lines[len(lines)-1]," \t")}
	return strings.Join(lines,"\n")
}
func selectedStaleInterval(issueBody,override string)(time.Duration,string,error){
	if strings.TrimSpace(override)!=""{
		d,err:=parseInterval(override);if err!=nil{return 0,"",fmt.Errorf("--stale-interval %q is invalid: %w",override,err)}
		return d,"--stale-interval",nil
	}
	var value string;found,inFence:=false,false;fenceChar:=byte(0);fenceLen:=0
	for _,line:=range strings.Split(strings.ReplaceAll(issueBody,"\r\n","\n"),"\n"){
		if m:=fenceStartRE.FindStringSubmatch(line);m!=nil{
			marker:=m[1]
			if !inFence{inFence=true;fenceChar=marker[0];fenceLen=len(marker)}else if marker[0]==fenceChar&&len(marker)>=fenceLen{inFence=false;fenceChar=0;fenceLen=0}
			continue
		}
		if inFence{continue}
		if strings.Contains(line,"**Stale interval:**"){
			m:=staleFieldRE.FindStringSubmatch(line);if m==nil{return 0,"",errors.New("issue opening post has an invalid Stale interval declaration")}
			if found{return 0,"",errors.New("issue opening post contains more than one Stale interval line")}
			value=m[1]+" "+m[2];found=true
		}
	}
	if found{d,err:=parseInterval(value);if err!=nil{return 0,"",fmt.Errorf("issue opening post has an invalid Stale interval: %w",err)};return d,"issue body",nil}
	return 24*time.Hour,"protocol default",nil
}
func parseInterval(value string)(time.Duration,error){
	if d,err:=time.ParseDuration(value);err==nil&&d>0{return d,nil}
	parts:=strings.Fields(strings.ToLower(strings.TrimSpace(value)));if len(parts)!=2{return 0,errors.New("want a positive duration and hours, minutes, seconds or days")}
	n,err:=strconv.ParseFloat(parts[0],64);if err!=nil||n<=0{return 0,errors.New("interval must be positive")}
	var unit time.Duration
	switch strings.TrimSuffix(parts[1],"s"){case "hour":unit=time.Hour;case "minute":unit=time.Minute;case "second":unit=time.Second;case "day":unit=24*time.Hour;default:return 0,fmt.Errorf("unsupported interval unit %q",parts[1])}
	d:=time.Duration(n*float64(unit));if d<=0{return 0,errors.New("interval is too small")};return d,nil
}
func durationLabel(d time.Duration)string{s:=d.String();if strings.HasSuffix(s,"h0m0s"){return strings.TrimSuffix(s,"0m0s")};return s}
func splitCites(value string)[]string{
	var out []string
	for _,t:=range strings.FieldsFunc(value,func(r rune)bool{return r==','||r==';'}){if t=strings.TrimSpace(t);t!=""{out=append(out,t)}}
	return out
}
func uniqueInOrder(values []string)[]string{
	seen:=map[string]bool{};var out []string
	for _,v:=range values{if v!=""&&!seen[v]{seen[v]=true;out=append(out,v)}}
	return out
}
func validRFC3339(value string)bool{_,err:=time.Parse(time.RFC3339,strings.TrimSpace(value));return err==nil}
func valueOrDash(value string)string{if strings.TrimSpace(value)==""{return "-"};return value}
