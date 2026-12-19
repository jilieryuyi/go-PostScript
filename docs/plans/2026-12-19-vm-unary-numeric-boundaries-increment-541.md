# Increment 541 — unary numeric boundary behavior

## Goal
Lock down integer overflow and floating-point boundary behavior for neg, abs, ceiling, floor, round, and truncate.

## Inspection finding
- Integer `neg` and `abs` already explicitly reject MinInt64 rather than overflowing.
- Integer rounding operators preserve the original integer without converting through float64.
- Real rounding operators produce finite float results and the shared unary helper rejects non-finite inputs/results.
- Add regression coverage for these important guarantees and for real values adjacent to the int64 conversion boundary.

## Checklist
- [ ] Verify neg/abs at MinInt64 fail without consuming the operand.
- [ ] Verify neg/abs at MaxInt64 and ordinary negative values.
- [ ] Verify integer ceiling/floor/round/truncate preserve exact MinInt64/MaxInt64 values.
- [ ] Verify real rounding behavior near ±2^63 and for largest finite values.
- [ ] Verify NaN/infinities are rejected by all six operators without stack mutation.
- [ ] Keep tests grouped in vm/vm_test.go and record CI/validation state.

## Validation policy
Only executed checks may be marked passed. CI failures do not block continued development.
