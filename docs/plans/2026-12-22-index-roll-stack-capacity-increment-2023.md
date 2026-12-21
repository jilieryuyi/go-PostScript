# Increment 2023 — Index and roll at operand stack capacity

## Scope
Lock down successful execution at the configured operand-stack limit for the index and roll operators.

## Cases
- Fill a three-slot operand stack with two values and an index operand; index must replace the control operand with the selected value and retain the configured limit.
- Fill a five-slot operand stack with three values and the roll count/shift pair; roll must rotate in place, consume both controls, and retain the configured limit.

## Acceptance criteria
- Both operators succeed when their input stack is exactly at capacity.
- Final stack depth, limit, and value order match expectations.
- Tests remain grouped in vm/vm_test.go; no production change or extra test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression tests committed; validation pending. Local Go execution is unavailable in this workflow.
