# Increment 2778 — VM nested-array copy access audit

## Goal

Audit array `copy` over nested managed Array views. Confirm source readability, destination writability/capacity, overlap snapshot behavior, destination reference preservation, and separation between ordinary view-local permissions and Procedure identity-backed permissions.

## Audit findings

- The array branch of `operatorCopy` checks managed destination write access before calling `runtimeArray` to read destination/source elements.
- `runtimeArray` enforces source readability for managed arrays through `Array.Values` and for Procedures through `requireProcedureReadable`.
- Destination capacity is validated before mutation. Managed destinations are updated through `Array.PutRange`, which copies the already-materialized source snapshot and therefore handles overlapping views safely.
- Successful copy consumes source and destination operands and returns the original destination object; failures leave operands and backing storage unchanged.
- Procedure destinations use `requireProcedureWritable` and the shared Identity access domain, distinct from ordinary Array view-local access state.
- Existing `vm/vm_test.go` coverage is sufficient:
  - `TestArrayCopyOverlapAndAccessAtomicity`
  - `TestArrayCopyPermissionMatrix`
  - `TestArrayCopyViewAccessAndCompositeBoundaries`
  - `TestCompositeCopyUsesSnapshotForOverlappingArrayAndStringViews`
  - `TestCompositeCopyOverlappingViewsRespectDestinationAccess`
  - `TestManagedArrayNestedViewCopyUsesViewAndPreservesBackingAliases`
  - `TestManagedArrayNestedViewCopyOverlapUsesSnapshot`
  - `TestManagedArrayNestedViewCopyFailuresPreserveOperandsAndAccessSnapshots`
  - `TestNestedProcedureArrayViewCopyOverlap` and related cross-kind Procedure tests.
- No concrete implementation or regression-coverage defect was found.

## Changes and validation

- [x] Inspect implementation and validation order.
- [x] Inventory existing array-copy and nested-view copy tests in `vm/vm_test.go`.
- [x] Cross-check source/destination access failures, overlap, bounds, and operand/backing atomicity.
- [x] Confirm nested view offsets/lengths and destination reference preservation.
- [x] Distinguish ordinary view-local access from Procedure shared Identity access.
- [x] No redundant tests or production changes added; no new test file.
- [x] User reported full `go test ./... -count=1 -v -timeout 300s` passed; no rerun performed. CI results ignored.

## Status

Completed; 100%. Audit-only increment; no source/test commit required.
