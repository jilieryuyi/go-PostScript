# Increment 2752 — initial dictionary forall operand-stack overflow atomicity

## Context

Increment 2750 covers successful initial dictionary forall scheduling when the operand and execution stacks have exactly enough capacity. Increment 2751 covers execution-stack exhaustion while preserving the original operands and pending execution item. The remaining initial-scheduling boundary is insufficient operand capacity for the dictionary's two-object key/value pair.

## Scope

- Add `TestForallDictionaryOperandStackOverflowPreservesPendingWork` to the existing `vm/vm_test.go`.
- Use a one-entry dictionary (iteration width 2), a procedure operand, and an operand stack with only one free slot.
- Keep a pending execution item on a sufficiently sized execution stack.
- Assert `ErrStackOverflow`, unchanged dictionary/procedure operands, unchanged pending execution work, and no writes into the unused operand backing slot.
- No production changes and no new test file.

## Status

- [x] Increment 2750 full-suite validation recorded from user feedback; no test rerun.
- [x] Increment 2751 full-suite validation recorded from user feedback; no test rerun.
- [x] Added initial dictionary forall operand-stack overflow atomicity regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `5933cbb964f017e832f9e5b8832464d8df025818`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
