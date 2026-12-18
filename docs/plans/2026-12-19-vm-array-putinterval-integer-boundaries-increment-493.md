# Increment 493 — Array putinterval integer boundary atomicity

## Goal
Exercise invalid integer indices and destination-range overflow boundaries for both managed Array payloads and inline Children.

## Scope
- Add tests to existing vm/vm_test.go; do not create another test file.
- Cover negative start, maximum int64 start, and a source longer than the destination remainder.
- Assert each failure preserves all three operands and leaves destination storage unchanged.
- No production changes unless tests expose a concrete defect.

## Checklist
- [x] Inspect current putinterval validation and runtimeArray snapshot behavior.
- [x] Add managed and inline representation cases.
- [x] Cover negative, maximum-int64, and insufficient remaining capacity.
- [x] Assert operand stack and destination contents remain unchanged.
- [x] Keep tests grouped in vm/vm_test.go.
- [ ] Run gofmt, go test ./vm, go test ./...; not executed locally.
- [ ] Inspect CI and record outcome.

## Validation policy
CI failures do not block subsequent work. Never claim tests passed without execution evidence.
