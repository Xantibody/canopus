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

// MinBudget is the least budget Render keeps within: the line that leaves the
// full plan to the log.
const MinBudget = len(tooLong)

// The parts of a comment, in the order it shows them.
const (
	warningPart = iota
	tablePart
	changesPart
	errorsPart
)

// giveWay is the order the parts are cut in once the full plan is left out.
// The warning keeps its head when it is cut, and the table has a line per
// project, so they give way last.
var giveWay = []int{changesPart, errorsPart, warningPart, tablePart}

// Render returns the Markdown of the pull request comment for p: a warning when
// a resource goes away, a table of each project's result, the changes, plan's
// error lines and the full plan folded away.
//
// The comment stays within budget bytes, which are never fewer than the
// characters GitHub counts, for any budget from MinBudget up. The full plan
// gives way first; then the parts are cut at a line in the order of giveWay,
// each saying the rest is in the log, which keeps everything.
func Render(p plan.Plan, errors []string, budget int) string {
	parts := []part{
		warningPart: warning(p),
		tablePart:   table(p),
		changesPart: {head: "```diff\n", lines: diff(p), tail: "```\n\n", cut: cut},
		errorsPart:  errorLines(errors),
	}
	shown := make([]string, len(parts))
	for i, part := range parts {
		shown[i] = part.String()
	}
	full := details(p.Text)
	if length(shown)+len(full) > budget {
		full = tooLong
	}
	for _, i := range giveWay {
		over := length(shown) + len(full) - budget
		if over <= 0 {
			break
		}
		shown[i] = parts[i].fit(len(shown[i]) - over)
	}
	return strings.Join(shown, "") + full
}

func length(shown []string) int {
	n := 0
	for _, s := range shown {
		n += len(s)
	}
	return n
}

func errorLines(errors []string) part {
	var lines string
	if len(errors) > 0 {
		lines = strings.Join(errors, "\n") + "\n"
	}
	return part{head: "```text\n", lines: lines, tail: "```\n\n", cut: cut}
}

func details(text string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return "<details><summary>Full plan</summary>\n\n```text\n" + text + "```\n\n</details>\n"
}
