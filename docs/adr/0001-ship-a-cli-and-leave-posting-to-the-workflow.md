# 1. Ship a CLI and leave posting to the workflow

Date: 2026-12-21

## Status

Accepted

## Context

The plan comment started as an awk script in one infrastructure repository.
Once it drew a block per changed attribute, warned about deletions and kept within GitHub's length limit, it was too much to keep as shell.
Tools that put a plan on a pull request come in three shapes.
Some are a CLI that posts the comment itself, such as tfcmt.
Some are a GitHub Action, in Docker or JavaScript, such as dflook's terraform-github-actions and nix-diff-action.
Some are a CLI that only renders the comment and leave posting to the workflow, such as argocd-diff-preview, whose workflow runs `gh pr comment --edit-last`.

## Decision

Ship canopus as a Go CLI that prints the comment's Markdown on stdout.
The workflow posts the comment, or updates the one it posted before, with `gh pr comment`.

## Alternatives considered

- A GitHub Action: rejected because the renderer could then run only inside Actions, and each release would need built JavaScript or an image kept beside the code.
- A CLI that posts the comment itself: rejected because it would need a GitHub token and API code for what `gh pr comment --edit-last --create-if-none` already does.

## Consequences

canopus runs on a laptop the same as in CI, and its tests need no GitHub.
Each workflow writes the few lines that post the comment.
An action wrapping those lines can come later, if several repositories repeat them.

## Enforced by

Prose only.
