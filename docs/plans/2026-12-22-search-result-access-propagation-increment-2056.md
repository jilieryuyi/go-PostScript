# Increment 2056 — search result access propagation

## Scope
Verify that `search` and `anchorsearch` preserve the source string's access restrictions on every returned prefix, match, and post view.

## Work and acceptance
- [ ] ReadOnly source produces ReadOnly prefix/match/post views for search.
- [ ] ReadOnly source produces ReadOnly result views for anchorsearch.
- [ ] Returned ReadOnly views remain readable and reject byte mutation.
- [ ] Source ExecuteOnly and NoAccess continue to fail without consuming operands.
- [ ] Failed mutation through any returned view leaves backing bytes unchanged.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
The search implementation constructs result slices from the source string. Slice access inheritance is a security-relevant property and should be locked down by direct VM regression tests rather than inferred from object-level behavior.

## Status
Planned on `main`; implementation and validation pending.
