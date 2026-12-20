package comment

import "strings"

// part is a section of the comment that can be cut at a line: its lines
// between a head and a tail, and the line that says the rest is in the log.
type part struct {
	head, lines, tail, cut string
}

// String returns the whole part, or nothing when it has no lines.
func (p part) String() string {
	if p.lines == "" {
		return ""
	}
	return p.head + p.lines + p.tail
}

// fit returns the part within room bytes: whole, cut after the last line that
// fits, or nothing when not even its head, cut line and tail fit.
func (p part) fit(room int) string {
	if s := p.String(); len(s) <= room {
		return s
	}
	if len(p.head+p.cut+p.tail) > room {
		return ""
	}
	var kept strings.Builder
	for line := range strings.Lines(p.lines) {
		if len(p.head)+kept.Len()+len(line)+len(p.cut)+len(p.tail) > room {
			break
		}
		kept.WriteString(line)
	}
	return p.head + kept.String() + p.cut + p.tail
}
