# Increment 2043 — managed array view aload/astore behavior

## Scope
Cover `aload` and `astore` when the operand is a managed array interval view returned by `getinterval`.

## Work and acceptance
- [x] Verify `aload` reads a ReadOnly interval view, preserves the exact view reference on top, and leaves backing storage unchanged.
- [x] Verify `aload` rejects ExecuteOnly and NoAccess views without consuming operands or mutating storage.
- [x] Verify `aload` stack overflow is atomic for an interval view.
- [x] Verify `astore` writes through a writable interval view into the parent array, preserving elements outside the interval and returning the same view.
- [x] Verify `astore` rejects ReadOnly, ExecuteOnly, and NoAccess views atomically.
- [x] Group coverage in `vm/vm_test.go`; no extra test file or production change.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for final source SHA.

## Findings
The managed array interval view correctly aliases its backing array for reads and writes, while its access restrictions govern `aload` and `astore`. The new tests specifically protect the parent elements outside the view and operand-stack atomicity. No production code change was required.

## Status
Regression tests committed directly to `main` in `888314e3e4d2ef028862c8a0d1fb465e536e490d`. Runtime validation has not been executed in this workflow; no test pass is claimed.
