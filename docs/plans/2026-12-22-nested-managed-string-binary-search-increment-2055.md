# Increment 2055 — binary-safe nested managed-string search

## Scope
Verify `search` and `anchorsearch` operate on raw PostScript string bytes, including NUL and high-bit bytes, within nested views.

## Work and acceptance
- [x] Search locates a binary pattern containing NUL and 0xFF within a nested string view.
- [x] Returned post/match/prefix views preserve exact bytes and remain aliases of the original backing storage.
- [x] Anchorsearch matches a binary pattern at the nested view's first byte.
- [x] Bytes before and after the nested view are excluded from matching and returned views.
- [x] Group tests in `vm/vm_test.go`; no test file added.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
PostScript strings are byte sequences, not Unicode text. Binary fixtures ensure nested-view search does not accidentally depend on UTF-8 decoding or text normalization.

## Implementation
Added one table-driven regression test to `vm/vm_test.go` in commit `4ea872541d138b2699e2a1552877dda7ea33082d`. It exercises NUL/high-bit byte patterns in search and anchorsearch, exact byte-preserving result views, and backing alias visibility. No production change was needed.

## Status
Test authoring complete; runtime validation and hosted CI acceptance pending. No test pass is claimed.
