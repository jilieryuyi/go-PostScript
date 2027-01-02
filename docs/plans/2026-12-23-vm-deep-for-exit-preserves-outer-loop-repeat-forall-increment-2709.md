# Increment 2709 — deep for exit preserves outer loop, repeat, and forall

## Goal
Extend deep stopped-scope exit coverage so an exit targeting an inner for preserves every unrelated enclosing continuation: repeat, forall, and the outer loop.

## Checklist
- [x] Inspect existing deep for-exit, repeat/forall, and outer-loop regressions.
- [x] Add one table-driven test for stopped depths 13, 16, and 32 in existing vm/vm_test.go.
- [x] Verify the inner for exits after its first iteration and discards its remaining body.
- [x] Verify every enclosing stopped scope completes normally, returning false and running its sentinel.
- [x] Verify both repeat iterations and both forall values resume.
- [x] Verify the outer loop resumes after forall and exits only at its own later exit operator.
- [x] Assert exact operand order/depth and execution-stack/backing-slot/context-reference cleanup.
- [ ] Await user feedback for full go test ./... -count=1 -v -timeout 300s; do not rerun locally. Ignore CI.

## Constraints
- Work directly on main.
- Keep related VM tests in the existing vm/vm_test.go; no additional test file.
- No production changes unless a concrete defect is demonstrated.

## Implementation
- Test: TestExitInsideForAcrossDeeperStoppedScopesPreservesOuterLoopRepeatAndForall.
- Depths: 13, 16, 32.
- Commit: c9cd361bd3ca949684c2e65d702869504e1f5fe6.

## Status
Implementation and static review complete; runtime validation pending user feedback (about 80%). CI ignored.
