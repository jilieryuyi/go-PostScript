# Increment 431 — Nested Array Slice access snapshots

## Goal
Close the Array/String coverage asymmetry for nested slice access snapshots under sequential ancestor restrictions.

## Audit
- Existing nested-slice tests cover Array ReadOnly inheritance and String multi-level restrictions.
- String already exercises the sequence: root ReadOnly, child ExecuteOnly, grandchild retains creation-time ReadWrite.
- Array lacked the equivalent sequence, leaving its nested-view behavior less directly specified.

## Changes
- Add TestNestedArraySliceAccessSnapshotsAcrossAncestorRestrictions to object/object_test.go.
- Create root, child, and grandchild Array views.
- Restrict root to ReadOnly and child to ExecuteOnly; verify the grandchild retains its creation-time ReadWrite mode.
- Verify the grandchild can mutate shared backing storage and the root observes the change.
- Verify ExecuteOnly child rejects reads but permits executable snapshots.
- Restrict the grandchild to NoAccess and verify ancestor access modes remain unchanged and restrictions cannot be reversed.
- No production code changes and no new test files.

## Checklist
- [x] Audit nested Array/String access snapshot tests.
- [x] Add Array parity regression test.
- [x] Verify ancestor restrictions do not rewrite descendant access metadata.
- [x] Verify shared storage remains aliased through the unrestricted descendant.
- [x] Verify ExecuteOnly API behavior and monotonic restriction.
- [x] Keep tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.

## Validation targets
- Array nested views preserve creation-time access snapshots.
- Restricting root and child views does not mutate grandchild access.
- Grandchild writes remain visible through the root backing array.

- [x] Push CI 已检查：Runner Diagnostic Run 50395067313 与 Go CI Run 50395067286 均 completed/failure；对应 Job 155482800149、155482801633 均 steps=null 且无可用日志，无法确认测试是否执行或失败原因。CI 失败不阻塞开发；本地 gofmt、定向 object 测试和 go test ./... 尚未执行，验证状态未确认。
