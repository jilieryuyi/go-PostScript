# Increment 2047 — nested managed-string view put semantics

## Scope
Cover scalar `put` through nested byte-string interval views, complementing Increment 2046's nested string `get` coverage.

## Work and acceptance
- [ ] Create nested string views through VM `getinterval`; verify view-relative `put` updates only the corresponding source byte.
- [ ] Verify negative and end-of-view indices fail atomically.
- [ ] Verify ReadOnly, ExecuteOnly, and NoAccess views reject writes without changing operands or source bytes.
- [ ] Group coverage in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures without halting later increments.

## Rationale
Nested string slices share byte storage but maintain their own access attributes. Scalar writes therefore need explicit alias and permission regression coverage.

## Status
Planned on `main`; implementation and validation pending.
