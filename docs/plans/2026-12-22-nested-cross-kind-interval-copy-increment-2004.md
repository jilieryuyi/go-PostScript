# Increment 2004 — Nested cross-kind interval alias copy

## Scope
Cover copying from a nested Procedure interval view into an overlapping Array alias sharing the same Procedure identity.

## Changes
- Added TestNestedProcedureArrayViewCopyOverlap to vm/vm_test.go.
- Source is a nested getinterval view over a Procedure; destination is an ArrayViewForIdentity over a shifted overlapping region of the same parent.
- Verified copy uses a stable source snapshot and writes only the destination range.
- Verified the parent Procedure and a sibling Array alias observe the expected final values.
- Verified copy returns the exact destination Array view.
- Kept tests grouped in vm/vm_test.go; no production change or additional test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result
