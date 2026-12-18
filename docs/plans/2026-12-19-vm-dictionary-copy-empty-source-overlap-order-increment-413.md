# Increment 413 — Dictionary Copy empty source and overlap ordering

## Goal
Pin down successful Copy semantics for empty sources and partially overlapping dictionaries, including deterministic destination entry ordering.

## Audit findings
- Existing tests cover one-key replacement, canonical key aliases, exact-capacity merges, and capacity overflow.
- Existing capacity/recovery tests cover failure behavior; no need to repeat those cases.
- The uncovered successful boundary cases are an empty source copied into a non-empty destination and a multi-key overlap where new keys append without reordering existing destination entries.

## Scope
- Extend the existing TestDictionaryCopyOperatorReplacesAndReturnsDestination in vm/vm_test.go.
- Add an empty-source subtest proving the destination remains intact and is returned.
- Add a multi-key overlap subtest proving replaced entries retain their original destination positions, destination-only entries remain, and new source keys append in source order.
- No production changes and no new test file.

## Checklist
- [x] Audit existing replacement, alias, capacity, and overflow tests.
- [x] Cover empty source to non-empty destination.
- [x] Cover multi-key overlap and destination entry ordering.
- [x] Assert successful result is the original destination object.
- [x] Reuse vm/vm_test.go; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution not yet verified.
- [x] Push CI 检查：Go CI run 50390421223、Runner Diagnostic run 50390421154 检查时均 queued，job `steps=null`，测试尚未启动；本地 gofmt 和 Go 测试未执行，运行验证未确认。

## Validation targets
- Empty source leaves destination entries unchanged.
- Overlapping values are replaced in-place without changing existing key order.
- Destination-only entries remain; new source keys append in source iteration order.