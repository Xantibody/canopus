package comment

import (
	"strings"

	"github.com/Xantibody/canopus/internal/plan"
)

// warning lists the resources the plan deletes or replaces, like tfcmt's
// warning on a plan that deletes a resource.
func warning(p plan.Plan) part {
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
	return part{
		head:  "> [!WARNING]\n> Some resources will be deleted.\n> A replace deletes the existing resource too.\n>\n",
		lines: doomed.String(),
		tail:  "\n",
		cut:   "> - The rest is too long for the comment; see the log.\n",
	}
}

// table lists each project with its result, or "Failed" when its plan stopped
// before one.
func table(p plan.Plan) part {
	var rows strings.Builder
	for _, project := range p.Projects {
		result := project.Result
		if result == "" {
			result = "Failed"
		}
		rows.WriteString("| `" + project.Path + "` | " + result + " |\n")
	}
	return part{
		head:  "| Project | Result |\n| --- | --- |\n",
		lines: rows.String(),
		tail:  "\n",
		cut:   "| … | The rest is too long for the comment; see the log. |\n",
	}
}
