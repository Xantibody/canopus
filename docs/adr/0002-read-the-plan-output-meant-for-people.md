# 2. Read the plan output meant for people

Date: 2026-12-21

## Status

Accepted

## Context

`carina plan --json` prints the saved-plan document that `carina apply` reads back.
In Carina v0.21.0 that document is format version 55, and Carina rejects any other version.
An update in it holds the whole current state, the desired resource and the names of the attributes that changed; a delete holds only the resource's ID.
How a change is drawn, from nested maps and list elements to `(forces replacement)` and the count of hidden attributes, is worked out by Carina's display code from the provider schemas.
The text `carina plan` prints for people already holds all of that.
The errors of a failed plan are text on stderr either way.

## Decision

Read the text `carina plan` prints for people, one project after a line `== <path>`, and the lines starting with `Error` from its stderr.

## Alternatives considered

- `carina plan --json`: rejected because canopus would have to redo Carina's display from the state and the schemas, a deleted resource would show no values, and the format belongs to `carina apply`, which changes it with Carina's releases.

## Consequences

A Carina release that changes the text can break canopus.
The samples in `testdata/` are real plan output, so such a change fails the tests once a new sample is added.
The comment's full plan is the same text, so the workflow runs `carina plan` once.
A line canopus cannot place is left out of the diff and stays in the full plan.

## Enforced by

`just check` -> the tests in `internal/comment` render every sample in `testdata/` and compare it with the comment expected for it.
