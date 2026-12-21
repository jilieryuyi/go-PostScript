# Increment 2028 — Procedure-backed Array copy access and aliasing

## Scope
Complete the access-mode matrix and overlapping-view semantics for Array views backed by Procedure storage.

## Regression cases
- ExecuteOnly and NoAccess source views must be rejected as unreadable.
- ExecuteOnly and NoAccess destination views must be rejected as non-writable.
- Overlapping source/destination views over the same Procedure storage must use snapshot semantics, not corrupt later source elements.

## Acceptance criteria
- Each rejected copy preserves the complete operand stack and Procedure backing storage.
- Overlapping copy produces deterministic memmove-like snapshot results.
- Extend the existing `TestProcedureBackedArrayViewCopyAccessAfterRestriction` in `vm/vm_test.go`; do not create another test file.
- Change production code only if a regression demonstrates a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector, configured fuzz jobs, Vet, and coverage
- [ ] Hosted CI terminal result

## Status
Plan created; regression expansion pending. Local Go execution is unavailable in this GitHub editing workflow.
