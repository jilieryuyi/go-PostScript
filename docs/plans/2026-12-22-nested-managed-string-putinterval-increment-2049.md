# Increment 2049 — nested managed-string view putinterval aliasing

## Scope
Verify bulk byte writes through nested managed-string interval views, including overlap and access-mode failure atomicity.

## Work and acceptance
- [x] Create nested destination string views through VM `getinterval`; verify `putinterval` uses the innermost view-relative byte offset.
- [x] Verify writes are visible through the original string and bytes outside the destination interval remain unchanged.
- [x] Verify overlapping source/destination views use snapshot-safe byte copying.
- [x] Verify negative/end bounds and ReadOnly/ExecuteOnly/NoAccess destinations fail without consuming operands or changing source bytes.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; continue development while CI is queued.

## Rationale
Scalar nested-string writes are covered by Increment 2047. Bulk byte writes use a separate range path and need explicit nested-view, overlap, and permission regression coverage.

## Implementation
Added three grouped regression tests to `vm/vm_test.go` in commit `8e7a3e2a5a4389dec142bf2d2f10bb6f85d3a91d`. They cover VM-created nested destination string views, relative byte offsets, source alias visibility, unchanged surrounding bytes, overlapping snapshot semantics, and atomic failures for bounds and all restricted access modes. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
