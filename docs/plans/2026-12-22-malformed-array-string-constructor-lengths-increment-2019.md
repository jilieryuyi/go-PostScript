# Increment 2019 — Malformed array and string constructor lengths

## Scope
Exercise the `array` and `string` constructors with invalid length operands and verify rejection is atomic.

## Cases
- IntegerKind with String, unsigned integer, and nil payloads for both constructors.
- A RealKind operand for both constructors to cover a wrong operand kind.
- A sentinel operand below the invalid length verifies the entire operand stack remains unchanged.

## Acceptance criteria
- Every malformed or wrong-kind length is rejected.
- No operand is consumed or rewritten on failure.
- Tests remain grouped in `vm/vm_test.go`; no additional test file.
- No production change unless a regression test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression tests committed; validation pending. Local Go execution is unavailable in this workflow.
