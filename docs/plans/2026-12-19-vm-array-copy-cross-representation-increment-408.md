# Increment 408 — VM Array copy 跨表示复制一致性

## Goal
Verify bidirectional copy behavior between managed `*object.Array` values and inline `Object.Children` arrays.

## Audit findings
- Existing tests already cover empty managed arrays, zero-length views, overlapping managed and inline backing storage, shallow nested identity, and destination-tail preservation.
- `runtimeArray` snapshots both managed and inline source contents before the destination write.
- The missing explicit matrix is the four source/destination representation combinations.

## Scope
- Add one table-driven test to existing `vm/vm_test.go`.
- Cover managed→managed, managed→inline, inline→managed, and inline→inline.
- Verify the copied prefix, preserved destination tail, single destination result, and destination identity/backing storage.
- No production changes unless a regression is exposed.

## Checklist
- [x] Audit existing Array copy tests to avoid duplicating empty, overlap, and tail coverage.
- [x] Add all four source/destination representation combinations.
- [x] Assert copied values and preserved trailing destination element.
- [x] Assert successful copy leaves exactly the original destination result.
- [x] Assert inline destination retains its Children backing storage.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [x] Push CI 已检查：Go CI run 50388864580 与 Runner Diagnostic run 50388864761 均已触发，检查时仍为 queued，job `steps=null`，尚未执行测试步骤；CI/Runner 故障不阻塞开发。

## Validation targets
- All four representation combinations copy the same source prefix.
- Both destination forms retain elements beyond the copied source length.
- The copy result identifies the original destination representation.
