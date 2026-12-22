# Increment 2340 — Close clears terminal input metadata

## Goal
Strengthen the existing Close cleanup regression so every terminal-input ownership/recovery marker is verified after Close, not only the buffered byte and deferred error.

## Scope
- Reuse TestFileCloseReleasesSharedPushbackAndDeferredEOF in object/object_test.go.
- Exercise data-bearing EOF, operator ownership, pushback, and readline recovery before Close.
- Assert Close clears pending/deferred EOF, observed EOF, origin, flush EOF, coalescing, and recovery state.
- No production change unless the strengthened regression exposes a real defect.

## Acceptance
- [x] Inspect Close cleanup assignments and existing cleanup tests.
- [ ] Strengthen the existing grouped Close cleanup test without creating a new test file.
- [ ] Verify the test statically and inspect the resulting diff.
- [ ] Run focused test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally when a Go shell is available; CI ignored.

## Initial audit
- [x] Close resets eof, pendingErr, pendingDataEOF, observedDataEOF, dataEOFOrigin, flushEOF, pendingByte, hasPending, coalescePending, literalizeNextToken, lastReadByte, and canUnread.
- [x] Existing TestFileCloseReleasesSharedPushbackAndDeferredEOF verifies only a subset of these fields.
- Status: regression gap identified; implementation pending.
