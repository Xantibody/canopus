package plan

import "strings"

// Plan is the output of `carina plan` for one or more projects.
type Plan struct {
	// Text is the output as it was read.
	Text     string
	Projects []Project
}

// Project is the plan of one directory, which starts at a line `== <path>`.
type Project struct {
	Path string
	// Result is the summary after "Plan:" without its final dot, "No changes",
	// or empty when the plan stopped before it.
	Result   string
	Sections []Section
}

// SectionKind tells the sections of a plan apart.
type SectionKind int

const (
	// ExecutionPlan lists the resources the plan changes.
	ExecutionPlan SectionKind = iota
	// DirectiveUpdates lists the directives that change only what state records.
	DirectiveUpdates
	// Other is any other heading, such as "Exports:"; its lines are kept as they are.
	Other
)

// Section is a part of a project's plan under a heading such as "Execution Plan:".
type Section struct {
	Kind SectionKind
	// Heading is the heading line without its colon.
	Heading string
	// Resources holds the resources of an ExecutionPlan or DirectiveUpdates section.
	Resources []Resource
	// Lines holds the lines of an Other section, without the indent they all share.
	Lines []string
}

// Resource is a resource line, "<symbol> <type> <binding> (<note>)", and the
// lines under it.
type Resource struct {
	// Symbol is the kind of change: "+", "-", "-/+", "~", "->", "<-", "<=", "!" or "▾".
	Symbol string
	// Address joins the type and the binding with a dot; a module keeps its words.
	Address string
	// Note is the text in parentheses after the address, with them, or empty.
	Note  string
	Lines []Line
}

// Line is a line under a resource.
type Line struct {
	// Indent counts the columns past the resource's first line.
	Indent int
	// Text is the line without its indent and trailing spaces.
	Text string
}

// Parse reads the output of `carina plan` for one or more projects, each after
// a line `== <path>`. A line it cannot place is left out; Text keeps it.
func Parse(text string) Plan {
	r := reader{plan: Plan{Text: text}, base: -1}
	for line := range strings.Lines(text) {
		r.read(strings.TrimSuffix(line, "\n"))
	}
	return r.plan
}

type reader struct {
	plan   Plan
	inPlan bool
	// base is the indent of the first line under the current resource, or -1.
	base int
}

func (r *reader) read(line string) {
	if path, ok := strings.CutPrefix(line, "== "); ok {
		r.plan.Projects = append(r.plan.Projects, Project{Path: path})
		r.inPlan = false
		return
	}
	if len(r.plan.Projects) == 0 {
		return
	}
	project := &r.plan.Projects[len(r.plan.Projects)-1]
	switch {
	case strings.HasPrefix(line, "Execution Plan:"):
		project.Sections = append(project.Sections, Section{Kind: ExecutionPlan, Heading: "Execution Plan"})
		r.inPlan = true
		return
	case strings.HasPrefix(line, "State-only directive updates:"):
		project.Sections = append(project.Sections, Section{Kind: DirectiveUpdates, Heading: "State-only directive updates"})
		r.inPlan = true
		return
	case strings.HasPrefix(line, "Plan: "):
		project.Result = strings.TrimSuffix(strings.TrimPrefix(line, "Plan: "), ".")
		r.inPlan = false
		return
	case strings.HasPrefix(line, "No changes."):
		project.Result = "No changes"
		return
	}
	if !r.inPlan || strings.TrimSpace(line) == "" {
		return
	}
	if !strings.HasPrefix(line, " ") {
		project.Sections = append(project.Sections, Section{Kind: Other, Heading: strings.TrimSuffix(line, ":")})
		return
	}
	section := &project.Sections[len(project.Sections)-1]
	if section.Kind == Other {
		section.Lines = append(section.Lines, strings.TrimPrefix(strings.TrimRight(line, " "), "  "))
		return
	}
	trimmed := strings.TrimLeft(line, " ")
	switch {
	// A resource that depends on the one above is drawn as a tree under it.
	case strings.TrimSpace(trimmed) == "│":
	case strings.HasPrefix(trimmed, "└─ "):
		r.resource(section, strings.TrimPrefix(trimmed, "└─ "))
	case strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   "):
		r.resource(section, trimmed)
	default:
		r.value(section, line)
	}
}

func (r *reader) resource(section *Section, line string) {
	symbol, address, _ := strings.Cut(line, " ")
	var note string
	if before, after, ok := strings.Cut(address, " ("); ok {
		address, note = before, "("+after
	}
	if symbol != "▾" {
		if kind, binding, ok := strings.Cut(address, " "); ok {
			address = kind + "." + binding
		}
	}
	section.Resources = append(section.Resources, Resource{Symbol: symbol, Address: address, Note: note})
	r.base = -1
}

func (r *reader) value(section *Section, line string) {
	if len(section.Resources) == 0 {
		return
	}
	resource := &section.Resources[len(section.Resources)-1]
	line = strings.TrimRight(line, " ")
	n := len(line) - len(strings.TrimLeft(line, " "))
	if r.base < 0 {
		r.base = n
	}
	resource.Lines = append(resource.Lines, Line{Indent: n - r.base, Text: line[n:]})
}
