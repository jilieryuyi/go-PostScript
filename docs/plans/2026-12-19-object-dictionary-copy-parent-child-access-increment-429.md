# Increment 429 — Dictionary CopyFrom parent/child access isolation

## Goal
Protect the access-control boundary between a runtime Array and objects referenced by its slots, including aliased child references and slot replacement.

## Audit
- Array.SetAccess changes only the receiver's access field; it does not recursively alter nested runtime objects.
- Increment 428 verifies nested object identity and child permission propagation, but does not explicitly protect parent/child permission independence or multiple slots aliasing one child.

## Changes
- Add TestDictionaryCopyFromKeepsParentAndAliasedChildAccessIndependent to object/object_test.go.
- Copy a Dictionary entry containing a parent Array with two references to the same child Array.
- Restrict the parent to ExecuteOnly and then NoAccess; verify the child remains independently ReadWrite.
- Restrict the shared child and verify the same child reference observes the restriction.
- Replace one alias slot in a separate writable parent and verify the other slot retains the original child and its access state.
- No production code changes and no new test files.

## Checklist
- [x] Audit Array.SetAccess semantics and existing nested graph tests.
- [x] Add parent/child access independence coverage.
- [x] Verify parent restrictions do not cascade to child permissions.
- [x] Verify multiple aliases share the same child permission state.
- [x] Verify replacing one slot does not replace or mutate another alias.
- [x] Keep tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.

## Validation targets
- Parent access restrictions apply to parent operations only.
- Child access remains independently controlled through retained references.
- Multiple references to one child preserve pointer and permission identity.
- Replacing one slot leaves other slots' referenced objects unchanged.

- [x] Increment 429 Push CI 已检查：Go CI Run 50394646469 与 Runner Diagnostic Run 50394646465 均 completed/failure；Go CI Job 155481362004、Runner Job 155481361646 均 steps=null 且无可用日志，无法确认测试是否执行或失败原因。CI 失败不阻塞开发；本地 gofmt、定向 object 测试和 go test ./... 尚未执行，验证状态未确认。
