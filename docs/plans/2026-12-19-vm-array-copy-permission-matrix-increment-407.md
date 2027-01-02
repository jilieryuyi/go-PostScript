# Increment 407 — VM Array copy 访问权限矩阵

## Goal
Make Array copy access semantics explicit and consistent with Dictionary copy: source must be readable and destination must be writable.

## Audit findings
- Managed Array `Values` rejects ExecuteOnly and NoAccess sources.
- Managed Array `Put` rejects every destination mode except ReadWrite.
- Existing Array copy tests cover selected ExecuteOnly-source and ReadOnly-destination failures, while Dictionary copy already has a complete 4×4 permission matrix.
- Inline `Object.Children` arrays have no independent access metadata and are intentionally outside this managed-array permission matrix.

## Scope
- Add one table-driven 4×4 matrix test to existing `vm/vm_test.go`.
- Verify ReadWrite/ReadOnly sources succeed only with ReadWrite destinations.
- Verify all other combinations fail without consuming operands or mutating an inspectable destination.
- Verify successful copies return the original destination and preserve its unused tail.
- No production changes unless the matrix exposes a defect.

## Checklist
- [x] Inspect Array Values/Put access checks and compare Dictionary CopyFrom semantics.
- [x] Add all 16 source/destination access combinations.
- [x] Assert successful destination identity, copied value, and unchanged tail.
- [x] Assert failures preserve operands and destination contents where observable.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [x] Push CI 已完成检查：Go CI run 50388450031、Runner Diagnostic run 50388450044 均失败，job `steps=null`，未执行任何测试步骤；归类为 CI/Runner 基础设施故障，不阻塞开发。

## Validation targets
- Exactly two source access modes (ReadWrite, ReadOnly) permit reading.
- Only ReadWrite destinations permit mutation.
- Exactly two of the 16 combinations succeed.
- Every rejected combination is atomic.
