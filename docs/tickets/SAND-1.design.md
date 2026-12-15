# SAND-1 Design: Rotter Application Skeleton

## Overview

- Create a minimal Go application skeleton: a `main` command that delegates to `rotter.Run`.
- `rotter.Run` prints `rotter`.

## Layout

```
go.mod
cmd/main.go
internal/rotter/rotter.go
internal/rotter/rotter_test.go
```

## Components

### Module

- No `go.mod` exists in the repo; create one with `go mod init` (module path to be confirmed, proposed: `github.com/stablekernel/rotter`).

### `cmd/main.go`

- `package main`
- `func main()` calls `rotter.Run()`.
- Imports `<module>/internal/rotter`.
- No logic beyond delegation (not unit tested, per the implement skill).

### `internal/rotter/rotter.go`

- `package rotter`
- `func Run()` prints `rotter` followed by a newline to stdout.
- Implemented with a testable writer seam:
  - `func Run()` calls `run(os.Stdout)`.
  - `func run(w io.Writer)` does `fmt.Fprintln(w, "rotter")`.

## Tests

- `internal/rotter/rotter_test.go`
  - `Test_run_PrintsRotter`: call `run` with a `bytes.Buffer`, assert the output is `"rotter\n"`.
- `main()` is not tested.

## Acceptance Criteria Mapping

- `cmd/main.go` exists and contains `main()` → Components, `cmd/main.go`.
- `main()` runs `rotter.Run` → delegation in `main()`.
- `internal/rotter/rotter.go` exists and contains `Run()` → Components, `rotter.go`.
- `rotter.Run` prints "rotter" → `run` helper plus `Test_run_PrintsRotter`.

## Open Questions

- Go module path and Go version for `go.mod`.
