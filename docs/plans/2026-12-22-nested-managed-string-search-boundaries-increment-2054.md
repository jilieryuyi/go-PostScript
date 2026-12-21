# Increment 2054 — nested managed-string search boundary cases

## Scope
Cover empty patterns, empty nested source views, and matches at the final visible byte for `search` and `anchorsearch`.

## Work and acceptance
- [ ] Empty seek pattern matches at the beginning of a nested source view and returns correctly bounded empty prefix/match plus the complete post view.
- [ ] A one-byte pattern at the final byte of a nested source view returns empty post and the correct prefix/match views.
- [ ] Empty nested source with empty seek follows the operator's zero-length match behavior without exposing adjacent backing bytes.
- [ ] Verify backing aliases and stack result order for each boundary case.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Increment 2053 covers ordinary and anchored matches. Empty and final-byte boundaries exercise zero-length slicing and ensure nested source boundaries are respected.

## Status
Planned on `main`; implementation and validation pending.
