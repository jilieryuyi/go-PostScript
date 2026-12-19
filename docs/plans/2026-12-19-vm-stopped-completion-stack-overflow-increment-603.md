# Increment 603 — Stopped completion result stack-capacity failure

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: exercise the failure path where a Stopped marker reaches normal completion, consumes the final execution-budget unit, but cannot append its Boolean false result because the operand stack is full.
- Test placement: add one focused regression test to the existing `vm/vm_test.go`; no new test file.
- Expected behavior: return `ErrStackOverflow`; preserve the existing operand; do not emit a false result; clear private execution entries and backing references; restore the caller execution-stack pointer and sentinel.
- Acceptance criteria:
  - [ ] Configure a one-slot operand stack and an exact four-step budget for an integer, empty procedure, `stopped` operator, and completion marker.
  - [ ] Assert the completion marker consumes the fourth step and the Boolean push fails with `ErrStackOverflow`.
  - [ ] Assert the original integer remains the only operand and no completion Boolean is emitted.
  - [ ] Assert private execution stack and all backing slots are cleared; caller stack identity/sentinel are restored.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI status without blocking further development.
