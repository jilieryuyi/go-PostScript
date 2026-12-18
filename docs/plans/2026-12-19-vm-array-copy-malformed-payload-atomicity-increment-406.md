# Increment 406 — VM Array copy 异常载荷校验与失败原子性

## Goal
Verify malformed source and destination array payloads are rejected atomically by the VM `copy` operator.

## Audit findings
- `runtimeArray` rejects typed-nil `*object.Array` payloads and unexpected non-nil payload types.
- Array copy validates the destination and source through `runtimeArray` before writing destination elements.
- Existing copy tests cover short destinations, mixed kinds, overlap, access failures, and valid managed/inline representations, but did not explicitly exercise malformed ArrayKind payloads at the operator boundary.

## Scope
- Add one focused test to existing `vm/vm_test.go`; no new test file.
- Cover nil and wrong-type payloads for both source and destination.
- Assert every failure preserves the complete operand stack.
- For valid managed destinations paired with malformed sources, assert destination contents remain unchanged.
- No production changes unless the test reveals a defect.

## Checklist
- [x] Inspect `runtimeArray` and `operatorCopy` validation order.
- [x] Add source typed-nil and wrong-type payload cases.
- [x] Add destination typed-nil and wrong-type payload cases.
- [x] Assert failed copies preserve operands and any inspectable destination backing.
- [x] Reuse `vm/vm_test.go`; no new test file.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution not yet verified.
- [ ] Inspect push CI; CI/Runner failures remain non-blocking.

## Validation targets
- Malformed source payloads fail without consuming operands or changing the valid destination.
- Malformed destination payloads fail without consuming operands.
- No panic occurs for typed-nil or unexpected payload types.
