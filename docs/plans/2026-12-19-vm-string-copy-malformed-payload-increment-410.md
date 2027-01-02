# Increment 410 — VM String copy malformed payload 原子性

## Goal
Verify that malformed String runtime payloads are rejected on both source and destination operands without consuming stack values or mutating a valid destination.

## Audit findings
- `runtimeString` validates String kind, pointer type, and typed-nil payload.
- Existing String copy tests cover overlap, access, UTF-8, empty values, self-copy, and mixed String/Array types.
- The missing direct coverage is typed-nil and wrong-type String payloads in both operand positions.

## Scope
- Add a single table-driven test to existing `vm/vm_test.go`.
- Cover nil and wrong-type source payloads, plus nil and wrong-type destination payloads.
- Snapshot a valid destination String when present and assert bytes remain unchanged after rejection.
- No production changes and no new test file.

## Checklist
- [x] Audit runtimeString and existing String copy tests.
- [x] Cover typed-nil and wrong-type source payloads.
- [x] Cover typed-nil and wrong-type destination payloads.
- [x] 补充 Dictionary typed-nil 源/目标 payload 用例，复用既有 Dictionary malformed/mixed 测试函数；无新增测试文件。
- [x] Assert failed copy preserves the complete operand stack.
- [x] Assert valid destination bytes remain unchanged for malformed-source cases.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [x] Push CI 已检查：Go CI run 50389490530 与 Runner Diagnostic run 50389490533 均已触发，检查时仍为 queued，job `steps=null`，尚未执行测试步骤；CI/Runner 故障不阻塞开发。

## Validation targets
- All four malformed String payload cases are rejected.
- No failure consumes operands or changes valid destination bytes.
