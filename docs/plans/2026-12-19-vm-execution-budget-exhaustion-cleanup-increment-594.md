# Increment 594 — execution-budget exhaustion during straight-line execution

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: vm
- Scope: verify budget exhaustion at an object-dispatch boundary, preserving completed operand side effects while cleaning pending execution work and restoring caller-owned context state.
- Rationale: existing tests cover Tick in isolation and increment 593 covers successful stack restoration. The VM integration boundary must prove those contracts hold together when Execute runs out of budget.
- Test placement: add one focused test to existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Execute a program with more literal objects than the finite budget permits.
  - [ ] Assert `errors.Is(err, ErrExecutionLimit)`.
  - [ ] Assert only objects dispatched before exhaustion remain on the operand stack.
  - [ ] Assert consumed steps and remaining budget are exact and do not exceed the configured budget.
  - [ ] Assert pending execution objects are cleared and caller-owned execution stack identity/content are restored.
  - [ ] Assert a subsequent Execute cannot exceed the already-consumed context budget and leaves no stale work.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...` when a runnable environment is available; never claim unexecuted tests passed.
  - [ ] Record CI separately; CI failure/unavailability does not block the next independent increment.
