# Increment 1558 — interval cross-type validation

## Goal
Strengthen getinterval/putinterval cross-type and malformed-payload regression coverage.

## Scope
- Reject getinterval on non-array/non-string operands without consuming the operand stack.
- Reject array-to-string and string-to-array putinterval source mismatches atomically.
- Verify destination contents remain unchanged on cross-type failures.
- Keep all tests in existing vm/vm_test.go.

## Acceptance
- [ ] Invalid getinterval container is rejected atomically.
- [ ] Both putinterval cross-type directions are rejected atomically.
- [ ] Destination backing data and operand stack remain unchanged.
- [ ] Hosted CI result is inspected and recorded.
