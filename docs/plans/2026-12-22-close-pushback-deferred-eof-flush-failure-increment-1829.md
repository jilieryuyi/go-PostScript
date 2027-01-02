# Increment 1829 — Close releases pushback and deferred EOF after output flush failure

## Goal
Cover the combined terminal path where a ReadWrite file has a pushed-back byte and deferred EOF, then its output Flush fails during Close.

## Scope
- Add one regression to the existing `object/object_test.go`.
- Verify Close still attempts the underlying endpoint Close, returns the flush error, marks the File closed, and releases every endpoint and wrapper state.
- Verify repeated Close is a no-op and does not retry endpoint operations.
- No production change or additional test file unless the regression exposes a defect.

## Progress
- [x] Add `TestReadWriteFileCloseReleasesPushbackAndDeferredEOFAfterFlushFailure`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and Lexer/Parser coverage gates.
- [ ] Inspect hosted CI results and repair evidenced failures.

Status: regression implementation committed; execution and CI validation pending.
