package comment

import (
	"strings"

	"github.com/Xantibody/canopus/internal/plan"
)

// kinds names each symbol of a resource line for the `!` line of its block.
var kinds = map[string]string{
	"+":   "+ resource added",
	"-":   "- resource removed",
	"-/+": "± resource replaced",
	"~":   "± resource updated",
	"->":  "→ resource moved",
	"<-":  "← resource imported",
	"<=":  "resource read",
	"!":   "resource entries released",
	"▾":   "▾ module",
}

// diff renders the changes of every project in the style of dyff's GitHub
// output: each change is a block headed by where it is
// (`@@ <project> <resource> <attribute> @@`), then a `!` line with the kind of
// change, then `-` before and `+` after. An update or a replace gets one block
// per top-level attribute; any other resource is one block with all its lines.
func diff(p plan.Plan) string {
	var w writer
	for _, project := range p.Projects {
		w.project = project.Path
		for _, section := range project.Sections {
			switch section.Kind {
			case plan.ExecutionPlan, plan.DirectiveUpdates:
				for _, r := range section.Resources {
					w.resource(section.Kind, r)
				}
			case plan.Other:
				w.block("", section.Heading)
				for _, line := range section.Lines {
					w.line("  " + line)
				}
			}
		}
	}
	return w.b.String()
}

type writer struct {
	b       strings.Builder
	project string
}

func (w *writer) block(path, label string) {
	if w.b.Len() > 0 {
		w.b.WriteString("\n")
	}
	w.b.WriteString("@@ " + w.project)
	if path != "" {
		w.b.WriteString(" " + path)
	}
	w.b.WriteString(" @@\n! " + label + "\n")
}

func (w *writer) line(s string) {
	w.b.WriteString(s + "\n")
}

func (w *writer) resource(kind plan.SectionKind, r plan.Resource) {
	switch {
	// A directive update lists the directives that change, one per line.
	case kind == plan.DirectiveUpdates:
		w.attributes(kind, r, "directives.", " (state only)")
		return
	// Removing from state leaves the resource itself in place.
	case r.Symbol == "~" && r.Note == "(remove from state)":
		w.block(r.Address, "- removed from state (state only)")
		w.lines(" ", r.Lines)
		return
	// An update without a note is only its attributes.
	case r.Symbol == "~" && r.Note == "":
		w.attributes(kind, r, "", "")
		return
	}
	label, ok := kinds[r.Symbol]
	if !ok {
		label = r.Symbol
	}
	if r.Note != "" {
		label += " " + r.Note
	}
	w.block(r.Address, label)
	switch r.Symbol {
	case "~", "-/+":
		w.attributes(kind, r, "", "")
	case "+", "-":
		w.lines(r.Symbol, r.Lines)
	default:
		w.lines(" ", r.Lines)
	}
}

// lines writes each line with sign in front, at its own depth.
func (w *writer) lines(sign string, lines []plan.Line) {
	for _, l := range lines {
		w.line(sign + " " + spaces(l.Indent) + l.Text)
	}
}

// attributes writes a block per top-level attribute of an update, a replace or
// a directive update, and the lines inside each attribute under it.
func (w *writer) attributes(kind plan.SectionKind, r plan.Resource, prefix, note string) {
	// A list element added or removed marks every line up to its closing brace.
	var open string
	var openCol int
	for _, l := range r.Lines {
		if l.Indent == 0 {
			open = ""
			w.attribute(kind, r.Address, prefix, note, l.Text)
			continue
		}
		sign, text := l.Sign()
		col := l.Indent
		if sign != "" {
			col += 2
		}
		// The attribute's first level sits four columns in.
		pad := spaces(col - 4)
		switch {
		case open != "":
			w.line(open + " " + pad + text)
			if text == "}" && col == openCol {
				open = ""
			}
		case sign == "+" || sign == "-":
			w.line(sign + " " + pad + text)
			if strings.HasSuffix(text, "{") {
				open, openCol = sign, col
			}
		default:
			if c, ok := kind.Change(text); ok && sign == "~" {
				w.line("- " + pad + c.Name + ": " + c.Before)
				w.line("+ " + pad + c.Name + ": " + c.After + forces(c))
				continue
			}
			w.line("  " + pad + text)
		}
	}
}

// attribute writes the block of a top-level attribute: "<name>: <before> →
// <after>", or "<name>:" with its changes on the lines below.
func (w *writer) attribute(kind plan.SectionKind, address, prefix, note, text string) {
	if strings.HasPrefix(text, "# (") {
		return
	}
	if c, ok := kind.Change(text); ok {
		if c.ForcesReplacement {
			note = forces(c)
		}
		w.block(address+" "+prefix+c.Name, "± value change"+note)
		w.line("- " + c.Before)
		w.line("+ " + c.After)
		return
	}
	if name, ok := strings.CutSuffix(text, ":"); ok {
		w.block(address+" "+name, "± value change")
		return
	}
	w.block(address, "± value change")
	w.line("  " + text)
}

func forces(c plan.Change) string {
	if c.ForcesReplacement {
		return " (forces replacement)"
	}
	return ""
}

func spaces(n int) string {
	return strings.Repeat(" ", max(n, 0))
}
