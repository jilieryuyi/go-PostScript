# Increment 2051 — nested managed-string copy aliasing

## Scope
Verify composite `copy` into nested managed-string views uses byte-view-relative placement and preserves overlapping-copy and access guarantees.

## Work and acceptance
- [x] Create nested destination views through VM `getinterval`; verify `copy` writes at the nested view's first byte and returns the destination view.
- [x] Verify the original string alias observes the copied bytes and surrounding bytes remain unchanged.
- [x] Verify overlapping source/destination string views use detached snapshot semantics.
- [x] Verify ReadOnly/ExecuteOnly/NoAccess destinations and oversized sources fail without changing operands or original bytes.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not halt later increments.

## Rationale
Nested string scalar and interval writes are covered. Composite `copy` uses a distinct byte snapshot path and needs direct nested-view regression coverage.

## Implementation
Added three grouped regression tests to `vm/vm_test.go` in commits `7112fab94ca347d28607110ec7036beb5a111e49` and `90bc4537c563bbfebf5a6512627eb967054acb93` (the latter corrects the test to use the public `object.NewString` constructor). Coverage includes nested destination views, returned destination identity, backing alias visibility, unchanged surrounding bytes, overlapping snapshot semantics, restricted access modes, and oversized-source failure atomicity. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
