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

## Commits
- Test: `9e6999da1a7205736f80a363bd3046a61a93be30`.
- Plan index: `ad8e55d3df20e2be3ca178a4e88e3356b9f27dfd`.
- Progress log: `1e5963fd1d9b67664b6ab97d3b0d4b78e50ec864`.
- Archive: `98442cc4c2a6bc9ea1ac3af8222698a969a37705`.
