# Increment 2058 — nested getinterval invalid-bound atomicity

## Scope
Lock down matching invalid-range behavior for nested managed-array and managed-string views.

## Work and acceptance
- [ ] Negative start is rejected for nested array and string intervals without consuming operands.
- [ ] Negative count is rejected for both composite types without consuming operands.
- [ ] Start/count extending beyond the nested view is rejected without exposing or modifying adjacent backing data.
- [ ] Exact end-boundary interval remains accepted for both composite types.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Nested views must validate offsets against their visible length rather than the backing allocation. Paired array/string tests ensure identical boundary and stack-atomicity behavior.

## Status
Planned on `main`; implementation and validation pending.
