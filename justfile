set shell := ["bash", "-euo", "pipefail", "-c"]

default_branch := "main"

# List recipes
default:
    @just --list

# Everything CI runs. CI calls this recipe and nothing else.
check: fmt-check lint typecheck test

# Format every file treefmt knows
fmt:
    treefmt

# Fail when a file is unformatted. treefmt rewrites it first, so `git diff` shows the fix.
fmt-check:
    treefmt --ci

# Static analysis, warnings are errors
lint: lint-nix lint-actions lint-spelling lint-adr lint-go

# ADR files are named NNNN-kebab-title.md and each number is used once
lint-adr:
    #!/usr/bin/env bash
    set -euo pipefail
    dir=docs/adr
    test -d "$dir" || { echo "$dir: missing; create it with template.md" >&2; exit 1; }
    if bad=$(ls "$dir" | grep -Ev '^([0-9]{4}-[a-z0-9-]+\.md|template\.md)$'); then
        echo "$dir: rename $bad to NNNN-kebab-title.md (lowercase ASCII, next free number)" >&2
        exit 1
    fi
    if dup=$(ls "$dir" | grep -Eo '^[0-9]{4}' | sort | uniq -d | grep .); then
        echo "$dir: number $dup is used twice; give the newer record the next free number" >&2
        exit 1
    fi

# Nix anti-patterns statix cannot rewrite, and deadnix skips without a HACK
lint-nix: (lint-comments "#" "*.nix")
    statix check .
    git ls-files -z '*.nix' | xargs -0 awk 'FNR == 1 { prev = "" } /#[[:space:]]*deadnix:[[:space:]]*skip/ && prev !~ /HACK\(https?:\/\// { printf "%s:%d: deadnix: skip needs a HACK(<issue URL>) comment on the line above. Prefer deleting the binding.\n", FILENAME, FNR; bad = 1 } { prev = $0 } END { exit bad }'

# Workflow security: template injection and actions that follow a moving ref
lint-actions:
    zizmor --offline .

# Misspelled names, comments and docs
lint-spelling:
    typos

# Lint Go: golangci-lint plus the HACK rule for suppressions and test markers
lint-go: lint-go-suppressions lint-go-tests (lint-comments "//" "*.go")
    golangci-lint config verify
    golangci-lint run ./...

# Every //nolint and //revive:disable must name the issue that removes it
lint-go-suppressions:
    #!/usr/bin/env bash
    set -euo pipefail
    hatch='//(nolint|revive:disable|lint:ignore)|#nosec'
    found=$(git grep -n -E "$hatch" -- '*.go' || true)
    bad=$(printf '%s\n' "$found" | grep -E "$hatch" | grep -v -E 'HACK\(https?://[^)]+\)' || true)
    if [ -n "$bad" ]; then
        printf '%s\n' "$bad"
        echo 'Fix the code instead. If you cannot, write //nolint:<linter> // HACK(<issue URL>): <why>'
        exit 1
    fi

# t.Skip and time.Sleep in tests need a HACK(<issue URL>) on the line above
lint-go-tests:
    #!/usr/bin/env bash
    set -euo pipefail
    # Diffing against the empty tree checks every line of every tracked test file.
    base=$(git hash-object -t tree /dev/null)
    bad=$(git diff -U1 "$base" -- '*_test.go' | awk '
        /^\+\+\+ / { file = substr($0, 7); next }
        /^@@/ { prev = ""; next }
        /^-/ { next }
        { line = substr($0, 2) }
        /^\+/ && line ~ /\.Skip(f|Now)?\(|time\.Sleep\(/ && prev !~ /HACK\(https?:\/\/[^)]+\)/ { print file ": " line }
        { prev = line }')
    if [ -n "$bad" ]; then
        printf '%s\n' "$bad"
        echo 'A flaky test is fixed or deleted, never skipped or slept on. Wait on a channel or use testing/synctest instead of time.Sleep. A test the environment cannot run: // HACK(<issue URL>): <environment> on the line above.'
        exit 1
    fi

# Compile everything and keep go.mod / go.sum tidy
typecheck: typecheck-go

typecheck-go:
    go build ./...
    go mod tidy -diff

# Run the whole test suite
test: test-go

# Run tests with the race detector, in random order
test-go:
    go test -race -shuffle=on ./...

# Render a sample plan as the comment, the way the run skill walks its feature map
run *args="testdata/create-update.txt":
    go run ./cmd/canopus {{ args }}

# Build canopus, drive the smoke rows of the run skill's feature map, and fail on the first that breaks. check does not call it.
smoke:
    #!/usr/bin/env bash
    set -euo pipefail
    dir=$(mktemp -d)
    trap 'rm -r "$dir"' EXIT
    go build -o "$dir/canopus" ./cmd/canopus
    expect() {
        if ! grep -qF -- "$3" <<<"$2"; then
            echo "smoke: $1: the comment lacks: $3" >&2
            exit 1
        fi
    }
    out=$("$dir/canopus" testdata/create-update.txt)
    expect "A change to an attribute" "$out" '@@ app/storage r2.Bucket.jobs storage_class @@'
    expect "A change to an attribute" "$out" '+ InfrequentAccess'
    out=$("$dir/canopus" testdata/failed.txt testdata/failed.err)
    expect "A plan that failed" "$out" '| `app/storage` | Failed |'
    expect "A plan that failed" "$out" 'Error: 1 resource(s) are protected from destruction'
    out=$("$dir/canopus" -budget 370 testdata/over-budget.txt)
    expect "A plan too long for a comment" "$out" '# Cut here: the rest is too long for the comment; see the log.'
    expect "A plan too long for a comment" "$out" 'The full plan is too long for the comment; see the log.'

# Coverage report; not part of check
cover-go:
    go test -race -shuffle=on -covermode=atomic -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out | tail -n 1

# Warn about anchors and TODOs the change adds. Warn-only until it has run on real changes without a false alarm
lint-comments marker +globs:
    #!/usr/bin/env bash
    set -euo pipefail -o noglob
    base="${LINT_BASE:-$(git merge-base HEAD origin/{{ default_branch }})}"
    git diff -U0 "$base" -- {{ globs }} | awk -v m='{{ marker }}' '
        /^\+\+\+ / { file = substr($0, 7); next }
        !/^\+/ { next }
        { line = substr($0, 2); i = index(line, m); why = "" }
        i == 0 { next }
        { c = substr(line, i + length(m)) }
        c ~ /AIDEV-NOTE/ { why = "new AIDEV-NOTE: would a type, a lint rule or another API remove what it explains? Keep it only for a constraint from outside the code or a rejected alternative" }
        c ~ /HACK\(/ && c !~ /HACK\(https?:\/\// { why = "HACK( without an issue URL: HACK(<issue URL>): <what to remove once it is fixed>" }
        c ~ /(^|[^A-Za-z])(TODO|FIXME)([^A-Za-z]|$)/ { why = "a TODO/FIXME is not an anchor: file an issue, or write HACK(<issue URL>)" }
        why != "" { printf "warn: %s: %s\n  %s\n", file, line, why > "/dev/stderr" }'
