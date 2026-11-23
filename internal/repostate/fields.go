package repostate

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

const currentFormat = 2

var incompatibleFormats = errors.New("incompatible snapshot formats; take both snapshots with the same checker version")

// Assignments records IDs only. A null milestone is distinct from a field
// that was not read.
type Assignments struct {
	AssigneeIDs     []int64 `json:"assignee_ids"`
	MilestoneNumber *int    `json:"milestone_number"`
}

func (a *Assignments) sort() {
	slices.Sort(a.AssigneeIDs)
	a.AssigneeIDs = slices.Compact(a.AssigneeIDs)
}

// restID also accepts the safely representable float64 values used by older
// fake REST readers. The real reader always provides json.Number.
func restID(raw any) int64 {
	switch n := raw.(type) {
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			return 0
		}
		return i
	case float64:
		if n > 0 && n < 1<<53 && n == float64(int64(n)) {
			return int64(n)
		}
	}
	return 0
}

func restNumber(raw any) int {
	n := restID(raw)
	if n <= 0 || int64(int(n)) != n {
		return 0
	}
	return int(n)
}

func readAssignments(row map[string]any) (Assignments, error) {
	var a Assignments
	users, ok := row["assignees"].([]any)
	if !ok || users == nil {
		return a, errors.New("missing or invalid assignees array")
	}
	a.AssigneeIDs = make([]int64, 0, len(users))
	for _, user := range users {
		obj, _ := user.(map[string]any)
		id := restID(obj["id"])
		if id <= 0 {
			return a, errors.New("missing or invalid assignee id")
		}
		a.AssigneeIDs = append(a.AssigneeIDs, id)
	}
	value, ok := row["milestone"]
	if !ok {
		return a, errors.New("missing milestone field")
	}
	if value != nil {
		obj, _ := value.(map[string]any)
		number := restNumber(obj["number"])
		if number == 0 {
			return a, errors.New("missing or invalid milestone number")
		}
		a.MilestoneNumber = &number
	}
	return a, nil
}

func assignmentChanges(a, b Assignments) []string {
	var out []string
	if !slices.Equal(a.AssigneeIDs, b.AssigneeIDs) {
		out = append(out, fmt.Sprintf("assignees %s -> %s", describeIDs(a.AssigneeIDs), describeIDs(b.AssigneeIDs)))
	}
	am, bm := describeMilestone(a.MilestoneNumber), describeMilestone(b.MilestoneNumber)
	if am != bm {
		out = append(out, fmt.Sprintf("milestone %s -> %s", am, bm))
	}
	return out
}

func describeIDs(ids []int64) string {
	text := make([]string, 0, len(ids))
	for _, id := range ids {
		text = append(text, strconv.FormatInt(id, 10))
	}
	return "[" + strings.Join(text, ", ") + "]"
}

func describeMilestone(number *int) string {
	if number == nil {
		return "none"
	}
	return fmt.Sprintf("#%d", *number)
}

// ReviewThread holds the resolution state of one opaque GraphQL thread ID.
type ReviewThread struct {
	Pull     int    `json:"pull"`
	ID       string `json:"id"`
	Resolved bool   `json:"resolved"`
}

type targetKind string

const (
	targetIssue        targetKind = "issue"
	targetPull         targetKind = "pull"
	targetConversation targetKind = "issue_comment"
	targetInline       targetKind = "review_comment"
	targetReview       targetKind = "review"
)

// Reaction records the exact identity and emoji for a single reaction.
type Reaction struct {
	TargetKind targetKind `json:"target_kind"`
	Number     int        `json:"number"`
	TargetID   int64      `json:"target_id"`
	ID         string     `json:"id"`
	Content    string     `json:"content"`
}

func compareThreads(a, b ReviewThread) int {
	if c := cmp.Compare(a.Pull, b.Pull); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

func compareReactions(a, b Reaction) int {
	if c := cmp.Compare(a.TargetKind, b.TargetKind); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Number, b.Number); c != 0 {
		return c
	}
	if c := cmp.Compare(a.TargetID, b.TargetID); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Content, b.Content); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

