package skilldocs

import (
	"regexp"
	"strings"
)

// knownTools are tool names a list can be recognised by: Claude Code's
// tools and MCP tools (mcp__server__tool).
var knownTools = regexp.MustCompile(`^(?:Bash|Read|Write|Edit|MultiEdit|Glob|Grep|LS|WebFetch|WebSearch|NotebookRead|NotebookEdit|Task|Agent|TodoWrite|Skill|SlashCommand|BashOutput|KillShell|ExitPlanMode|mcp__[A-Za-z0-9_-]+)$`)

// toolToken is one token of a tool list: a capitalised tool name or an MCP
// name, with an optional argument in parentheses.
var toolToken = regexp.MustCompile(`^([A-Z][A-Za-z]*|mcp__[A-Za-z0-9_-]+)(?:\([^()]*\))?$`)

// isToolList reports whether a code span lists tools: every token, split at
// commas and spaces outside parentheses, has a tool's shape, and at least
// one is a tool this check knows. A tool missing from the catalogue, such
// as a new one, therefore still makes a list (PX45-11), while a span such
// as `CLAIM` does not.
func isToolList(span string) bool {
	tokens := splitTools(span)
	known := false
	for _, t := range tokens {
		m := toolToken.FindStringSubmatch(t)
		if m == nil {
			return false
		}
		if knownTools.MatchString(m[1]) {
			known = true
		}
	}
	return known
}

// splitTools splits a list at commas and white space outside parentheses.
func splitTools(s string) []string {
	var out []string
	var b strings.Builder
	depth := 0
	flush := func() {
		if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	for _, r := range s {
		switch {
		case r == '(':
			depth++
			b.WriteRune(r)
		case r == ')':
			depth--
			b.WriteRune(r)
		case depth == 0 && (r == ',' || r == ' ' || r == '\t' || r == '\n'):
			flush()
		default:
			b.WriteRune(r)
		}
	}
	flush()
	return out
}

// visible reads a page as a reader sees it, in one pass that keeps
// Markdown's order: a fence line opens a fence only outside an HTML comment,
// `<!--` opens a comment only outside a code span, and a code span is closed
// by a backtick run of the same length (PX45-10). It returns the page's
// lines outside fences, with what comments hold removed, and every code
// span. The table, the Permission line and the tool lists are all read from
// it, so they see the same page (PX45-10). A span may wrap onto the next
// line; a blank line ends an unclosed one, which is then literal text.
// Whitespace in a span is collapsed.
func visible(md string) (lines, spans []string) {
	inComment := false
	fence := ""
	span := -1 // the open span's backtick run length, or -1
	var cur strings.Builder
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if fence != "" {
			if closesFence(line, fence) {
				fence = ""
			}
			continue
		}
		if !inComment && span < 0 {
			if f := fenceOf(line); f != "" {
				fence = f
				continue
			}
		}
		if strings.TrimSpace(line) == "" {
			span = -1
			cur.Reset()
			lines = append(lines, line)
			continue
		}
		var shown strings.Builder
		for i := 0; i < len(line); {
			switch {
			case inComment:
				k := strings.Index(line[i:], "-->")
				if k < 0 {
					i = len(line)
					continue
				}
				inComment, i = false, i+k+3
			case line[i] == '`':
				n := 0
				for i+n < len(line) && line[i+n] == '`' {
					n++
				}
				switch {
				case span < 0:
					span = n
					cur.Reset()
				case n == span:
					spans = append(spans, collapse(cur.String()))
					span = -1
				default:
					cur.WriteString(line[i : i+n])
				}
				shown.WriteString(line[i : i+n])
				i += n
			case span >= 0:
				cur.WriteByte(line[i])
				shown.WriteByte(line[i])
				i++
			case strings.HasPrefix(line[i:], "<!--"):
				inComment, i = true, i+4
			default:
				shown.WriteByte(line[i])
				i++
			}
		}
		lines = append(lines, shown.String())
		if span >= 0 {
			cur.WriteByte(' ')
		}
	}
	return lines, spans
}

// visibleSpans returns every code span a reader sees on a page; see visible.
func visibleSpans(md string) []string {
	_, spans := visible(md)
	return spans
}

// closesFence reports whether line closes the fence: indented at most three
// spaces and by no tab (PX45-12, CG45-5, PX45-13, CG45-6), a run of the
// fence's character at least as long, and nothing after it but white space.
func closesFence(line, fence string) bool {
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	if len(indent) > 3 || strings.Contains(indent, "\t") {
		return false
	}
	t := strings.TrimSpace(line)
	return t != "" && strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == ""
}

// fenceOf returns the fence a line opens, or "" if it opens none: three or
// more backticks or tildes, indented at most three spaces, and for
// backticks an info string with no backtick.
func fenceOf(line string) string {
	if len(line)-len(strings.TrimLeft(line, " ")) > 3 || strings.HasPrefix(strings.TrimLeft(line, " "), "\t") {
		return ""
	}
	t := strings.TrimSpace(line)
	for _, c := range []string{"`", "~"} {
		if strings.HasPrefix(t, c+c+c) {
			n := len(t) - len(strings.TrimLeft(t, c))
			if c == "`" && strings.Contains(t[n:], "`") {
				return ""
			}
			return strings.Repeat(c, n)
		}
	}
	return ""
}
