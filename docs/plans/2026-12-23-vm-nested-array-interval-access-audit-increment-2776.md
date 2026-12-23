# Increment 2776 — VM nested ordinary-array interval access audit

## Goal

Audit VM `getinterval` and `putinterval` behavior over nested ordinary Array views. Confirm permission checks, view-relative offsets, overlap handling, and failure atomicity remain consistent without conflating ordinary view-local access state with Procedure identity-backed shared access.

## Audit findings

- `vm/operator.go:operatorGetInterval` obtains a readable runtime array snapshot through `runtimeArray`, validates the requested range with `checkedInterval`, and creates a managed Array slice through `Array.Slice`. Operands are removed only after all validation and view creation succeed.
- `runtimeArray` uses `Array.Values` for managed arrays, enforcing read permission; Procedure sources pass `requireProcedureReadable`.
- `operatorPutInterval` checks managed destination write permission before source reads/range validation, then validates source readability and destination bounds before mutation.
- Managed array writes use `Array.PutRange`, which validates write permission and bounds and copies the source snapshot, preserving overlap correctness.
- Procedure destinations retain their separate shared-Identity write check; procedure sources retain the shared-Identity read check.
- Existing `vm/vm_test.go` coverage is sufficient:
  - `TestArrayGetIntervalAccessModesAndViewRestrictionsAreAtomic`
  - `TestManagedCompositeNestedGetIntervalPreservesReadonlyAccess`
  - `TestManagedCompositeNestedGetIntervalRestrictedParentIsAtomic`
  - `TestManagedCompositeNestedGetIntervalBoundsAreRelativeAndAtomic`
  - `TestArrayIntervalNestedViewsAndPutIntervalAccessAtomicity`
  - `TestManagedArrayNestedIntervalPutIntervalUsesViewRelativeOffset`
  - `TestManagedArrayNestedIntervalPutIntervalOverlapUsesSnapshot`
  - `TestManagedArrayNestedIntervalPutIntervalFailuresPreserveOperandsAndAccessSnapshots`
  - Existing Procedure interval permission/identity tests.
- No concrete implementation or coverage defect was found.

## Changes and validation

- [x] Inspect operator implementations and helper validation order.
- [x] Inventory matching tests in existing `vm/vm_test.go`.
- [x] Cross-check nested views, restricted source/destination, overlap, empty/bounds behavior, and failure atomicity.
- [x] Confirm access checks precede mutations and operand removal occurs only after successful operations.
- [x] Confirm ordinary view-local access remains distinct from Procedure shared Identity access.
- [x] No redundant tests or production changes added; no new test file.
- [x] User reported full `go test ./... -count=1 -v -timeout 300s` passed; no rerun performed. CI results ignored.

## Status

Completed; 100%. Audit-only increment; no source/test commit required.
