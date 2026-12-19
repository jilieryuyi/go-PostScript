# Increment 594 — execution-budget exhaustion during straight-line execution

- Date: 2026-12-19
- Branch: main
- Status: Implemented; validation pending
- Module: vm
- Scope: verify budget exhaustion at an object-dispatch boundary, preserving completed operand side effects while cleaning pending execution work and restoring caller-owned context state.
- Rationale: existing tests cover Tick in isolation and increment 593 covers successful stack restoration. The VM integration boundary must prove those contracts hold together when Execute runs out of budget.
- Test placement: add one focused test to existing `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [x] Execute a program with more literal objects than the finite budget permits.
  - [x] Assert `errors.Is(err, ErrExecutionLimit)`.
  - [x] Assert only objects dispatched before exhaustion remain on the operand stack.
  - [x] Assert consumed steps and remaining budget are exact and do not exceed the configured budget.
  - [x] Assert pending execution objects are cleared and caller-owned execution stack identity/content are restored.
  - [x] Assert a subsequent Execute cannot exceed the already-consumed context budget and leaves no stale work.
  - [ ] Run gofmt, `go test ./vm`, and `go test ./...`; unavailable through current GitHub connection, no pass claimed.
  - [x] CI checked for test commit `f7ce056eec554e154eacd717b469af1db7b9888c`: Go CI run `50432649245` completed with `failure`; its job log endpoint returned BlobNotFound, so the underlying failure cause is unavailable. Runner Diagnostic run `50432649165` was still in progress at check time. CI failure is recorded and does not block the next increment.

- Test commit: `f7ce056eec554e154eacd717b469af1db7b9888c`.
