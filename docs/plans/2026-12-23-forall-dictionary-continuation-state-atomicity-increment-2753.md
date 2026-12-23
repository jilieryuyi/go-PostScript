# Increment 2753 — dictionary forall continuation overflow state atomicity

## Context

Increment 2748 and Increment 2749 cover exact-capacity dictionary pair scheduling and stack-content atomicity on continuation overflow. Increment 2753 closes a related state-integrity gap: a failed continuation advance must not mutate the marker or detach/replace its snapshot even when either destination stack is full.

## Scope

- Add `TestAdvanceForallDictionaryPairOverflowPreservesContinuationState` to the existing `vm/vm_test.go`.
- Exercise both operand-stack and execution-stack overflow for a width-2 dictionary continuation.
- Assert `ErrStackOverflow` and verify marker kind, procedure, index, width, snapshot values, ownership flag, and snapshot backing identity remain unchanged.
- No production changes and no new test file.

## Status

- [x] Increment 2752 full-suite validation recorded from user feedback; no test rerun.
- [x] Added dictionary continuation state atomicity coverage for both overflow boundaries.
- [x] Committed directly to `main`: `82384b150d4e57a3496a0eb8f53d9cd2dad54633` (regression) and `d258f957b6cd9a1af68c2b7f06c7019d5f5b772d` (strengthened full procedure-state assertion).
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Keep related VM control-flow and stack tests together in `vm/vm_test.go`. Ignore all CI results.
