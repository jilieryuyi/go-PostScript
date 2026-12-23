# Increment 2752 — initial dictionary forall operand-stack overflow atomicity

## Context

Increment 2750 covers successful initial dictionary forall scheduling when the operand and execution stacks have exactly enough capacity. Increment 2751 covers execution-stack exhaustion while preserving the original operands and pending execution item. The remaining boundary is the interaction between the two consumed input operands and the two-object key/value result: capacity must be evaluated after accounting for the operands that forall removes.

## Scope

- Correct the invalid overflow expectation in the existing `vm/vm_test.go` test, renamed to `TestForallDictionaryOperandStackReplacementCapacityPreservesPendingWork`.
- Use a one-entry dictionary (iteration width 2), a procedure operand, and an operand stack with only one free slot before the operator consumes its two input operands.
- Verify that the operation succeeds because the consumed operands free enough capacity for the key/value pair; assert the resulting pair, continuation scheduling, and preservation of pending execution work.
- No production changes and no new test file.

## Status

- [x] Increment 2750 full-suite validation recorded from user feedback; no test rerun.
- [x] Increment 2751 full-suite validation recorded from user feedback; no test rerun.
- [x] Added initial dictionary forall operand-stack overflow atomicity regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `5933cbb964f017e832f9e5b8832464d8df025818`.
- [x] Earlier full-suite pass was reported by the user.
- [x] Corrected the flawed test expectation after the subsequent failure report; no production change was needed.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after syncing the corrected `main`; runtime validation complete, and the test was not rerun.
- Completion: 100%; corrected regression coverage and user-reported full-suite validation complete.

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
