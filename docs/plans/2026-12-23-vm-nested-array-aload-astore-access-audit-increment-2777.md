# Increment 2777 — VM nested-array aload/astore access audit

## Goal

Audit `aload` and `astore` over nested managed Array views. Confirm readable/writable access checks, view-relative element ordering, stack-capacity preflight, target-reference preservation, and failure atomicity.

## Audit findings

- `operatorAload` obtains a readable snapshot via `runtimeArray`, checks remaining operand-stack capacity before popping the array, then pushes elements in view order followed by the original array object.
- `operatorAstore` checks managed-array writability before obtaining the runtime view and before inspecting/consuming values. It snapshots the replacement operands, writes through `Array.PutRange`, then replaces the consumed operands with the original array reference.
- Both operations operate on the supplied nested view, not the root backing array.
- Ordinary nested views keep independent access snapshots; Procedure-backed views retain shared Identity permissions.
- Existing `vm/vm_test.go` coverage is sufficient:
  - `TestManagedArrayNestedViewAloadReturnsViewAndReadsRelativeElements`
  - `TestManagedArrayNestedViewAstoreWritesOnlyViewAndReturnsView`
  - `TestManagedArrayNestedViewAloadAstoreFailuresPreserveOperandsAndAccessSnapshots`
  - `TestManagedArrayNestedViewAloadOverflowAndAstoreUnderflowAreAtomic`
  - `TestProcedureIntervalViewAloadAstorePermissionsAndAtomicity`
  - `TestProcedureAloadAstoreAccessAndStackAtomicity`
  - `TestCvlitProcedureNestedViewsAloadAstoreAliasesAndAtomicity`
- No concrete implementation or regression-coverage defect was found.

## Changes and validation

- [x] Inspect aload/astore implementation and helper validation order.
- [x] Inventory existing nested-view tests and identify coverage for success, restricted access, overflow, underflow, and backing preservation.
- [x] Confirm access checks and stack preflight precede mutation.
- [x] Confirm the original nested view reference is returned and only its visible range is modified.
- [x] Distinguish ordinary view-local snapshots from Procedure shared Identity access.
- [x] No redundant tests or production changes added; no new test file.
- [x] User reported full `go test ./... -count=1 -v -timeout 300s` passed; no rerun performed. CI results ignored.

## Status

Completed; 100%. Audit-only increment; no source/test commit required.
