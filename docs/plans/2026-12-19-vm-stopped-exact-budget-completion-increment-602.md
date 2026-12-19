# Increment 602 — exact control-flow budget completion boundary

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: cover a Stopped control scope whose normal-completion marker consumes the final permitted execution step, then verify the cumulative budget prevents a later Execute from doing work.
- Test placement: append one focused test to existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Exact budget permits Stopped to complete normally and emit its false result.
  - [ ] Steps equal the configured budget and remaining budget is zero.
  - [ ] Private execution storage/backing references are cleared and caller stack is restored.
  - [ ] A subsequent Execute returns ErrExecutionLimit without adding operands or advancing steps.
  - [ ] Local Go formatting/tests are honestly reported; CI recorded separately.
