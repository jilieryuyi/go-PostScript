# Increment 2702 — stop unwinds forall, repeat, and inner loop through twelve stopped scopes while preserving outer loop

## Goal
Verify that `stop` from inside a `forall` procedure unwinds the remaining forall iteration, its enclosing repeat, and an inner loop, is caught by the innermost of twelve stopped scopes, and preserves the outer loop continuation.

## Checklist
- [x] Add `TestStopInsideForallRepeatAndLoopAcrossTwelveStoppedScopesPreservesOuterLoop` to existing `vm/vm_test.go`.
- [x] Nest forall inside repeat, repeat inside an inner loop, and all three inside twelve stopped scopes.
- [x] Assert the first forall item and side effect before stop survive, while remaining forall work and inner loop/repeat continuations are discarded.
- [x] Assert the innermost stopped result is true, the eleven outer stopped results are false with ordered sentinels, and the outer loop continues before exiting.
- [x] Assert complete operand order, empty execution stack, zeroed backing slots, and cleared context execution-stack reference.
- [x] Reuse existing VM test file; no fixture or production code added.
- [ ] Await user full Go test feedback; Increment 2701 also remains pending user verification. CI ignored.

## Status
Regression authored and statically reviewed; runtime verification pending.
- Test commit: `0a7d7748c2f40b1edf4d00edb29f46813636bb25`.
