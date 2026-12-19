# Increment 610 — reentrant OperatorRegistry callbacks and panic-side effects

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed without actionable diagnostics; local validation unavailable
- Module: vm
- Scope: define and verify registry behavior when an operator callback re-enters registry APIs, registers another operator, executes it recursively, and then returns an error or panics.
- Rationale: OperatorRegistry deliberately releases its read lock before invoking extension callbacks. This avoids deadlocks when callbacks inspect or mutate the registry. The behavior needs regression coverage, including the boundary that registry mutations are independent side effects and are not rolled back by a later callback panic.
- Test placement: extend registry-focused tests in `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] An operator callback called Has and Names on its own registry without deadlock.
  - [x] A callback registered a second operator and invoked it recursively through the same registry.
  - [x] Nested execution returned the expected result; both outer and nested calls consumed one execution step each.
  - [x] A registration completed before callback panic remained registered and callable afterward.
  - [x] Panic was converted to the documented operator error and the registry remained usable.
  - [ ] GitHub Actions runs `50435369717` (Go CI) and `50435369708` (Runner Diagnostic) completed with failure; the summaries do not establish an actionable test/formatting root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block the next increment.
  - [ ] At archive time, GitHub Actions runs `50435369717` (Go CI) and `50435369708` (Runner Diagnostic) were queued; no CI result is claimed. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection.

- Test commit: `a437f6485f2a5354ecf25b0ab34fcd6fc170997f`.
