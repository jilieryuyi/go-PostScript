# Increment 2000 — Procedure-backed Array view copy restrictions

## Scope
Verify that Array views backed by Procedure storage observe access restrictions applied after view creation, including copy source reads and destination writes.

## Changes
- Added TestProcedureBackedArrayViewCopyAccessAfterRestriction to vm/vm_test.go.
- Verified a ReadOnly source view remains readable and copyable.
- Verified a source view observes a later NoAccess restriction and copy fails atomically.
- Verified a destination view observes a later ReadOnly restriction and copy fails atomically.
- Checked exact destination result/storage and operand-stack preservation.
- Reused the existing VM test file; no production change or additional test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result
