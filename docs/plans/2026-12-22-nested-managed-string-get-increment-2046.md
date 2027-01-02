# Increment 2046 — nested managed-string view get semantics

## Scope
Extend nested interval read coverage from managed arrays to byte strings, ensuring VM `get` resolves indices relative to the innermost string view and respects its access mode.

## Work and acceptance
- [x] Cover nested string views with view-relative byte `get` behavior.
- [x] Verify the operation leaves the source string bytes unchanged.
- [x] Verify negative and end-of-view indices fail without consuming operands.
- [x] Verify ReadOnly views remain readable and ExecuteOnly/NoAccess views reject reads atomically.
- [x] Group tests in `vm/vm_test.go`; no new test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop subsequent increments.

## Rationale
Increment 2045 covered nested managed-array scalar reads. Strings use byte-indexed views and have a separate access implementation, so the corresponding path deserves direct regression coverage.

## Implementation
Added two grouped regression tests in `vm/vm_test.go` in commit `9e4f9a27717643ea08a61d455cc1edb1f0dddf89`. Coverage includes nested byte-string views, unsigned byte result, ReadOnly success, bounds failures, ExecuteOnly/NoAccess rejection, operand-stack preservation, and source-byte immutability. No production code change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
