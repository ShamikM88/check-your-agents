package links

import (
	"regexp"
	"strings"
)

// hrefAttrRe is the href attribute inside one <a> tag's text.
var hrefAttrRe = regexp.MustCompile(`(?i)\shref\s*=\s*["']([^"']+)["']`)

// aTag is one complete <a> tag in a text, and where it starts.
type aTag struct {
	start int
	text  string
}

// aTags returns every complete <a> tag in s, each ending at the first ">"
// outside a quoted attribute value, and the text of a tag still open at the
// end of s (from its "<a"), with where it starts, or "" and -1.
func aTags(s string) (tags []aTag, open string, openAt int) {
	lower := strings.ToLower(s)
	i := 0
	for {
		j := strings.Index(lower[i:], "<a")
		if j < 0 {
			return tags, "", -1
		}
		j += i
		k := j + 2
		if k < len(s) && s[k] != ' ' && s[k] != '\t' && s[k] != '>' {
			i = k // another tag, such as <abbr>
			continue
		}
		var quote byte
		end := -1
		for p := k; p < len(s); p++ {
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
			if end >= 0 {
				break
			}
		}
		if end < 0 {
			return tags, s[j:], j
		}
		tags = append(tags, aTag{j, s[j : end+1]})
		i = end + 1
	}
}

// stripComments removes HTML comments from one line, given whether a
// comment is already open at its start, and says whether one is still open
// at its end. A comment may run over many lines.
func stripComments(text string, open bool) (string, bool) {
	var b strings.Builder
	for {
		if open {
			k := strings.Index(text, "-->")
			if k < 0 {
				return b.String(), true
			}
			text, open = text[k+3:], false
			continue
		}
		k := strings.Index(text, "<!--")
		if k < 0 {
			b.WriteString(text)
			return b.String(), false
		}
		b.WriteString(text[:k])
		text, open = text[k+4:], true
	}
}
