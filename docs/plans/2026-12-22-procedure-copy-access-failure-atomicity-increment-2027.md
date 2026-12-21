# Increment 2027 — Procedure copy access failure atomicity

## Scope
Complete the Procedure-to-Procedure copy access matrix and verify rejected operations are fully atomic.

## Cases
- ExecuteOnly Procedure source with writable Procedure destination.
- ReadOnly Procedure destination.
- NoAccess Procedure destination.

## Acceptance criteria
- Each case returns the expected access error.
- A pre-existing unrelated lower operand and both copy operands remain unchanged.
- Destination Procedure children remain unchanged.
- Tests stay grouped in the existing `vm/vm_test.go`; no new test file.
- No production changes unless a regression exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector, configured fuzz jobs, Vet, and coverage
- [ ] Hosted CI terminal result

## Status
Plan created; implementation pending. Local Go execution is not available in this GitHub editing workflow.
