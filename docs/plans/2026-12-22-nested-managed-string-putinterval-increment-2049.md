# Increment 2049 — nested managed-string view putinterval aliasing

## Scope
Verify bulk byte writes through nested managed-string interval views, including overlap and access-mode failure atomicity.

## Work and acceptance
- [ ] Create nested destination string views through VM `getinterval`; verify `putinterval` uses the innermost view-relative byte offset.
- [ ] Verify writes are visible through the original string and bytes outside the destination interval remain unchanged.
- [ ] Verify overlapping source/destination views use snapshot-safe byte copying.
- [ ] Verify negative/end bounds and ReadOnly/ExecuteOnly/NoAccess destinations fail without consuming operands or changing source bytes.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; continue development while CI is queued.

## Rationale
Scalar nested-string writes are covered by Increment 2047. Bulk byte writes use a separate range path and need explicit nested-view, overlap, and permission regression coverage.

## Status
Planned on `main`; implementation and validation pending.
