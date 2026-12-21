# Increment 2051 — nested managed-string copy aliasing

## Scope
Verify composite `copy` into nested managed-string views uses byte-view-relative placement and preserves overlapping-copy and access guarantees.

## Work and acceptance
- [ ] Create nested destination views through VM `getinterval`; verify `copy` writes at the nested view's first byte and returns the destination view.
- [ ] Verify the original string alias observes the copied bytes and surrounding bytes remain unchanged.
- [ ] Verify overlapping source/destination string views use detached snapshot semantics.
- [ ] Verify ReadOnly/ExecuteOnly/NoAccess destinations and oversized sources fail without changing operands or original bytes.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not halt later increments.

## Rationale
Nested string scalar and interval writes are covered. Composite `copy` uses a distinct byte snapshot path and needs direct nested-view regression coverage.

## Status
Planned on `main`; implementation and validation pending.
