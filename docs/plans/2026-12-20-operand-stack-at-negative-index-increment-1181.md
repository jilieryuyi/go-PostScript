# Increment 1181 — OperandStack.At negative-index boundary

- Branch: `main`
- Status: Implementation complete; validation pending
- Goal: explicitly cover negative bottom-based indices for the public operand-stack accessor.
- [x] Inspect `OperandStack.At` bounds check and existing consolidated stack test.
- [x] Archive this increment before changing code.
- [x] Add a negative-index regression to the existing `TestOperandStackBoundariesAndOrder` in `vm/vm_test.go`.
- [x] Assert `At(-1)` returns `ErrStackUnderflow` and leaves the top item unchanged.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...` on an executable checkout.
- [ ] Inspect push-triggered Go CI and record actual job/log outcomes.
- [ ] Update development log/status with validation evidence.

## Scope and test organization
No production change is indicated: `OperandStack.At` already rejects negative indices. This increment closes a missing regression assertion in the existing VM stack test. Keep all related VM tests in `vm/vm_test.go`; do not add a separate test file.

## Completion criteria
The negative index is explicitly tested, the stack remains unchanged after the rejected access, and validation/CI state is reported without treating missing or queued runs as passing.