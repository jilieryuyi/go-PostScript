# Increment 599 — mixed Repeat/Stopped/Loop exhaustion cleanup

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: exercise three simultaneously active control scopes: an outer finite Repeat, a middle Stopped scope, and an inner infinite Loop. Exhaust execution at the inner Loop continuation boundary.
- Rationale: prior increments isolate Repeat, Loop, nested Repeat/Loop, and Stopped. This mixed case checks cross-kind marker cleanup and ensures an error in the innermost loop does not resume either enclosing control scope or synthesize a Stopped completion result.
- Test placement: append one focused regression to existing `vm/vm_test.go`; do not create another test file.
- Acceptance criteria:
  - [ ] Set up an outer Repeat containing Stopped, whose procedure starts an inner Loop with a visible accumulator side effect.
  - [ ] Set a finite budget to allow exactly one inner Loop body iteration and fail at its continuation marker.
  - [ ] Assert `errors.Is(err, ErrExecutionLimit)`, exact steps, and zero remaining budget.
  - [ ] Assert exactly one completed accumulator side effect remains; no second inner iteration, Stopped boolean, or outer Repeat iteration occurs.
  - [ ] Assert private execution stack and backing slots are cleared and caller stack identity/sentinel are restored.
  - [ ] Assert exhausted-context reuse is rejected without changing operands or steps.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; CI failure/unavailability does not block subsequent work.
