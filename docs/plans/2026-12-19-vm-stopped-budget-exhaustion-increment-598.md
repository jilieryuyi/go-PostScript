# Increment 598 — Stopped scope budget exhaustion during control transfer

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: exhaust the execution budget inside a Stopped procedure immediately before its executable `stop` operator can run.
- Rationale: the Stopped continuation marker normally emits a false result on normal completion, while `stop` removes the nearest Stopped marker and emits true. Budget exhaustion must do neither: it must propagate `ErrExecutionLimit`, retain only already-completed operand effects, and clear the pending scope marker.
- Test placement: extend existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] Create a Stopped procedure that pushes a visible value, then attempts `stop`, followed by a value that must never execute.
  - [x] Set a budget that permits procedure scheduling and the first body literal but rejects the `stop` operator.
  - [x] Assert `errors.Is(err, ErrExecutionLimit)`, exact steps, and zero remaining budget.
  - [x] Assert the completed operand remains, with neither the Stopped false result nor the stop true result and no later body value.
  - [x] Assert private execution stack/backing slots are cleared and caller-owned stack identity/sentinel are restored.
  - [x] Assert repeated Execute remains rejected without changing operands or steps.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through current GitHub connection, no pass claimed.
  - [x] CI checked for test commit `a384777df7e645cc3d4d1a028ebe5e8e88315098`: Go CI run `50433196516` failed and Runner Diagnostic run `50433196560` failed. Both jobs expose `steps=null` and `logs_url=null`; the failure root cause cannot be determined from available job metadata. CI failure is recorded and does not block the next independent increment.

- Test commit: `a384777df7e645cc3d4d1a028ebe5e8e88315098`.
