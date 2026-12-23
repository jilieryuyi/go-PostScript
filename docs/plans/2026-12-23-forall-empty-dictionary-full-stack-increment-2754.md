# Increment 2754 — empty dictionary forall with full execution stack

## Context

Increment 2751 verifies that a non-empty dictionary forall fails atomically when the execution stack cannot reserve its procedure scope and continuation. Empty dictionaries are different: there is no iteration, so no marker or procedure body needs to be scheduled. The operator should simply consume its two operands and preserve already-pending execution work.

## Scope

- Add `TestForallEmptyDictionaryConsumesOperandsWithFullExecutionStack` to the existing `vm/vm_test.go`.
- Use an empty dictionary, a non-empty procedure, and an execution stack already at capacity with a sentinel pending item.
- Assert `operatorForall` succeeds, consumes the dictionary and procedure operands, does not grow or replace the execution stack, and preserves the pending item.
- No production changes and no new test file.

## Status

- [x] Increment 2752 full-suite validation recorded from user feedback; no test rerun.
- [x] Increment 2753 full-suite validation recorded from user feedback; no test rerun.
- [x] Added the empty-dictionary/full-execution-stack regression to `vm/vm_test.go`.
- [x] Committed directly to `main`: `bd55a1c117b0cecd5b18551edccc296b88f92fda`.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
