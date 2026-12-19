# Increment 600 — VM control-flow lifecycle integration

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: successful finite Repeat completion followed by a second Execute on the same Interpreter and ExecutionContext.
- Rationale: budget-exhaustion tests cover abort cleanup; this integration case checks the complementary normal-completion path and proves completed control-flow state does not contaminate later top-level execution.
- Test placement: append one focused test to existing `vm/vm_test.go`; do not create another test file.
- Acceptance criteria:
  - [ ] Execute a finite Repeat program that updates an accumulator twice.
  - [ ] Assert the final accumulator is exactly 2, no extra control-flow result exists, and private execution stack/backing slots are empty.
  - [ ] Execute a separate literal program with the same interpreter/context and assert the new value is appended correctly.
  - [ ] Assert the caller-owned execution stack identity and sentinel are preserved across both executions.
  - [ ] Assert execution steps advance and remain within budget.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when available; do not claim unexecuted tests passed.
  - [ ] Record CI independently; CI failure/unavailability does not block subsequent work.
