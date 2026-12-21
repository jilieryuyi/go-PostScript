# Increment 2005 — Nested cross-kind Array-to-Procedure interval alias copy

## Scope
Cover the reverse direction of Increment 2004: an Array view sharing a Procedure's identity is the source, while a nested Procedure interval is the destination.

## Acceptance criteria
- Source values are snapshotted before overlapping destination writes.
- Parent Procedure storage reflects only the intended destination interval.
- An independently-created sibling Array view observes the updated backing values.
- The exact destination Procedure interval object remains on the operand stack.
- Keep the regression in vm/vm_test.go; do not add another test file or change production code without a demonstrated defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race
- [ ] Configured Fuzz targets
- [ ] Vet and coverage
- [ ] Hosted CI terminal result for the final source SHA

## Status
Implemented; validation pending. Local Go execution is unavailable in this workflow.
