package plan

import "strings"

// Sign splits a line inside an attribute into the mark of its change, "~",
// "+" or "-", and the rest. The mark is empty when the line has none.
func (l Line) Sign() (sign, rest string) {
	if len(l.Text) >= 2 && strings.ContainsRune("~+-", rune(l.Text[0])) && l.Text[1] == ' ' {
		return l.Text[:1], l.Text[2:]
	}
	return "", l.Text
}

// Change is a value that changes, written "<name>: <before> → <after>".
type Change struct {
	Name   string
	Before string
	After  string
	// ForcesReplacement tells that the change replaces the resource.
	ForcesReplacement bool
}

// Change reads text as a value that changes, with the arrow this kind of
// section writes: " -> " in a directive update, " → " elsewhere.
func (k SectionKind) Change(text string) (Change, bool) {
	arrow := " → "
	if k == DirectiveUpdates {
		arrow = " -> "
	}
	i := strings.Index(text, arrow)
	j := strings.Index(text, ": ")
	if i < 0 || j < 0 || j > i {
		return Change{}, false
	}
	c := Change{Name: text[:j], Before: text[j+2 : i], After: text[i+len(arrow):]}
	c.After, c.ForcesReplacement = strings.CutSuffix(c.After, " (forces replacement)")
	return c, true
}
