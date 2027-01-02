# Increment 599 — mixed Repeat/Stopped/Loop exhaustion cleanup

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: exercise three simultaneously active control scopes: an outer finite Repeat, a middle Stopped scope, and an inner infinite Loop. Exhaust execution at the inner Loop continuation boundary.
- Rationale: prior increments isolate Repeat, Loop, nested Repeat/Loop, and Stopped. This mixed case checks cross-kind marker cleanup and ensures an error in the innermost loop does not resume either enclosing control scope or synthesize a Stopped completion result.
- Test placement: append one focused regression to existing `vm/vm_test.go`; do not create another test file.
- Acceptance criteria:
  - [x] Set up an outer Repeat containing Stopped, whose procedure starts an inner Loop with a visible accumulator side effect.
  - [x] Set a finite budget to allow exactly one inner Loop body iteration and fail at its continuation marker.
  - [x] Assert `errors.Is(err, ErrExecutionLimit)`, exact steps, and zero remaining budget.
  - [x] Assert exactly one completed accumulator side effect remains; no second inner iteration, Stopped boolean, or outer Repeat iteration occurs.
  - [x] Assert private execution stack and backing slots are cleared and caller stack identity/sentinel are restored.
  - [x] Assert exhausted-context reuse is rejected without changing operands or steps.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection, no pass claimed.
  - [x] CI checked for test commit `7b790541f433424a8853a5a64750a7fcc1360024`: Go CI run `50433345414` failed and Runner Diagnostic run `50433345357` failed. Job-level diagnostics/logs have not been retrieved; root cause remains unknown. CI failure is recorded and does not block the next independent increment.

- Test commit: `7b790541f433424a8853a5a64750a7fcc1360024`.
