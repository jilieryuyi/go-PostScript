# Increment 541 — unary numeric boundary behavior

## Goal
Lock down integer overflow and floating-point boundary behavior for neg, abs, ceiling, floor, round, and truncate.

## Inspection finding
- Integer `neg` and `abs` already explicitly reject MinInt64 rather than overflowing.
- Integer rounding operators preserve the original integer without converting through float64.
- Real rounding operators produce finite float results and the shared unary helper rejects non-finite inputs/results.
- Add regression coverage for these important guarantees and for real values adjacent to the int64 conversion boundary.

## Checklist
- [x] Verify neg/abs at MinInt64 fail without consuming the operand.
- [ ] Verify neg/abs at MaxInt64 and ordinary negative values.
- [x] Verify integer ceiling/floor/round/truncate preserve exact MinInt64/MaxInt64 values.
- [x] Verify real rounding behavior near ±2^63 and for largest finite values.
- [x] Verify NaN/infinities are rejected by all six operators without stack mutation.
- [ ] Keep tests grouped in vm/vm_test.go and record CI/validation state.

## Implementation record
- Existing implementation already guards integer MinInt64 overflow for `neg` and `abs`; no production change was necessary.
- Added grouped tests for exact integer rounding identity at MinInt64 and MaxInt64.
- Added MinInt64 rejection and stack-preservation tests for `neg` and `abs`.
- Added large finite real tests around ±2^63 and ±MaxFloat64 for all six unary operations.
- Added NaN and ±Inf rejection/stack-preservation tests for `neg`, `abs`, `ceiling`, `floor`, `round`, and `truncate`.
- Tests remain in `vm/vm_test.go`.
- Local gofmt and Go tests have not been executed through this GitHub connection; no pass is claimed.
- Go CI Run `50421302154` and Runner Diagnostic Run `50421302202` are pending/queued for test commit `82f6138`; both jobs currently have zero steps. Previous CI failures/cancellations in this runner environment have not exposed actual Go test output.

## Validation policy
Only executed checks may be marked passed. CI failures do not block continued development.
