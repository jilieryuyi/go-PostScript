# Increment 2055 — binary-safe nested managed-string search

## Scope
Verify `search` and `anchorsearch` operate on raw PostScript string bytes, including NUL and high-bit bytes, within nested views.

## Work and acceptance
- [ ] Search locates a binary pattern containing NUL and 0xFF within a nested string view.
- [ ] Returned post/match/prefix views preserve exact bytes and remain aliases of the original backing storage.
- [ ] Anchorsearch matches the same binary pattern at the nested view's first byte.
- [ ] Bytes before and after the nested view are excluded from matching and returned views.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
PostScript strings are byte sequences, not Unicode text. Binary fixtures ensure nested-view search does not accidentally depend on UTF-8 decoding or text normalization.

## Status
Planned on `main`; implementation and validation pending.
