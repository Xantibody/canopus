// Command canopus renders what `carina plan` printed as the Markdown of a pull
// request comment.
//
// Usage:
//
//	canopus [-budget bytes] <plan stdout> [<plan stderr>]
//
// The plan's stdout holds one or more projects, each after a line `== <path>`.
// The comment goes to stdout; posting it is the workflow's job.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Xantibody/canopus/internal/comment"
	"github.com/Xantibody/canopus/internal/plan"
)

var errUsage = errors.New("usage")

func main() {
	budget := flag.Int("budget", comment.DefaultBudget, "the most bytes the comment may take")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: canopus [-budget bytes] <plan stdout> [<plan stderr>]")
		flag.PrintDefaults()
	}
	flag.Parse()
	err := run(flag.Args(), *budget)
	if errors.Is(err, errUsage) {
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "canopus:", err)
		os.Exit(1)
	}
}

func run(args []string, budget int) error {
	if len(args) < 1 || len(args) > 2 {
		return errUsage
	}
	if budget < comment.MinBudget {
		return fmt.Errorf("-budget %d is below %d, the least a comment can take", budget, comment.MinBudget)
	}
	stdout, err := os.ReadFile(filepath.Clean(args[0]))
	if err != nil {
		return err
	}
	var stderr []byte
	if len(args) == 2 {
		if stderr, err = os.ReadFile(filepath.Clean(args[1])); err != nil {
			return err
		}
	}
	_, err = fmt.Fprint(os.Stdout, comment.Render(plan.Parse(string(stdout)), plan.Errors(string(stderr)), budget))
	return err
}
