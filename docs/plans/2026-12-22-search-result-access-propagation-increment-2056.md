# Increment 2056 — search result access propagation

## Scope
Verify that `search` and `anchorsearch` preserve the source string's access restrictions on every returned prefix, match, and post view.

## Work and acceptance
- [x] ReadOnly source produces ReadOnly prefix/match/post views for search.
- [x] ReadOnly source produces ReadOnly result views for anchorsearch.
- [x] Returned ReadOnly views remain readable and reject byte mutation.
- [x] Source ExecuteOnly and NoAccess continue to fail without consuming operands (existing Increment 2053 regression coverage).
- [x] Failed mutation through returned views leaves backing bytes unchanged.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
The search implementation constructs result slices from the source string. Slice access inheritance is a security-relevant property and should be locked down by direct VM regression tests rather than inferred from object-level behavior.

## Implementation
Added one grouped VM regression test to `vm/vm_test.go` in commit `6983151675b41ccdb2784d23a9145fa6154720bc`. It verifies both search operators preserve ReadOnly access on all returned slices, permit reads, reject writes, and leave the backing string unchanged. Existing Increment 2053 tests cover ExecuteOnly/NoAccess rejection and operand preservation.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
