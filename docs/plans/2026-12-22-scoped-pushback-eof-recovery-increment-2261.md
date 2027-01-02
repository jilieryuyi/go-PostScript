# Increment 2261 — Scoped pushback coalescing and EOF guards

## Reported regressions
- `readline` retry after EOF still succeeded for empty input.
- `bytesavailable` after token still returned -1 while data-bearing EOF should remain deferred.
- Ordinary shared ReadWrite unread/write/read interleaving returned the pushed-back byte together with later bytes, but must return it alone.

## Changes
1. Added `File.coalescePending`, set only when a positive shared Write or writer Flush reopens an EOF-exhausted epoch while a pushback byte is queued. The next wide Read can coalesce that byte with newly published bytes. Ordinary writes before EOF preserve standalone pushback ordering.
2. Kept `pendingDataEOF` out of generic EOF-exhausted classification in `BytesAvailable`, including transitional states where `pendingErr` is temporarily absent.
3. Added an explicit closed-file rejection in `operatorReadLine` before checking read capability.

## Verification plan
- Run existing object regressions for failed Flush publication, deferred EOF writes, partial write error recovery, and ordinary shared endpoint interleaving.
- Run existing VM regressions for readline retry and token → bytesavailable → read.
- Run `go test ./... -count=1 -v -timeout 10s` after local temp/cache storage is available. CI results ignored.

## Status
- [x] Source changes committed directly to `main`.
- [x] Development plan, status, and log updated.
- [ ] Runtime test verification pending.
