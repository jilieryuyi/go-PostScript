# Increment 602 — exact control-flow budget completion boundary

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: cover a Stopped control scope whose normal-completion marker consumes the final permitted execution step, then verify the cumulative budget prevents a later Execute from doing work.
- Test placement: append one focused test to existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] Exact budget permits Stopped to complete normally and emit its false result.
  - [x] Steps equal the configured budget and remaining budget is zero.
  - [x] Private execution storage/backing references are cleared and caller stack is restored.
  - [x] A subsequent Execute returns ErrExecutionLimit without adding operands or advancing steps.
  - [ ] Local Go formatting/tests not executed through current GitHub connection; no pass claimed. CI recorded separately.

- Test commit: `40e986d252ee7327765b3c90200936ad843f633b`.
