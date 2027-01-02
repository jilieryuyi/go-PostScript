# Increment 1978 — Array copy destination write-access precedence

## Finding
- Procedure destinations already check writable access before `runtimeArray`.
- `putinterval` also checks an Array payload's write access before reading its contents.
- `copy` lacked the corresponding early Array destination check. For an ExecuteOnly Array destination, `runtimeArray` attempted a readable snapshot first and returned a read-access error instead of the destination write-access error.

## Changes
- Check non-ReadWrite access on an Array payload before calling `runtimeArray(top)` in `operatorCopy`.
- Add a grouped regression in `TestProcedureArrayMutationAndCopyOperators` using an ExecuteOnly destination; assert the error is `not writable` and the operand stack is unchanged.

## Progress
- [x] Audit Array and Procedure destination access ordering in copy/putinterval.
- [x] Fix Array copy destination permission precedence.
- [x] Add execute-only Array destination regression and stack atomicity assertion.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Source-level change and test committed; no local Go runtime execution was available.
- CI runs #5416–#5420 were queued at last inspection; queued is not passing.
