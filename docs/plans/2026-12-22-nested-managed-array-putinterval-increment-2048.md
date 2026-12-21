# Increment 2048 — nested managed-array view putinterval aliasing

## Scope
Verify bulk writes through nested managed-array views update the intended backing interval and preserve failure atomicity.

## Work and acceptance
- [ ] Construct nested destination views through VM `getinterval`; verify `putinterval` writes relative to the innermost view.
- [ ] Verify writes are visible through a full backing-array alias and do not alter elements outside the target interval.
- [ ] Verify negative/end bounds and ReadOnly/ExecuteOnly/NoAccess destinations fail without changing operands or backing storage.
- [ ] Verify overlapping source/destination views use snapshot semantics.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop subsequent increments.

## Rationale
Scalar nested-array writes are covered by Increment 2044. Bulk interval writes need explicit nested-view coverage for relative offsets, overlap handling, and permission failure atomicity.

## Status
Planned on `main`; implementation and validation pending.
