# Increment 1180 — VM operand stack read-only access regression

- Branch: `main`
- Status: Implementation complete; validation pending
- Goal: correct the existing VM stack test so it verifies that `OperandStack.At` is a read-only, bottom-indexed accessor.
- [x] Inspect `OperandStack.At` implementation and the colocated test.
- [x] Correct the contradictory assertion in the existing `vm/vm_test.go`; no new test file.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...` where an executable checkout is available.
- [ ] Inspect the workflow result for the resulting code commit and record the actual status.
- [ ] If CI exposes a failure, inspect job steps/logs and fix actionable code/test failures; do not treat queued runs as passing.
- [x] Update the development ledger/status with implementation and current validation state.

## Findings
The `At(1)` call returns the bottom-indexed item and must not mutate the stack. The subsequent assertion currently expects the top item to change from 2 to 1, contradicting both the implementation and the documented accessor semantics.

## Test organization
Keep this regression in the existing `vm/vm_test.go` file. No new test file is warranted for this accessor assertion.

## Completion criteria
The assertion verifies the top remains 2 after reading index 1; focused and full tests have been run, and CI status is explicitly recorded.

## Delivery status
- [x] Corrected the existing assertion in `vm/vm_test.go`; the full original 898,772-byte test file was preserved.
- [x] No new test file created; the regression remains grouped with VM stack tests.
- [ ] `gofmt`, `go test ./vm`, and `go test ./...` not run in this environment.
- [x] Checked push-triggered Actions runs for code commit `efb29c5010ac875230cf97387f043c4d5b8e257f`: no workflow runs were returned. CI status is unavailable, not passing.
- Status: implementation complete; runtime/CI validation pending.
