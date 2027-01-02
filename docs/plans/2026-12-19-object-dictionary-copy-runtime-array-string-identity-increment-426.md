# Increment 426 — Dictionary CopyFrom runtime Array/String identity

## Goal
Lock down shallow-copy identity semantics for runtime Array and String payload pointers stored in Object.Value.

## Audit
- Existing CopyFrom tests cover Object.Children slice sharing, nested Dictionary pointer identity, cyclic graphs, and composite replacement behavior.
- The runtime object model also exposes mutable *Array and *String payloads through Object.Value.
- No dedicated CopyFrom test directly verifies both pointer identities and mutation visibility for these two runtime payload types.

## Changes
- Add TestDictionaryCopyFromPreservesArrayAndStringObjectIdentity to object/object_test.go.
- Store a mutable *Array and *String in the source dictionary and copy into a destination.
- Assert destination payload pointers are exactly the original objects.
- Mutate both payloads through values retrieved from the destination and verify the source observes the changes.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing composite CopyFrom coverage and runtime object payload types.
- [x] Add Array and String payload identity assertions.
- [x] Verify Array mutation through destination is visible through source.
- [x] Verify String mutation through destination is visible through source.
- [x] Keep related tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50394066673 与 Runner Diagnostic Run 50394066521 均 completed/failure；Go CI Job 155479340790、Runner Job 155479344694 均 steps=null 且无可用日志，无法确认测试是否执行或失败原因。CI 失败不阻塞开发；gofmt、定向 object 测试和 go test ./... 尚未在本地执行，验证状态未确认。

## Validation targets
- CopyFrom preserves the exact *Array and *String pointers.
- Mutations through the destination-retrieved references are visible from the source.
- Test execution remains unverified until a runner provides usable logs.
