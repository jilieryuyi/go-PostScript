# Increment 2033 — Search substring access isolation

## Scope
Verify that strings returned by `search` are shared-storage views with independent access attributes.

## Regression
- Extend the existing search view test in `vm/vm_test.go` (or add a closely related test in the same file).
- Restrict one returned view to ReadOnly and verify its writes fail while source and sibling view remain ReadWrite.
- Restrict a different returned view to ExecuteOnly and verify ordinary reads fail while source and other view remain readable.
- Verify a writable sibling can still mutate shared bytes and that the source observes the mutation.
- Verify access restrictions do not propagate between String views.
- No new test file; production changes only if a defect is exposed.

## Acceptance
- [x] ReadOnly and ExecuteOnly restrictions remain local to the selected view.
- [x] Sibling/source access remains unchanged.
- [x] Shared backing-byte mutations remain visible through an unrestricted sibling.
- [x] Added `TestSearchStringViewAccessRestrictionsAreIndependent` to existing `vm/vm_test.go`; no new test file or production change.
- [x] Regression authored in gofmt-compatible style.
- [ ] Runtime tests and hosted CI terminal result recorded.

## Status
Regression implementation committed on `main` (`2adce6d`). Runtime validation unavailable through GitHub editing workflow; no test pass is claimed.
