# Increment 2050 — nested managed-array copy aliasing

## Scope
Verify composite `copy` into nested managed-array views uses the view as its destination, preserving aliases and access guarantees.

## Work and acceptance
- [x] Create nested destination views through VM `getinterval`; verify `copy` writes from view index zero and returns the destination view.
- [x] Verify the backing-array alias observes the copied prefix while surrounding elements remain unchanged.
- [x] Verify overlapping source/destination views use snapshot semantics.
- [x] Verify ReadOnly/ExecuteOnly/NoAccess destinations and oversized sources fail without changing operands or backing storage.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures without halting later increments.

## Rationale
Nested array scalar and interval writes are covered. Composite `copy` has a separate destination-resolution and permission path and must preserve nested view semantics too.

## Implementation
Added three grouped regression tests to `vm/vm_test.go` in commit `96fbd8c42e356259a357c5ba05e682629080f9cc`. Coverage includes nested VM-created destination views, returned destination identity, backing alias visibility, untouched surrounding elements, overlapping snapshot semantics, restricted access modes, and oversized-source failure atomicity. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
