package comment

import (
	"strings"

	"github.com/Xantibody/canopus/internal/plan"
)

// DefaultBudget is the most bytes a comment takes by default. A GitHub comment
// holds at most 65536 characters, and the workflow adds a heading of its own.
const DefaultBudget = 60000

const (
	tooLong = "The full plan is too long for the comment; see the log.\n"
	cut     = "# Cut here: the rest is too long for the comment; see the log.\n"
)

// Render returns the Markdown of the pull request comment for p: a warning when
// a resource goes away, a table of each project's result, the changes, plan's
// error lines and the full plan folded away.
//
// The comment stays within budget bytes, which are never fewer than the
// characters GitHub counts: the full plan gives way first, then the changes are
// cut at a line. The workflow's log keeps everything.
func Render(p plan.Plan, errors []string, budget int) string {
	head := warning(p) + table(p)
	changes := diff(p)
	errs := errorLines(errors)
	full := details(p.Text)
	if len(head+fenced(changes)+errs+full) > budget {
		full = tooLong
	}
	return head + fit(changes, budget-len(head+errs+full)) + errs + full
}

func fenced(changes string) string {
	if changes == "" {
		return ""
	}
	return "```diff\n" + changes + "```\n\n"
}

// fit returns the changes as a diff block of at most room bytes, cut at a line
// when the whole block does not fit.
func fit(changes string, room int) string {
	if block := fenced(changes); len(block) <= room {
		return block
	}
	var kept strings.Builder
	for line := range strings.SplitSeq(changes, "\n") {
		if len("```diff\n"+kept.String()+line+"\n"+cut+"```\n\n") > room {
			break
		}
		kept.WriteString(line + "\n")
	}
	return "```diff\n" + kept.String() + cut + "```\n\n"
}

func errorLines(errors []string) string {
	if len(errors) == 0 {
		return ""
	}
	return "```text\n" + strings.Join(errors, "\n") + "\n```\n\n"
}

func details(text string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return "<details><summary>Full plan</summary>\n\n```text\n" + text + "```\n\n</details>\n"
}
