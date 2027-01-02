# Increment 2008 — Procedure copy failure atomicity

## Scope
Verify rejected Procedure copy operations do not partially consume operands or modify destination storage.

## Cases
- ExecuteOnly Procedure source with writable Procedure destination.
- ReadOnly Procedure destination.
- NoAccess Procedure destination.

## Acceptance criteria
- Each case returns the expected access error.
- Entire operand stack remains identical, including unrelated lower operands.
- Entire destination Procedure storage remains identical.
- Tests remain grouped in vm/vm_test.go; no extra test file.
- No production changes unless the regression test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Implemented; validation pending. Local Go execution is unavailable in this workflow.
