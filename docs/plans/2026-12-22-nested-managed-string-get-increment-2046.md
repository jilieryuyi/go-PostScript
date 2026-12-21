# Increment 2046 — nested managed-string view get semantics

## Scope
Extend nested interval read coverage from managed arrays to byte strings, ensuring VM `get` resolves indices relative to the innermost string view and respects its access mode.

## Work and acceptance
- [ ] Create nested string views through VM `getinterval`; verify a view-relative `get` returns the expected unsigned byte value.
- [ ] Verify the operation leaves the source string bytes unchanged.
- [ ] Verify negative and end-of-view indices fail without consuming operands.
- [ ] Verify ReadOnly views remain readable and ExecuteOnly/NoAccess views reject reads atomically.
- [ ] Group tests in `vm/vm_test.go`; do not add a new test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop subsequent increments.

## Rationale
Increment 2045 covered nested managed-array scalar reads. Strings use byte-indexed views and have a separate access implementation, so the corresponding path deserves direct regression coverage.

## Status
Planned on `main`; implementation and validation pending.
