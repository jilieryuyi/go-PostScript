# Increment 412 — Dictionary Copy capacity failure recovery

## Goal
Verify that a capacity failure does not poison a later retry when the caller repairs the destination while retaining the original operands.

## Audit findings
- Existing tests already cover nested Dictionary identity, shared Array/String/Procedure references, exact-capacity alias merges, capacity overflow atomicity, and preservation of operands and destination entries.
- The remaining useful edge is recovery on the same VM operand stack after a capacity failure.

## Scope
- Extend the existing `TestDictionaryCopyOperatorCapacityAliasMergeAndOverflowAreAtomic` overflow subtest in `vm/vm_test.go`.
- After verifying the first failure is atomic, delete the destination-only entry to free capacity.
- Retry the same `copy` operation without rebuilding operands.
- Assert the retry succeeds, returns the destination dictionary, and copies the source-only entry.
- No production changes and no new test file.

## Checklist
- [x] Audit existing reference identity, alias merge, and capacity failure coverage.
- [x] Preserve first-attempt operand and destination atomicity assertions.
- [x] Repair destination capacity after failure and retry using the same operands.
- [x] Assert successful retry result and copied value.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [x] Push CI 检查：Go CI run 50390087533、Runner Diagnostic run 50390087651 检查时均 queued，job `steps=null`，尚未执行测试；本地 gofmt 与 Go 测试未执行，运行验证未确认。

## Validation targets
- First copy fails without changing operands or destination entries.
- Removing one destination-only entry frees capacity.
- Retrying with the same operands succeeds and leaves exactly the destination dictionary on the operand stack.
