# Increment 2698 — loop exit through twelve stopped scopes preserves outer repeat/forall

## Goal
Cover the complementary control-flow path where `exit` targets a `loop` marker nested inside twelve `stopped` scopes, while outer `repeat` and `forall` continuations remain active.

## Checklist
- [x] Add `TestExitInsideLoopAcrossTwelveStoppedScopesPreservesRepeatAndForall` to the existing `vm/vm_test.go`.
- [x] Assert the loop body after `exit` is discarded and each of the twelve surrounding stopped scopes completes normally with its ordered false result and sentinel.
- [x] Assert both repeat iterations and both forall elements continue, with the expected operand sequence.
- [x] Assert the execution stack is empty, all backing slots are zeroed, and the context execution-stack reference is cleared.
- [x] Reuse the existing VM test file; add no test file or fixture and make no production-code change.
- [ ] Run focused and full Go tests locally; unavailable through the connected GitHub interface. Await user feedback. Ignore CI.

## Status
Regression authored and statically reviewed; runtime verification pending.
