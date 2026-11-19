package links

import (
	"strings"
)

// aTag is one complete <a> tag in a text, and where it starts.
type aTag struct {
	start int
	text  string
}

// isSpace reports whether b is HTML white space.
func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' }

// aTags returns every complete <a> tag in s, each ending at the first ">"
// outside a quoted attribute value, and the text of a tag still open at the
// end of s (from its "<a"), with where it starts, or "" and -1. It reads the
// bytes of s as they are, folding only the ASCII letter a, so offsets never
// shift (a lower-cased Unicode letter can change byte length).
func aTags(s string) (tags []aTag, open string, openAt int) {
	for i := 0; i < len(s); i++ {
		if s[i] != '<' || i+1 >= len(s) || (s[i+1] != 'a' && s[i+1] != 'A') {
			continue
		}
		k := i + 2
		if k < len(s) && !isSpace(s[k]) && s[k] != '>' {
			continue // another tag, such as <abbr>
		}
		var quote byte
		end := -1
		for p := k; p < len(s) && end < 0; p++ {
			c := s[p]
			switch {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '>':
				end = p
			}
		}
		if end < 0 {
			return tags, s[i:], i
		}
		tags = append(tags, aTag{i, s[i : end+1]})
		i = end
	}
	return tags, "", -1
}

// hrefOf returns the value of a tag's own href attribute, read attribute by
// attribute so that text inside another attribute's quoted value is never
// taken for it, and whether the tag has one.
func hrefOf(tag string) (string, bool) {
	s := strings.TrimSuffix(tag, ">")
	p := 2 // after "<a"
	for p < len(s) {
		for p < len(s) && isSpace(s[p]) {
			p++
		}
		start := p
		for p < len(s) && !isSpace(s[p]) && s[p] != '=' && s[p] != '/' {
			p++
		}
		name := strings.ToLower(s[start:p])
		if p == start {
			p++
			continue
		}
		for p < len(s) && isSpace(s[p]) {
			p++
		}
		value := ""
		if p < len(s) && s[p] == '=' {
			p++
			for p < len(s) && isSpace(s[p]) {
				p++
			}
			if p < len(s) && (s[p] == '"' || s[p] == '\'') {
				q := s[p]
				p++
				vs := p
				for p < len(s) && s[p] != q {
					p++
				}
				value = s[vs:p]
				p++
			} else {
				vs := p
				for p < len(s) && !isSpace(s[p]) {
					p++
				}
				value = s[vs:p]
			}
		}
		if name == "href" && value != "" {
			return value, true
		}
	}
	return "", false
}

// visibleText removes HTML comments and code spans from one line, given
// whether a comment is already open at its start, and says whether one is
// still open at its end. It reads the line once, in source order (PX48-14,
// CG48-5): inside a comment only `-->` counts, so a backtick there pairs
// with nothing; outside one, a backtick run closed later on the line by a
// run of the same length is a code span, and `<!--` in it opens nothing. A
// comment may run over many lines; an unclosed backtick run is text.
func visibleText(line string, open bool) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(line); {
		if open {
			k := strings.Index(line[i:], "-->")
			if k < 0 {
				return b.String(), true
			}
			i, open = i+k+3, false
			continue
		}
		switch {
		case line[i] == '`':
			n := 0
			for i+n < len(line) && line[i+n] == '`' {
				n++
			}
			end := -1
			for j := i + n; j < len(line); {
				if line[j] != '`' {
					j++
					continue
				}
				m := 0
				for j+m < len(line) && line[j+m] == '`' {
					m++
				}
				if m == n {
					end = j + m
					break
				}
				j += m
			}
			if end < 0 {
				b.WriteString(line[i : i+n])
				i += n
				continue
			}
			i = end
		case strings.HasPrefix(line[i:], "<!--"):
			i, open = i+4, true
		default:
			b.WriteByte(line[i])
			i++
		}
	}
	return b.String(), open
}
