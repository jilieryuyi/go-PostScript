# Increment 598 — Stopped scope budget exhaustion during control transfer

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: exhaust the execution budget inside a Stopped procedure immediately before its executable `stop` operator can run.
- Rationale: the Stopped continuation marker normally emits a false result on normal completion, while `stop` removes the nearest Stopped marker and emits true. Budget exhaustion must do neither: it must propagate `ErrExecutionLimit`, retain only already-completed operand effects, and clear the pending scope marker.
- Test placement: extend existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Create a Stopped procedure that pushes a visible value, then attempts `stop`, followed by a value that must never execute.
  - [ ] Set a budget that permits procedure scheduling and the first body literal but rejects the `stop` operator.
  - [ ] Assert `errors.Is(err, ErrExecutionLimit)`, exact steps, and zero remaining budget.
  - [ ] Assert the completed operand remains, with neither the Stopped false result nor the stop true result and no later body value.
  - [ ] Assert private execution stack/backing slots are cleared and caller-owned stack identity/sentinel are restored.
  - [ ] Assert repeated Execute remains rejected without changing operands or steps.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when a runnable environment is available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; CI failure/unavailability does not block the next increment.
