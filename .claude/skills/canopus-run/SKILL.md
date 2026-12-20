---
name: canopus-run
description: Runs canopus on a sample plan to see a change working — the command that renders a comment, the smoke run, and the feature map of what to look at. Load before calling a behaviour change done and before committing it.
when_to_use: When a change to canopus alters the comment it renders and has to be seen running, or the user asks to run or smoke it — "動かして", "動かして確認して", "smoke 回して", "コメント出してみて".
---

# Running canopus

## Start

```bash
just run
just run testdata/failed.txt testdata/failed.err
just run -budget 370 testdata/over-budget.txt
```

`just run` renders `testdata/create-update.txt` by default; any arguments replace that, the way the command takes them: `[-budget bytes] <plan stdout> [<plan stderr>]`.
It prints the comment's Markdown on stdout and exits. It needs nothing but the devShell: the samples in `testdata/` are real `carina plan` output.

## Stop

It exits on its own once the comment is printed.

## Smoke

```bash
just smoke
```

It builds canopus, renders the samples of the rows under "Smoke" in `references/features.md`, and exits non-zero when a comment lacks what a row says to see.
Run it before committing a change that alters behaviour.
It is not the whole map: the rest is walked by hand, a row at a time, when a change touches it.

## Look at a change

Pick two rows from `references/features.md`: one the diff touches and one it does not.
Run each row's command and check the comment for what the row says to see.
To see it as GitHub shows it, paste the output into a pull request comment preview.
Report the two rows and what was seen.

When a change adds a feature or moves the way to reach one, update its row in the same commit; a map that lags is a map nobody walks.
