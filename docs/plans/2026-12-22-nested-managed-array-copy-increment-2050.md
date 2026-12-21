# Increment 2050 — nested managed-array copy aliasing

## Scope
Verify composite `copy` into nested managed-array views uses the view as its destination, preserving aliases and access guarantees.

## Work and acceptance
- [ ] Create nested destination views through VM `getinterval`; verify `copy` writes from view index zero and returns the destination view.
- [ ] Verify the backing-array alias observes the copied prefix while surrounding elements remain unchanged.
- [ ] Verify overlapping source/destination views use snapshot semantics.
- [ ] Verify ReadOnly/ExecuteOnly/NoAccess destinations and oversized sources fail without changing operands or backing storage.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures without halting later increments.

## Rationale
Nested array scalar and interval writes are covered. Composite `copy` has a separate destination-resolution and permission path and must preserve nested view semantics too.

## Status
Planned on `main`; implementation and validation pending.
