# Increment 428 — Dictionary CopyFrom nested runtime access graph

## Goal
Verify that runtime object identity and access restrictions remain shared across multiple runtime-object layers after Dictionary.CopyFrom.

## Audit
- Increment 427 covers access modes for top-level *Array and *String values.
- Existing tests cover Object.Children nesting and nested Dictionary identity, but not the combined runtime graph *Array -> *Array -> (*String, *Dictionary) with access changes made through the copied graph.

## Changes
- Add TestDictionaryCopyFromPreservesNestedRuntimeObjectAccessGraph to object/object_test.go.
- Store a runtime root Array in a source Dictionary; the root contains an inner runtime Array, which contains a runtime String and Dictionary.
- Copy the source Dictionary and assert exact pointer identity at every layer.
- Restrict the nested String to ExecuteOnly and nested Dictionary to ReadOnly through references obtained from the destination.
- Verify the source graph observes the same restrictions and each nested object's APIs enforce them.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing runtime object and composite nesting coverage.
- [x] Add a multi-layer runtime Array/String/Dictionary graph test.
- [x] Verify pointer identity at root Array, inner Array, String, and Dictionary layers.
- [x] Verify nested String permission changes propagate through shared identity.
- [x] Verify nested Dictionary permission changes propagate through shared identity.
- [x] Keep related tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.

## Validation targets
- CopyFrom remains shallow across the complete runtime object graph.
- Nested permission changes are visible through source and destination references.
- ExecuteOnly String remains executable but not readable; ReadOnly Dictionary remains readable but not writable.
- Test execution remains unverified until a runner provides usable logs.

- [x] Increment 428 Push CI 已检查：Go CI Run 50394458785 与 Runner Diagnostic Run 50394458845 均 completed/failure；Go CI Job 155480714048、Runner Job 155480714101 均 steps=null 且无可用日志，无法确认测试是否执行或失败原因。CI 失败不阻塞开发；本地 gofmt、定向 object 测试和 go test ./... 尚未执行，验证状态未确认。
