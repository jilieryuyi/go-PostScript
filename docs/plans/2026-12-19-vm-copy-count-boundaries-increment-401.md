# Increment 401 — VM `n copy` 计数边界与失败原子性

## Goal
Lock down integer-count `copy` behavior for zero, negative, insufficient operands, malformed integer payloads, and exact stack preservation.

## Audit findings
- `integerOperand` accepts only IntegerKind carrying an int64; malformed payloads are rejected before stack mutation.
- The count is bounded by the number of operands beneath it before converting to int, preventing oversized slice indices.
- Zero is valid: the count operand is consumed and no values are duplicated.
- Negative and over-available counts are rejected before mutation.
- The previous increment fixed final stack-capacity arithmetic; this increment adds regression coverage for the remaining count-domain boundaries.

## Scope
- Add table-driven tests to the existing `TestCopySupportsOperandStackAndArrayDestinations`.
- Assert successful zero-copy result and failure atomicity for invalid counts.
- No new test file and no production change unless tests expose a defect.

## Checklist
- [x] Inspect integer operand validation and count/index arithmetic.
- [ ] Add zero-count success on a full operand stack.
- [ ] Add negative, insufficient-operand, and malformed-payload failure tests with unchanged stack.
- [ ] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution.
- [ ] Inspect push CI; infrastructure failures do not block development.
