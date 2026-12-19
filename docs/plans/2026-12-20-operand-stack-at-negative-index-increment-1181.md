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

## Delivery status
- [x] Added `At(-1)` regression to the existing `vm/vm_test.go` stack-boundary test.
- [x] Verified by source inspection that the assertion checks `ErrStackUnderflow` and then confirms the stack top remains 2.
- [ ] `gofmt`, `go test ./vm`, and `go test ./...` not run in this environment.
- [x] Checked push-triggered Actions and combined commit statuses for `d69c5a282dc0ea3bc8e020163ca65e160a7d17f0`: no runs/status checks returned. CI is unavailable/unconfirmed, not passing.
- Status: test change committed; runtime/CI validation pending.

### CI follow-up
- The repository Actions run list subsequently exposed Go CI run `50547709793` for code commit `d69c5a282dc0ea3bc8e020163ca65e160a7d17f0`; it is `pending` and has zero jobs so far.
- Therefore CI has been triggered but has not started executing. No tests, coverage, race, fuzz, or vet result is available.
- Current `main` combined status is also `pending` with zero status checks; this reflects the documentation HEAD, not a successful validation.
