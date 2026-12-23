# Increment 2701 — stop unwinds repeat and inner loop through twelve stopped scopes while preserving outer loop

## Goal
Verify that `stop` inside an inner loop nested in repeat is caught by the innermost of twelve stopped scopes, unwinds the inner loop and repeat continuations, allows the eleven outer stopped scopes to complete normally, and preserves an enclosing loop continuation.

## Checklist
- [x] Add `TestStopInsideRepeatAndLoopAcrossTwelveStoppedScopesPreservesOuterLoop` to existing `vm/vm_test.go`.
- [x] Construct exactly twelve stopped scopes: the outer loop invokes the twelfth stopped scope, which contains eleven nested stopped scopes.
- [x] Place repeat and inner loop inside the innermost stopped procedure; assert stop preserves the side effect before stop and discards the inner loop/repeat tails.
- [x] Assert the innermost stopped result is true, the eleven outer scopes return false with sentinels in order, and the outer loop continues before being terminated by exit.
- [x] Assert complete operand order, empty execution stack, zeroed backing slots, and cleared context execution-stack reference.
- [x] Reuse existing VM test file; no fixture or production code added.
- [ ] Await user full Go test feedback; CI ignored.

## Status
Regression authored and statically reviewed; runtime verification pending.
- Test commit: `a893d5eef59cc39347d8e9e1cfc94d330b413c20`.
