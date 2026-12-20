package comment_test

import (
	"testing"

	"github.com/Xantibody/canopus/internal/comment"
	"github.com/Xantibody/canopus/internal/plan"
)

func TestRenderKeepsWithinAnyBudgetFromTheMinimum(t *testing.T) {
	t.Parallel()

	testdata := openTestdata(t)
	for _, name := range []string{"create-update", "delete", "directive", "failed", "nested", "no-changes", "other-kinds", "replace"} {
		p := plan.Parse(read(t, testdata, name+".txt"))
		errors := plan.Errors(read(t, testdata, name+".err"))
		whole := len(comment.Render(p, errors, comment.DefaultBudget))
		for budget := comment.MinBudget; budget <= whole; budget++ {
			if got := comment.Render(p, errors, budget); len(got) > budget {
				t.Errorf("%s: len(Render(budget %d)) = %d\n%s", name, budget, len(got), got)
				break
			}
		}
	}
}

func TestRenderCutsTheWarningAtALineWhenItAloneIsOverBudget(t *testing.T) {
	t.Parallel()

	text := `== app/storage
Execution Plan:

  - r2.Bucket a
  - r2.Bucket b
  - r2.Bucket c

Plan: 0 to add, 0 to change, 3 to destroy.
`
	want := `> [!WARNING]
> Some resources will be deleted.
> A replace deletes the existing resource too.
>
> - ` + "`r2.Bucket.a` in `app/storage` (delete)" + `
> - The rest is too long for the comment; see the log.

| Project | Result |
| --- | --- |
| ` + "`app/storage`" + ` | 0 to add, 0 to change, 3 to destroy |

` + tooLong

	got := comment.Render(plan.Parse(text), nil, len(want))

	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
}

func TestRenderShowsOnlyTheFullPlanWhenNothingWasPlanned(t *testing.T) {
	t.Parallel()

	got := comment.Render(plan.Parse(""), nil, comment.DefaultBudget)

	want := "<details><summary>Full plan</summary>\n\n```text\n```\n\n</details>\n"
	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
}

const replaced = `== app/storage
Execution Plan:

  -/+ test.test.Widget web_acl (must be replaced)
      port: 443 → 8443 (forces replacement)
  - r2.Bucket jobs

Plan: 0 to add, 0 to change, 1 to replace, 1 to destroy.
`

const replacedTable = "| Project | Result |\n| --- | --- |\n| `app/storage` | 0 to add, 0 to change, 1 to replace, 1 to destroy |\n\n"

const replacedDiff = "```diff\n" + `@@ app/storage test.test.Widget.web_acl @@
! ± resource replaced (must be replaced)

@@ app/storage test.test.Widget.web_acl port @@
! ± value change (forces replacement)
- 443
+ 8443

@@ app/storage r2.Bucket.jobs @@
! - resource removed
` + "```\n\n"

const replacedWarning = `> [!WARNING]
> Some resources will be deleted.
> A replace deletes the existing resource too.
>
> - ` + "`test.test.Widget.web_acl` in `app/storage` (replace)" + `
> - ` + "`r2.Bucket.jobs` in `app/storage` (delete)" + `

`

func TestRenderWarnsAboveTheTableWhenAResourceGoesAway(t *testing.T) {
	t.Parallel()

	got := comment.Render(plan.Parse(replaced), nil, comment.DefaultBudget)

	want := replacedWarning + replacedTable + replacedDiff +
		"<details><summary>Full plan</summary>\n\n```text\n" + replaced + "```\n\n</details>\n"
	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
}

func TestRenderShowsPlansErrorLinesBeforeTheFullPlan(t *testing.T) {
	t.Parallel()

	text := "== app/storage\nRefreshing state...\n"
	errors := []string{"Error: r2.Bucket.jobs: resource has prevent_destroy set", "Error: 1 resource(s) are protected"}

	got := comment.Render(plan.Parse(text), errors, comment.DefaultBudget)

	want := "| Project | Result |\n| --- | --- |\n| `app/storage` | Failed |\n\n" +
		"```text\nError: r2.Bucket.jobs: resource has prevent_destroy set\nError: 1 resource(s) are protected\n```\n\n" +
		"<details><summary>Full plan</summary>\n\n```text\n" + text + "```\n\n</details>\n"
	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
}

const tooLong = "The full plan is too long for the comment; see the log.\n"

func TestRenderLeavesTheFullPlanToTheLogFirstWhenOverBudget(t *testing.T) {
	t.Parallel()

	full := comment.Render(plan.Parse(replaced), nil, comment.DefaultBudget)

	got := comment.Render(plan.Parse(replaced), nil, len(full)-1)

	want := replacedWarning + replacedTable + replacedDiff + tooLong
	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
}

func TestRenderCutsTheDiffAtALineWhenStillOverBudget(t *testing.T) {
	t.Parallel()

	kept := "```diff\n@@ app/storage test.test.Widget.web_acl @@\n" +
		"# Cut here: the rest is too long for the comment; see the log.\n```\n\n"
	budget := len(replacedWarning + replacedTable + kept + tooLong)

	got := comment.Render(plan.Parse(replaced), nil, budget)

	want := replacedWarning + replacedTable + kept + tooLong
	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
	if len(got) > budget {
		t.Errorf("len(Render()) = %d, want at most %d", len(got), budget)
	}
}

func TestRenderTablesEachProjectsResult(t *testing.T) {
	t.Parallel()

	text := "== app/storage\nNo changes. Infrastructure is up-to-date.\n== app/broken\nRefreshing state...\n"

	got := comment.Render(plan.Parse(text), nil, comment.DefaultBudget)

	want := "| Project | Result |\n| --- | --- |\n" +
		"| `app/storage` | No changes |\n" +
		"| `app/broken` | Failed |\n\n" +
		"<details><summary>Full plan</summary>\n\n```text\n" + text + "```\n\n</details>\n"
	if got != want {
		t.Errorf("Render() =\n%s\nwant\n%s", got, want)
	}
}
