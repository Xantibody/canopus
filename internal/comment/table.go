package comment

import (
	"strings"

	"github.com/Xantibody/canopus/internal/plan"
)

// warning lists the resources the plan deletes or replaces, like tfcmt's
// warning on a plan that deletes a resource.
func warning(p plan.Plan) string {
	var doomed strings.Builder
	for _, project := range p.Projects {
		for _, section := range project.Sections {
			if section.Kind != plan.ExecutionPlan {
				continue
			}
			for _, r := range section.Resources {
				switch r.Symbol {
				case "-":
					doomed.WriteString("> - `" + r.Address + "` in `" + project.Path + "` (delete)\n")
				case "-/+":
					doomed.WriteString("> - `" + r.Address + "` in `" + project.Path + "` (replace)\n")
				}
			}
		}
	}
	if doomed.Len() == 0 {
		return ""
	}
	return "> [!WARNING]\n> Some resources will be deleted.\n> A replace deletes the existing resource too.\n>\n" + doomed.String() + "\n"
}

// table lists each project with its result, or "Failed" when its plan stopped
// before one.
func table(p plan.Plan) string {
	if len(p.Projects) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("| Project | Result |\n| --- | --- |\n")
	for _, project := range p.Projects {
		result := project.Result
		if result == "" {
			result = "Failed"
		}
		b.WriteString("| `" + project.Path + "` | " + result + " |\n")
	}
	b.WriteString("\n")
	return b.String()
}
