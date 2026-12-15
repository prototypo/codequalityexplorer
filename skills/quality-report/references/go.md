# Go analysis

Run from the directory containing the target `go.mod` (or the source root if
there is none). `<paths>` = the source directories (skip `vendor/` and
`testdata/`).

`<paths>` is repo-derived, so validate every entry before it reaches a
command, the same discipline `quality-improve` applies to branch names: it
must contain only letters, digits, `.`, `_`, `-`, `/`, must not start
with `-`, and must contain no shell metacharacters. Pass each path as a single
discrete argument, never interpolated into a shell string. Skip any path
that fails and name it in the report as not analysed.

## Tools, in order

### function_metrics.go — complexity, length, nesting, args, comment presence

Check: `go version`. The script uses only the standard library.

Build the script ONCE into a fresh private scratch directory outside the
target repo (`<scratch>` = `mktemp -d`, never a shared predictable path such as
`/tmp/function_metrics`), from the skill directory (never the target
directory), then run the binary:

```bash
GOTOOLCHAIN=local GOWORK=off GOFLAGS= go build -C "<skill dir>/scripts" \
  -o "<scratch>/function_metrics" function_metrics.go
"<scratch>/function_metrics" <paths>
```

Never `go run` the script with repo-derived arguments: `go run` compiles and
runs every leading argument ending in `.go`, so a target path like `main.go`
would execute the target's code. The binary takes files and directories
(`.` or `./pkg`; `./...` is not understood) and only parses them.
`GOTOOLCHAIN=local` stops the target's `go.mod` from triggering a toolchain
download, and `GOWORK=off` ignores the target's `go.work`.

Prints a JSON array, one entry per function, method and function literal
(`file`, `name`, `lineno`, `length`, `args`, `nesting`, `complexity`,
`has_doc`) — the compliance-count denominator for complexity, function
length, nesting depth, argument count, and comment presence.

- Methods are named `Recv.Name`; a function literal is its own
  `<anonymous>` record.
- A nested function literal is excluded from the enclosing function's
  nesting and complexity, but not from its length.
- Complexity = 1 + each `if`, `for`/`range`, non-default `case`/`select`
  clause, `&&` and `||`.
- An `if`/`else if`/`else` chain counts as ONE nesting level; `for`,
  `range`, `switch`, type switch and `select` each add one.
- Args count per name (`a, b int` is 2, a variadic is 1); the receiver is
  not an argument.
- `has_doc` is a comment ending on the line DIRECTLY above the function; a
  detached header or banner does not count.
- Functions without a body are not reported. `_test.go` files are measured
  like any other file. An unparseable or unreadable file is warned about on
  stderr and skipped.

### golangci-lint — violations backstop

Check: `golangci-lint --version` (v2).

Note: golangci-lint loads and type-checks the target packages, which can run
`go` build machinery over the repo — this is not a purely read-only scan, so
only point this skill at code you trust.

```bash
GOTOOLCHAIN=local GOWORK=off golangci-lint run --config "<skill dir>/scripts/golangci-quality.yml" \
  --output.json.path stdout ./...
```

`GOTOOLCHAIN=local` and `GOWORK=off` keep the target's `go.mod` and `go.work`
from downloading a toolchain or redirecting the build.

NEVER create, overwrite, or delete a `.golangci.yml` inside the target repo;
`--config` makes golangci-lint ignore it. The shipped config enables only the
linters below.

JSON: `Issues[]` with `FromLinter`, `Text`, `Pos.Filename`, `Pos.Line`.

- `funlen` counts the body only, so its number can be a line or two below the
  script's; `function_metrics.go` is the length source for the report.
- `gocyclo` > 10 → complexity; `funlen` > 50 lines → function length;
  `nestif` → complex nested `if` blocks (a nesting hint;
  `function_metrics.go` is the authoritative nesting source).
- `errcheck` → unchecked-error smell, including `_ = f()` (`check-blank`).
- `unused` → dead code. Exported identifiers are not reported: they may be a
  public API used by another repo.
- `dupl` → duplication, one issue per copy (threshold 30 tokens, roughly 5
  lines).

Counts for the Status bands:

- **Total lines:** `find <paths> -name '*.go' -not -path '*/vendor/*' -not -path '*/testdata/*' -print0 | xargs -0 cat | wc -l`.
- **Dead-function count (denominator):** the number of entries from
  `function_metrics.go`, minus the `<anonymous>` ones.
- **Duplicated-lines %:** sum the line ranges in the `dupl` messages
  ("73-81 lines are duplicate of ...") over total lines. Mark it "estimated":
  dupl reports copies, not a percentage.

## Error-handling smells

- An error return that is ignored: a bare call statement (`os.Remove(p)`) or
  a discard (`_ = f()`, `x, _ := f()`) — `errcheck` above.
- `panic(` outside `_test.go` files, outside `func main` and `func init`:

```bash
grep -rn 'panic(' <paths> --include='*.go' --exclude='*_test.go'
```

Then open each hit and discard those inside `main` or `init`.

## Suppressions

`//nolint` and `//nolint:<linter>` hide problems from the tools but not from
this skill: while reading flagged files, report suppressed problems and note the
suppression in the finding.

```bash
grep -rn 'nolint' <paths> --include='*.go'
```

## Fallbacks (tool missing)

- `go` missing entirely: read each `.go` file. Estimate complexity by
  counting branch keywords (`if`, `else if`, `for`, `case`, `&&`, `||`)
  per function + 1; count length, nesting, argument count and comment
  presence directly. Mark all of these "estimated".
- `golangci-lint` missing and the user declines to install it: run
  `go vet ./...` (it covers neither complexity nor dead code), keep the
  metrics from `function_metrics.go`, and take dead code, unchecked errors
  and duplication from the grep above plus the reading pass; mark those
  "estimated".

## Duplication (no tool assumed)

Read files with findings plus the largest files. Look for function bodies or
blocks of ≥ 5 similar lines appearing 2+ times. Pair each duplication
finding with the shared function that should replace the copies. Estimate
the duplicated-lines percentage over the sampled lines (duplicated lines
found ÷ lines read in this sample), and mark it "estimated".
