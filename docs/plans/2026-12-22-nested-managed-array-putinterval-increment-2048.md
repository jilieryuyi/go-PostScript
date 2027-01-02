# Increment 2048 — nested managed-array view putinterval aliasing

## Scope
Verify bulk writes through nested managed-array views update the intended backing interval and preserve failure atomicity.

## Work and acceptance
- [x] Construct nested destination views through VM `getinterval`; verify `putinterval` writes relative to the innermost view.
- [x] Verify writes are visible through a full backing-array alias and do not alter elements outside the target interval.
- [x] Verify negative/end bounds and ReadOnly/ExecuteOnly/NoAccess destinations fail without changing operands or backing storage.
- [x] Verify overlapping source/destination views use snapshot semantics.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop subsequent increments.

## Rationale
Scalar nested-array writes are covered by Increment 2044. Bulk interval writes need explicit nested-view coverage for relative offsets, overlap handling, and permission failure atomicity.

## Implementation
Added three grouped regression tests to `vm/vm_test.go` in commit `9d090406c080127b143e95129a4bb1f355f42816`. They cover VM-created nested destination views and relative offsets, backing-alias visibility and untouched surrounding elements, overlapping source/destination snapshot semantics, and atomic failure for bounds and all non-writable access modes. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
