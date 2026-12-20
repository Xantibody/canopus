# canopus

Render a Carina plan as a dyff-style pull request comment.

> [!WARNING]
> canopus is an experiment, in alpha, and nothing is released yet.
> Its output and options may change in any release.
> It reads the plan output Carina prints for people, not a format made for other tools, so a new Carina release can break it.

## How it is meant to be used

canopus is for the GitHub Actions workflow that runs [Carina](https://github.com/carina-rs/carina) on a pull request: it turns the plan into a comment that shows the diff.

1. The workflow runs `carina plan` for each project, and prints a line `== <path>` before each project's output.
2. canopus reads that output and prints the comment's Markdown on stdout.
3. The workflow posts the comment, or updates the one it posted before, with `gh pr comment`.

The comment shows a table of each project's result, a warning when a resource will be deleted or replaced, and each changed attribute with its old and new value.
Below them come plan's error lines and the full plan, folded away.
canopus itself never talks to GitHub, so it runs the same on a laptop: give it the output of `carina plan` and read the Markdown.

For a plan that changes a bucket's storage class, the change reads:

```diff
@@ app/storage r2.Bucket.jobs storage_class @@
! ± value change
- Standard
+ InfrequentAccess
```

## Usage

```sh
canopus [-budget bytes] <plan stdout> [<plan stderr>]
```

- `<plan stdout>` holds what `carina plan` printed for each project, each after a line `== <path>`.
- `<plan stderr>` is optional; its lines starting with `Error` are shown in the comment.
- `-budget` is the most bytes the comment may take, 60000 by default to leave room under GitHub's limit for a heading, and at least 56. Past it, the full plan is left to the log first; then the diff, plan's errors, the warning and the table are cut at a line, in that order, each saying the rest is in the log.

In a workflow, with `plan.txt` and `plan.err` written by the plan step:

```sh
canopus plan.txt plan.err > comment.md
gh pr comment "$PR" --edit-last --create-if-none --body-file comment.md
```

## Install

```sh
nix run github:Xantibody/canopus -- plan.txt plan.err
go install github.com/Xantibody/canopus/cmd/canopus@latest
```

A flake can also take `packages.<system>.default` from this repository's flake.

## Prior art

- [dyff](https://github.com/homeport/dyff): its `--output github` style, one `@@ path @@` block per change with the old value on a `-` line and the new one on a `+` line, is the shape of canopus's diff.
- [tfcmt](https://github.com/suzuki-shunsuke/tfcmt): a warning in the comment when a plan deletes a resource.
- [argocd-diff-preview](https://github.com/dag-andersen/argocd-diff-preview): a CLI that only renders the comment, and leaves posting it to `gh pr comment` in the workflow.
- [nix-diff-action](https://github.com/natsukium/nix-diff-action): the idea of a readable diff on every pull request, which it posts for Nix derivations.
