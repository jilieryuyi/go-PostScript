# Increment 1999 — Procedure copy length and access atomicity

## Scope
Strengthen Procedure-to-Procedure copy failure coverage for destination capacity and access-check precedence.

## Changes
- Added TestProcedureCopyLengthAndAccessFailureAtomicity to vm/vm_test.go.
- Verified a source longer than the destination fails before any mutation.
- Verified a ReadOnly destination error takes precedence over a NoAccess source error.
- Asserted both failure cases preserve the complete operand stack and destination children.
- Reused the existing VM test file; no production change or additional test file.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result
