# Increment 1976 — Procedure write-access precedence in bulk operators

## Findings
- `astore` called `runtimeArray` before checking procedure write permission. For execute-only/no-access procedures this reported a read-access failure even though the object is only a destination.
- Array/procedure `copy` likewise decoded the destination through `runtimeArray` before checking procedure write permission, producing the wrong access path and making validation order inconsistent with `put`/`putinterval`.

## Changes
- Check procedure writability before reading destination contents in `astore` and array/procedure `copy`.
- Keep source readability checks intact.
- Add execute-only destination regressions to the existing `TestProcedureArrayMutationAndCopyOperators` in `vm/vm_test.go`; verify errors, stack preservation, and unchanged destination contents.

## Progress
- [x] Audit procedure destination permission ordering in bulk write operators.
- [x] Move `astore` write permission validation before `runtimeArray`.
- [x] Move `copy` destination write permission validation before `runtimeArray`.
- [x] Add grouped execute-only destination regressions without a new test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Local Go execution is not available through the connected GitHub repository interface; no local pass is claimed.
- Hosted CI is still queued for recent commits; queued is not passing.
