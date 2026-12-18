# Increment 414 — Dictionary Copy delete/reinsert capacity and ordering

## Goal
Verify that a successful multi-key Copy leaves dictionary storage in a consistent state for subsequent deletion and alias-based reinsertion.

## Audit
- Existing tests cover alias overwrite/undef/reinsert in isolation and Copy overlap ordering in isolation.
- The missing integration is delete/reinsert after a multi-key Copy, including capacity reuse and insertion-order movement.
- Source-side duplicate canonical keys cannot be produced through the public Put API because Put canonicalizes and replaces aliases; avoid manufacturing invalid internal state in a VM test.

## Changes
- Extend the existing Copy overlap subtest in vm/vm_test.go.
- Delete a copied key, reinsert it through an equivalent String key, and assert it moves to the tail.
- Assert the dictionary returns to exactly full capacity without duplicate logical keys.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing alias reinsertion and Copy ordering coverage.
- [x] Cover delete/reinsert after successful Copy.
- [x] Verify canonical alias identity, final order, values, and capacity reuse.
- [x] Keep tests in vm/vm_test.go.
- [x] Update cumulative plan, status, log, and increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; not executed in this environment.
- [x] Push CI 检查：Go CI run 50390702882、Runner Diagnostic run 50390702985 检查时均 queued，job `steps=null`，测试步骤尚未启动；本地 gofmt 和 Go 测试未执行，运行验证未确认。

## Expected behavior
- Delete removes the logical entry and releases one capacity slot.
- Put using an equivalent key alias reuses that slot and appends the entry at the end.
- Final length equals capacity and no duplicate canonical key is introduced.