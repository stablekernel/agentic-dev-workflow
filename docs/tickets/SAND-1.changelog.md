# SAND-1 Change Log

- Added `go.mod` (module `github.com/stablekernel/rotter`).
- Added `cmd/main.go`: `main()` delegates to `rotter.Run()`.
- Added `internal/rotter/rotter.go`: `Run()` prints `rotter` via testable `run(io.Writer)`.
- Added `internal/rotter/rotter_test.go`: `Test_run_PrintsRotter`.
