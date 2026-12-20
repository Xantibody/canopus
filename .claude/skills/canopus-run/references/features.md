# Feature map

## Smoke

| Feature                       | How to reach it                                    | What to see                                                                                                             |
| ----------------------------- | -------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| A change to an attribute      | `just run`                                         | A block `@@ app/storage r2.Bucket.jobs storage_class @@` with `- Standard` and `+ InfrequentAccess`                     |
| A plan that failed            | `just run testdata/failed.txt testdata/failed.err` | The table says `Failed` for `app/storage`, and the `Error:` lines stand in a text block                                 |
| A plan too long for a comment | `just run -budget 370 testdata/over-budget.txt`    | The diff ends at `# Cut here: the rest is too long for the comment; see the log.`, and the full plan is left to the log |

## Everything else

| Feature                | How to reach it                     | What to see                                                                                                        |
| ---------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| A resource deleted     | `just run testdata/delete.txt`      | A `> [!WARNING]` above the table names the resource with `(delete)`, and its block says `- resource removed`       |
| A resource replaced    | `just run testdata/replace.txt`     | The warning names it with `(replace)`, and the attribute that forces it says `± value change (forces replacement)` |
| A directive update     | `just run testdata/directive.txt`   | A block `... directives.prevent_destroy @@` with `± value change (state only)`                                     |
| Nested maps and lists  | `just run testdata/nested.txt`      | Lines inside an attribute keep their depth, and a list element added or removed is marked up to its `}`            |
| Other kinds of change  | `just run testdata/other-kinds.txt` | Blocks for read, module, moved, removed from state, imported, and an `Exports` block with its lines as context     |
| A plan with no changes | `just run testdata/no-changes.txt`  | The table says `No changes`, and there is no diff block                                                            |
| The full plan          | any row                             | A folded `Full plan` at the end holds the plan's output as it was                                                  |
| A missing argument     | `go run ./cmd/canopus`              | The usage on stderr, and exit code 2                                                                               |
