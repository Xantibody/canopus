# Architecture

## Overview

canopus reads what `carina plan` prints for people and writes the Markdown of a pull request
comment to stdout: a table of each project's result, the changes in the style of dyff's GitHub
output, plan's error lines, and the full plan folded away. It is a CLI run from a workflow; posting
the comment is the workflow's job.

## Codemap

The entry is the only part that touches the outside; the packages under `internal/` only process
text. An arrow means "imports or reads".

```mermaid
flowchart LR
  files[("plan output files")]
  entry["cmd/canopus"]
  plan["internal/plan"]
  comment["internal/comment"]
  entry --> files
  entry --> plan
  entry --> comment
  comment --> plan
```

- `cmd/canopus/` — the entry: reads the files named on the command line, prints the comment to
  stdout and errors to stderr.
- `internal/plan/` — reads Carina's plan output into projects, resources and their attributes.
- `internal/comment/` — renders what `internal/plan` read as the comment's Markdown, within
  GitHub's length limit.
- `testdata/` — sample plan outputs and the comment expected for each; `internal/comment`'s tests
  render every sample and compare.

How to run canopus and see a change working is in the run skill,
[`.claude/skills/canopus-run`](../.claude/skills/canopus-run/SKILL.md).

## Rules

| Rule                                                | Enforced by                                       | Instead, do                                                          | Decided in |
| --------------------------------------------------- | ------------------------------------------------- | -------------------------------------------------------------------- | ---------- |
| `internal/` never touches the file system           | `just check`: golangci-lint depguard `processing` | Open the file in `cmd/canopus` and pass an `io.Reader`               | —          |
| `internal/plan` never imports `internal/comment`    | `just check`: golangci-lint depguard `plan`       | Put what both need in `internal/plan`                                | —          |
| A lint suppression names the issue that removes it  | `just check`: nolintlint, `lint-go-suppressions`  | `//nolint:<linter> // HACK(<issue URL>): <why>`                      | —          |
| A test skips or sleeps only with a HACK on the line | `just check`: `lint-go-tests`                     | Wait on a channel or use `testing/synctest`                          | —          |
| A workflow pins its actions and quotes no input     | `just check`: zizmor                              | Pin `uses:` to a commit with the tag in a comment; pass input `env:` | —          |
| Each decision record has its own number             | `just check`: `lint-adr`                          | Name it `NNNN-kebab-title.md` with the next free number              | —          |
| Every file is formatted                             | `just check`: `treefmt --ci`                      | `just fmt`                                                           | —          |

## Cross-cutting concerns

- The input is Carina's human output, so a Carina release can change what canopus reads. The
  samples in `testdata/` pin the output canopus understands.
- stdout carries the comment and nothing else; errors go to stderr, and the exit code says whether
  it worked.

## Decisions

Why the system has this shape is recorded in [`adr/`](adr/), one decision per file, numbered in
the order they were made. This page states the current shape; when an ADR changes a rule above,
update the row in the same commit.

## Glossary

- **plan output**: what `carina plan` prints for people, as opposed to `carina plan --json`.
- **project**: one directory Carina plans. canopus reads the plans of several projects one after
  another, each after a line `== <path>` that the caller prints before running `carina plan` there.
- **state only**: a change Carina records in its state without touching the resource itself,
  such as a directive update.
