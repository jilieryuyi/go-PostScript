# Increment 2052 — nested managed-array aload/astore semantics

## Scope
Verify stack expansion and bulk assignment through nested managed-array views, including aliasing, return identity, permissions, and stack atomicity.

## Work and acceptance
- [ ] VM-created nested views are read by `aload` in view order and return the exact view object.
- [ ] `astore` fills only the nested view from stack values in PostScript order and returns the exact destination view.
- [ ] Full backing aliases observe the write and elements outside the nested view remain unchanged.
- [ ] ReadOnly permits aload; ExecuteOnly/NoAccess reject aload without stack changes.
- [ ] ReadOnly/ExecuteOnly/NoAccess reject astore without stack or backing mutation.
- [ ] Stack underflow/overflow paths preserve existing operands and backing values.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Existing tests cover root managed arrays. Nested slices introduce an additional view boundary for both stack expansion and bulk writes, so test the view-level contract explicitly.

## Status
Planned on `main`; implementation and validation pending.
