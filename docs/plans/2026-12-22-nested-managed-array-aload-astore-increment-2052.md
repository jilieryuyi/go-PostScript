# Increment 2052 — nested managed-array aload/astore semantics

## Scope
Verify stack expansion and bulk assignment through nested managed-array views, including aliasing, return identity, permissions, and stack atomicity.

## Work and acceptance
- [x] VM-created nested views are read by `aload` in view order and return the exact view object; ReadOnly views remain readable.
- [x] `astore` fills only the nested view from stack values in PostScript order and returns the exact destination view.
- [x] Full backing aliases observe the write and elements outside the nested view remain unchanged.
- [x] ReadOnly permits aload; ExecuteOnly/NoAccess reject aload without stack changes.
- [x] ReadOnly/ExecuteOnly/NoAccess reject astore without stack or backing mutation.
- [x] Stack underflow/overflow paths preserve existing operands and backing values.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Existing tests cover root managed arrays. Nested slices introduce an additional view boundary for both stack expansion and bulk writes, so test the view-level contract explicitly.

## Implementation
Added four grouped regression tests to `vm/vm_test.go` in commits `77e0ab90c21a6d08d3f6dea3bc88d6d22c6de7de` and `9c389a4d40d59efbada88a7df1793d60da53be6e`. Coverage includes nested view-relative aload order, returned view identity, ReadOnly readability, astore view-only writes and alias visibility, all restricted write/read modes, and stack overflow/underflow atomicity. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