// ReviewThreadChange records both resolution states in the JSON report.
type ReviewThreadChange struct {
	Pull           int    `json:"pull"`
	ID             string `json:"id"`
	BeforeResolved bool   `json:"before_resolved"`
	AfterResolved  bool   `json:"after_resolved"`
}

func (d *DiffReport) diffObservations(a, b *Snapshot) {
	type threadKey struct {
		pull int
		id   string
	}
	before := make(map[threadKey]ReviewThread, len(a.ReviewThreads))
	after := make(map[threadKey]ReviewThread, len(b.ReviewThreads))
	for _, th := range a.ReviewThreads {
		before[threadKey{th.Pull, th.ID}] = th
	}
	for _, th := range b.ReviewThreads {
		key := threadKey{th.Pull, th.ID}
		after[key] = th
		if old, ok := before[key]; !ok {
			d.ReviewThreadsAdded = append(d.ReviewThreadsAdded, th)
		} else if old.Resolved != th.Resolved {
			d.ReviewThreadsChanged = append(d.ReviewThreadsChanged,
				ReviewThreadChange{th.Pull, th.ID, old.Resolved, th.Resolved})
		}
	}
	for _, th := range a.ReviewThreads {
		if _, ok := after[threadKey{th.Pull, th.ID}]; !ok {
			d.ReviewThreadsRemoved = append(d.ReviewThreadsRemoved, th)
		}
	}
	slices.SortFunc(d.ReviewThreadsAdded, compareThreads)
	slices.SortFunc(d.ReviewThreadsRemoved, compareThreads)
	slices.SortFunc(d.ReviewThreadsChanged, func(a, b ReviewThreadChange) int {
		return compareThreads(ReviewThread{Pull: a.Pull, ID: a.ID}, ReviewThread{Pull: b.Pull, ID: b.ID})
	})

	beforeReactions := make(map[Reaction]bool, len(a.Reactions))
	afterReactions := make(map[Reaction]bool, len(b.Reactions))
	for _, r := range a.Reactions {
		beforeReactions[r] = true
	}
	for _, r := range b.Reactions {
		afterReactions[r] = true
		if !beforeReactions[r] {
			d.ReactionsAdded = append(d.ReactionsAdded, r)
		}
	}
	for _, r := range a.Reactions {
		if !afterReactions[r] {
			d.ReactionsRemoved = append(d.ReactionsRemoved, r)
		}
	}
	slices.SortFunc(d.ReactionsAdded, compareReactions)
	slices.SortFunc(d.ReactionsRemoved, compareReactions)
}

func resolution(resolved bool) string {
	if resolved {
		return "resolved"
	}
	return "unresolved"
}

func (r Reaction) targetDescription() string {
	switch r.TargetKind {
	case targetIssue:
		return fmt.Sprintf("issue %d", r.Number)
	case targetPull:
		return fmt.Sprintf("pull request %d", r.Number)
	case targetConversation:
		return fmt.Sprintf("issue or pull request %d comment (id %d)", r.Number, r.TargetID)
	case targetInline:
		return fmt.Sprintf("pull request %d review comment (id %d)", r.Number, r.TargetID)
	case targetReview:
		return fmt.Sprintf("pull request %d review (id %d)", r.Number, r.TargetID)
	default:
		return fmt.Sprintf("%s %d (id %d)", r.TargetKind, r.Number, r.TargetID)
	}
}

