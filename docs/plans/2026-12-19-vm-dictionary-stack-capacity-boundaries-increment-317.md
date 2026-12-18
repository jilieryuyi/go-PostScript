# Increment 317 — Dictionary stack capacity boundaries

## Goal
Exercise begin/end at the dictionary-stack capacity boundary, including operand preservation, capacity reuse after end, and Execute rollback after a runtime overflow.

## Audit
- Existing `TestBeginPreservesDictionaryOperandWhenDictionaryStackIsFull` covers a full stack at one boundary.
- Existing `TestDictionaryStackPushPopAndShadowLookup` covers direct stack push overflow and pop.
- Existing rollback tests cover begin/end restoration but not an interpreter-level begin overflow after a successful begin.
- Extend `vm/vm_test.go`; do not create another test file.

## Scope
- Add a direct operator test that fills the dictionary stack to its limit, verifies failed begin leaves its dictionary operand and stack unchanged, then uses end to free one slot and successfully begins again.
- Add an interpreter test that succeeds on the first begin but overflows on the next begin; verify dictionary-stack identities are restored, failed begin's operand remains, execution stack is cleared, and interpreter reuse succeeds.
- No production changes unless a defect is demonstrated.

## Checklist
- [x] Audit existing capacity and begin/end rollback tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestBeginCapacityBoundaryPreservesOperandAndReusesSlotAfterEnd` and `TestExecuteBeginCapacityOverflowRestoresDictionaryStackAndAllowsReuse` to existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; not executed in this session, so runtime validation remains unverified.
- [x] Inspect CI for test commit `1b6d44dc`: pending final result at initial inspection.
- [ ] Update development plan, status, and log.

## Validation
Check exact dictionary-stack length and pointer identities, operand preservation on overflow, slot reuse after end, and interpreter recovery after failed execution.
