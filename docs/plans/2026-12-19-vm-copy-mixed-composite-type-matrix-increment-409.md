# Increment 409 — VM copy 混合复合类型矩阵

## Goal
Lock down rejection behavior for all directed cross-type combinations among Array, String, and Dictionary operands.

## Audit findings
- Existing tests cover selected Array/Dictionary and Array/String mismatches, plus malformed Array and Dictionary payloads.
- `operatorCopy` dispatches Dictionary first, String second, and Array fallback last; a complete six-case directed matrix was not present.
- The key invariant is failure atomicity: the source/destination operands remain on the stack and destination composite contents remain unchanged.

## Scope
- Add one table-driven test to existing `vm/vm_test.go`.
- Cover Array→String, Array→Dictionary, String→Array, String→Dictionary, Dictionary→Array, and Dictionary→String.
- Snapshot destination contents using each composite's public inspection API.
- No production changes unless the matrix exposes a defect.

## Checklist
- [x] Inspect existing mixed-type and malformed-payload coverage.
- [x] Add all six directed cross-type combinations.
- [x] Assert each mismatch returns an error and preserves the complete operand stack.
- [x] Assert the destination Array, String, or Dictionary contents remain unchanged.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [x] Push CI 已检查：Go CI run 50389192300 与 Runner Diagnostic run 50389192266 均已触发，检查时仍为 queued，job `steps=null`，尚未执行测试步骤；CI/Runner 故障不阻塞开发。

## Validation targets
- All six mismatched type pairs are rejected.
- No mismatch consumes or rewrites either operand.
- No mismatch partially mutates the destination composite.