func (d *DiffReport) observationLines() []string {
	var lines []string
	for _, th := range d.ReviewThreadsAdded {
		lines = append(lines, fmt.Sprintf("review thread added on pull request %d (id %s): %s", th.Pull, th.ID, resolution(th.Resolved)))
	}
	for _, th := range d.ReviewThreadsRemoved {
		lines = append(lines, fmt.Sprintf("review thread removed from pull request %d (id %s): %s", th.Pull, th.ID, resolution(th.Resolved)))
	}
	for _, th := range d.ReviewThreadsChanged {
		lines = append(lines, fmt.Sprintf("review thread changed on pull request %d (id %s): %s -> %s", th.Pull, th.ID, resolution(th.BeforeResolved), resolution(th.AfterResolved)))
	}
	for _, r := range d.ReactionsAdded {
		lines = append(lines, fmt.Sprintf("reaction added on %s: %s (reaction %s)", r.targetDescription(), r.Content, r.ID))
	}
	for _, r := range d.ReactionsRemoved {
		lines = append(lines, fmt.Sprintf("reaction removed from %s: %s (reaction %s)", r.targetDescription(), r.Content, r.ID))
	}
	return lines
}

// Zero-valued in-memory snapshots are legacy. On disk, only a missing
// version field is legacy; explicit 0 and null are not version numbers.
func snapshotFormat(s *Snapshot) int {
	if s.FormatVersion == 0 {
		return 1
	}
	return s.FormatVersion
}

// Inspect the top-level keys before decoding the snapshot into a struct.
// encoding/json otherwise uses the last duplicate member and ignores null
// when decoding into a non-pointer integer.
func readSnapshotVersion(data []byte) (int, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	start, err := dec.Token()
	if err != nil {
		return 0, err
	}
	if start != json.Delim('{') {
		return 0, errors.New("snapshot must be a JSON object")
	}
	var marker, value json.RawMessage
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return 0, err
		}
		name, ok := key.(string)
		if !ok {
			return 0, errors.New("snapshot member name must be a string")
		}
		if strings.EqualFold(name, "format_version") {
			if marker != nil {
				return 0, errors.New("duplicate format_version")
			}
			if err := dec.Decode(&marker); err != nil {
				return 0, err
			}
		} else if err := dec.Decode(&value); err != nil {
			return 0, err
		}
	}
	if _, err := dec.Token(); err != nil {
		return 0, err
	}
	if marker == nil {
		return 1, nil
	}
	var version int
	if err := json.Unmarshal(marker, &version); err != nil || (version != 1 && version != currentFormat) {
		return 0, incompatibleFormats
	}
	return version, nil
}

func (s *Snapshot) validateNumberIdentities() error {
	seen := make(map[int]struct{}, len(s.Issues)+len(s.Pulls))
	for _, i := range s.Issues {
		if _, ok := seen[i.Number]; ok {
			return fmt.Errorf("duplicate issue number #%d", i.Number)
		}
		seen[i.Number] = struct{}{}
	}
	for _, p := range s.Pulls {
		if _, ok := seen[p.Number]; ok {
			return fmt.Errorf("duplicate pull request number #%d", p.Number)
		}
		seen[p.Number] = struct{}{}
	}
	return nil
}

func (s *Snapshot) validateGraphIdentities() error {
	threads := make(map[string]struct{}, len(s.ReviewThreads))
	for _, th := range s.ReviewThreads {
		if _, ok := threads[th.ID]; ok {
			return fmt.Errorf("duplicate review thread id %q", th.ID)
		}
		threads[th.ID] = struct{}{}
	}
	reactions := make(map[string]struct{}, len(s.Reactions))
	for _, r := range s.Reactions {
		if _, ok := reactions[r.ID]; ok {
			return fmt.Errorf("duplicate reaction id %q", r.ID)
		}
		reactions[r.ID] = struct{}{}
	}
	return nil
}

// jsonMember is one struct field as encoding/json names it.
type jsonMember struct {
	name string
	typ  reflect.Type
}

// jsonMembers lists the members encoding/json decodes into t, with
// embedded structs flattened, as the decoder does.
func jsonMembers(t reflect.Type) []jsonMember {
	var out []jsonMember
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if tag == "-" {
			continue
		}
		if f.Anonymous && tag == "" && f.Type.Kind() == reflect.Struct {
			out = append(out, jsonMembers(f.Type)...)
			continue
		}
		if !f.IsExported() {
			continue
		}
		if tag == "" {
			tag = f.Name
		}
		out = append(out, jsonMember{tag, f.Type})
	}
	return out
}

