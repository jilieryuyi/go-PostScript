# Increment 2011 — Integer-count copy boundary audit

## Scope
Audit the integer-count branch of PostScript copy and close the extreme signed integer and missing-source operand gaps.

## Cases
- MinInt64 count rejection.
- MaxInt64 count rejection.
- count=1 with no source operand.
- Positive count exceeding the available operands.

## Acceptance criteria
- Invalid counts return an error without panic.
- The complete operand stack is unchanged after each rejection.
- Tests remain grouped in vm/vm_test.go.
- No production change absent a demonstrated defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Implementation committed; validation pending. Local Go execution has not been performed.
