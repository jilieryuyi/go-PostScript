# Increment 603 — Stopped completion result stack-capacity failure

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed without step diagnostics; local validation unavailable
- Module: vm
- Scope: exercise the failure path where a Stopped marker reaches normal completion, consumes the final execution-budget unit, but cannot append its Boolean false result because the operand stack is full.
- Test placement: add one focused regression test to the existing `vm/vm_test.go`; no new test file.
- Expected behavior: return `ErrStackOverflow`; preserve the existing operand; do not emit a false result; clear private execution entries and backing references; restore the caller execution-stack pointer and sentinel.
- Acceptance criteria:
  - [x] Configured a one-slot operand stack and an exact four-step budget for an integer, empty procedure, `stopped` operator, and completion marker.
  - [x] Asserted the completion marker consumes the fourth step and the Boolean push fails with `ErrStackOverflow`.
  - [x] Asserted the original integer remains the only operand and no completion Boolean is emitted.
  - [x] Asserted private execution stack and all backing slots are cleared; caller stack identity/sentinel are restored.
  - [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through the GitHub connection; no test pass is claimed.
  - [x] CI checked for test commit `26eb7231a3f1d32164a39a3e36fa7d41c8da65ec`: Go CI run `50433907710` and Runner Diagnostic run `50433907607` both completed with failure. Their job records expose empty `steps` arrays and no actionable test output; combined commit status remains pending with zero reported statuses. Root cause is unavailable through the returned GitHub metadata. CI failure does not block subsequent development.

- Test commit: `26eb7231a3f1d32164a39a3e36fa7d41c8da65ec`.