// rejectRepeatedMembers fails when one object in the file names a member of
// the snapshot, or of one of its records, more than once (PX59-10).
// encoding/json keeps the last of them, so a recorded change could vanish.
// A member name is matched as the decoder matches it: exactly, or else
// with letter case folded (strings.EqualFold, which is the decoder's rule),
// so "Reactions" or "ſtate" shadows "reactions" or "state".
func rejectRepeatedMembers(raw []byte, t reflect.Type, where string) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	start, err := dec.Token()
	if err != nil {
		return err
	}
	if start != json.Delim('{') {
		// null, or a type the decoder has already accepted or refused.
		return nil
	}
	members := jsonMembers(t)
	seen := make(map[string]string, len(members))
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		name, _ := key.(string)
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		i := slices.IndexFunc(members, func(m jsonMember) bool { return strings.EqualFold(m.name, name) })
		if i < 0 {
			continue
		}
		m := members[i]
		if first, ok := seen[m.name]; ok {
			return fmt.Errorf("format 2 %s has a repeated member %q (first written %q)", where, m.name, first)
		}
		seen[m.name] = name
		if m.typ.Kind() == reflect.Slice && m.typ.Elem().Kind() == reflect.Struct {
			var items []json.RawMessage
			if json.Unmarshal(value, &items) != nil {
				continue
			}
			for j, item := range items {
				if err := rejectRepeatedMembers(item, m.typ.Elem(), fmt.Sprintf("%s[%d]", m.name, j)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *Snapshot) validateV2(data []byte) error {
	if err := rejectRepeatedMembers(data, reflect.TypeOf(Snapshot{}), "snapshot"); err != nil {
		return err
	}
	type assignmentFields struct {
		Assignees []int64         `json:"assignee_ids"`
		Milestone json.RawMessage `json:"milestone_number"`
	}
	var fields struct {
		Issues []assignmentFields `json:"issues"`
		Pulls  []struct {
			assignmentFields
			Base string `json:"base_ref"`
		} `json:"pulls"`
		Threads []struct {
			Resolved *bool `json:"resolved"`
		} `json:"review_threads"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	// A partially populated v2 file must not compare cleanly as if its
	// missing observations were known empty.
	if s.Issues == nil || s.Pulls == nil || s.ReviewThreads == nil || s.Reactions == nil {
		return errors.New("format 2 snapshot requires issues, pulls, review_threads and reactions arrays")
	}
	valid := func(a assignmentFields) bool {
		return a.Assignees != nil && len(a.Milestone) > 0 &&
			!slices.ContainsFunc(a.Assignees, func(id int64) bool { return id <= 0 })
	}
	for i, row := range fields.Issues {
		if !valid(row) || (s.Issues[i].MilestoneNumber != nil && *s.Issues[i].MilestoneNumber <= 0) {
			return fmt.Errorf("format 2 issue #%d has missing or invalid assignment fields", s.Issues[i].Number)
		}
	}
	for i, row := range fields.Pulls {
		if !valid(row.assignmentFields) || row.Base == "" || (s.Pulls[i].MilestoneNumber != nil && *s.Pulls[i].MilestoneNumber <= 0) {
			return fmt.Errorf("format 2 pull request #%d has missing or invalid assignment fields or base_ref", s.Pulls[i].Number)
		}
	}
	for i, th := range s.ReviewThreads {
		if th.Pull <= 0 || th.ID == "" || fields.Threads[i].Resolved == nil {
			return errors.New("format 2 snapshot contains an invalid review thread")
		}
	}
	for _, r := range s.Reactions {
		switch r.TargetKind {
		case targetIssue, targetPull, targetConversation, targetInline, targetReview:
		default:
			return errors.New("format 2 snapshot contains an invalid reaction target kind")
		}
		if r.Number <= 0 || r.TargetID <= 0 || r.ID == "" || r.Content == "" {
			return errors.New("format 2 snapshot contains an invalid reaction")
		}
	}
	if err := s.validateNumberIdentities(); err != nil {
		return err
	}
	return s.validateGraphIdentities()
}
