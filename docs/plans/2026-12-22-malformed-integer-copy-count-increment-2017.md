# Increment 2017 — Malformed integer copy count payloads

## Scope
Verify the integer-count `copy` path rejects malformed values tagged as Integer without panicking or mutating the operand stack.

## Cases
- String payload under IntegerKind.
- Unsigned integer payload under IntegerKind.
- Nil payload under IntegerKind.

## Acceptance criteria
- Each case returns the malformed integer payload error.
- The complete operand stack remains unchanged.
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
