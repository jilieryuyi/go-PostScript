# Increment 2010 — Cross-kind malformed payload atomicity

## Scope
Exercise malformed Array runtime payloads when the opposite operand is a Procedure, closing cross-kind gaps beyond same-kind malformed Array coverage.

## Cases
- Wrong-type and nil Array source payload copied to a valid Procedure destination.
- Valid Procedure source copied to wrong-type and nil Array destination payloads.

## Acceptance criteria
- Every malformed payload is rejected without panic.
- Full operand stack remains unchanged.
- Procedure destination children remain unchanged when the source Array is malformed.
- Tests stay grouped in vm/vm_test.go; no extra test file.
- No production changes absent a demonstrated defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Implemented; validation pending. Local Go execution is unavailable in this workflow.
