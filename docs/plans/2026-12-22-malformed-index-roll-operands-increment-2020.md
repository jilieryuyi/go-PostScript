# Increment 2020 — Malformed index and roll operands

## Scope
Verify stack-manipulation operators reject malformed integer payloads without consuming or rearranging any operands.

## Cases
- `index`: String, unsigned integer, and nil payloads tagged as IntegerKind.
- `roll`: malformed count and malformed shift operands independently.
- A lower sentinel value ensures atomicity checks include operands below the operator arguments.

## Acceptance criteria
- All malformed operands are rejected.
- The complete operand stack remains byte-for-byte equivalent at the object-value level after each failure.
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
