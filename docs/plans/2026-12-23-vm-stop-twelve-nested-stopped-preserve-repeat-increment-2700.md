# Increment 2700 — stop through twelve nested stopped scopes preserves outer repeat

## Goal
Verify that `stop` is caught by the innermost of twelve nested `stopped` operators, that the eleven outer scopes complete normally, and that the enclosing repeat continues for both iterations.

## Checklist
- [x] Add `TestStopInsideTwelveNestedStoppedScopesPreservesOuterRepeat` to existing `vm/vm_test.go`, and explicitly invoke the nested procedure with `exec`.
- [x] Assert only the innermost stopped returns true; the eleven outer stopped scopes return false.
- [x] Assert the innermost procedure tail is discarded, all outer sentinels run in order, and repeat resumes twice.
- [x] Assert operand ordering, empty execution stack, zeroed backing slots, and cleared context execution-stack reference.
- [x] Reuse existing VM test file; no fixture or production code added.
- [ ] Await user Go test feedback; CI ignored.

## Status
Regression authored and statically reviewed; runtime verification pending.
