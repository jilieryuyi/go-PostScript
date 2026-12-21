# Increment 2001 — Offset view copy and capacity boundaries

## Scope
Exercise Procedure and Array interval views with non-zero offsets and unequal source/destination lengths, including failure atomicity when a destination view is too short.

## Changes
- Added TestProcedureArrayViewCopyOffsetsAndCapacity to vm/vm_test.go.
- Copied an offset Procedure interval into a larger offset Array view and checked untouched prefix/suffix values.
- Copied an offset Array view into a larger offset Procedure interval and checked the parent Procedure storage and exact destination view result.
- Verified an undersized offset Array destination fails without changing the operand stack or backing storage.
- Reused the existing VM test file; no production change or additional test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result
