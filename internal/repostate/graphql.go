package repostate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

const graphBatchSize = 25

type graphConnection struct {
	name, fragment string
}

var (
	threadConnection = graphConnection{
		"reviewThreads", "... on PullRequest { reviewThreads(first: 100, after: $%s) { nodes { id isResolved } pageInfo { hasNextPage endCursor } } }",
	}
	reactionConnection = graphConnection{
		"reactions", "... on Reactable { reactions(first: 100, after: $%s) { nodes { id content } pageInfo { hasNextPage endCursor } } }",
	}
)

type graphTarget struct {
	node   string
	kind   targetKind
	number int
	id     int64
}

func (t graphTarget) typename() string {
	switch t.kind {
	case targetIssue:
		return "Issue"
	case targetPull:
		return "PullRequest"
	case targetConversation:
		return "IssueComment"
	case targetInline:
		return "PullRequestReviewComment"
	case targetReview:
		return "PullRequestReview"
	default:
		return ""
	}
}

type graphJob struct {
	target      graphTarget
	cursor      *string
	seenCursors map[string]bool
	seenIDs     map[string]bool
}

func ghGraphQL(query string, variables map[string]any) ([]byte, error) {
	payload, err := json.Marshal(struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}{query, variables})
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("gh", "api", "graphql", "--input", "-")
	cmd.Stdin = bytes.NewReader(payload)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh api graphql: %w: %s", err, strings.TrimSpace(errOut.String()))
	}
	return out, nil
}

func readConnections(query func(string, map[string]any) ([]byte, error), targets []graphTarget, conn graphConnection, s *Snapshot) error {
	pending := make([]graphJob, 0, len(targets))
	for _, target := range targets {
		pending = append(pending, graphJob{target: target, seenCursors: map[string]bool{}, seenIDs: map[string]bool{}})
	}
	for len(pending) > 0 {
		var next []graphJob
		for i := 0; i < len(pending); i += graphBatchSize {
			batch := pending[i:min(i+graphBatchSize, len(pending))]
			more, err := readGraphBatch(query, batch, conn, s)
			if err != nil {
				return fmt.Errorf("read GraphQL %s: %w", conn.name, err)
			}
			next = append(next, more...)
		}
		pending = next
	}
	return nil
}

type graphEnvelope struct {
	Data   map[string]graphNode `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type graphNode struct {
	ID           string             `json:"id"`
	Type         string             `json:"__typename"`
	Threads      *graphResponsePage `json:"reviewThreads"`
	ReactionPage *graphResponsePage `json:"reactions"`
}

type graphResponsePage struct {
	Nodes []struct {
		ID       string `json:"id"`
		Resolved *bool  `json:"isResolved"`
		Content  string `json:"content"`
	} `json:"nodes"`
	PageInfo struct {
		HasNextPage *bool           `json:"hasNextPage"`
		EndCursor   json.RawMessage `json:"endCursor"`
	} `json:"pageInfo"`
}

func readGraphBatch(query func(string, map[string]any) ([]byte, error), batch []graphJob, conn graphConnection, s *Snapshot) ([]graphJob, error) {
	if query == nil {
		return nil, fmt.Errorf("no GraphQL reader")
	}
	var declarations, selections []string
	vars := make(map[string]any, len(batch)*2)
	for i, job := range batch {
		id, after := fmt.Sprintf("id%d", i), fmt.Sprintf("after%d", i)
		declarations = append(declarations, "$"+id+": ID!", "$"+after+": String")
		selections = append(selections, fmt.Sprintf("n%d: node(id: $%s) { id __typename %s }", i, id, fmt.Sprintf(conn.fragment, after)))
		vars[id], vars[after] = job.target.node, job.cursor
	}
	q := fmt.Sprintf("query(%s) { %s }", strings.Join(declarations, ", "), strings.Join(selections, " "))
	raw, err := query(q, vars)
	if err != nil {
		return nil, err
	}
	var response graphEnvelope
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL returned errors: %s", response.Errors[0].Message)
	}
	var next []graphJob
	for i, job := range batch {
		node := response.Data[fmt.Sprintf("n%d", i)]
		t := job.target
		if node.ID != t.node || node.Type != t.typename() {
			return nil, fmt.Errorf("missing or mismatched node for %s #%d (id %d)", t.kind, t.number, t.id)
		}
		page := node.ReactionPage
		threads := conn == threadConnection
		if threads {
			page = node.Threads
		}
		if page == nil || page.Nodes == nil || page.PageInfo.HasNextPage == nil || len(page.PageInfo.EndCursor) == 0 {
			return nil, fmt.Errorf("missing or malformed connection page for %s #%d (id %d)", t.kind, t.number, t.id)
		}
		for _, item := range page.Nodes {
			if item.ID == "" || job.seenIDs[item.ID] {
				return nil, fmt.Errorf("missing or repeated item id for %s #%d (id %d)", t.kind, t.number, t.id)
			}
			job.seenIDs[item.ID] = true
			if threads {
				if item.Resolved == nil {
					return nil, fmt.Errorf("missing isResolved on thread %q for pull request #%d", item.ID, t.number)
				}
				s.ReviewThreads = append(s.ReviewThreads, ReviewThread{t.number, item.ID, *item.Resolved})
			} else {
				if item.Content == "" {
					return nil, fmt.Errorf("missing content on reaction %q for %s #%d", item.ID, t.kind, t.number)
				}
				s.Reactions = append(s.Reactions, Reaction{t.kind, t.number, t.id, item.ID, item.Content})
			}
		}
		var cursor string
		if err := json.Unmarshal(page.PageInfo.EndCursor, &cursor); err != nil {
			return nil, fmt.Errorf("invalid endCursor for %s #%d (id %d): %w", t.kind, t.number, t.id, err)
		}
		if *page.PageInfo.HasNextPage {
			if len(page.Nodes) == 0 {
				return nil, fmt.Errorf("connection page made no progress for %s #%d (id %d)", t.kind, t.number, t.id)
			}
			if cursor == "" || job.seenCursors[cursor] {
				return nil, fmt.Errorf("missing or repeated endCursor for %s #%d (id %d)", t.kind, t.number, t.id)
			}
			job.cursor = &cursor
			job.seenCursors[cursor] = true
			next = append(next, job)
		}
	}
	return next, nil
}
