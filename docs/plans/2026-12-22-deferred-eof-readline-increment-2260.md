# Increment 2260 — Deferred EOF and readline retry

## Reported cases
- `readline` retry after EOF unexpectedly succeeds for an unterminated final line and empty input.
- `bytesavailable` after file `token` returns -1 even though the data-bearing EOF is still deferred; expected known availability is zero.

## Root causes and changes
1. `BytesAvailable` conflated `pendingDataEOF` (EOF returned together with the last data bytes and not yet observed by the caller) with Flush-generated EOF (already terminal). The Flush-only branch now excludes `pendingDataEOF`, allowing the reader's `Len`/`Buffered` result to be reported.
2. `operatorReadLine` accepted closed readable files as valid operands. Removed that exception so a retry after EOF closure fails during validation and leaves operands unchanged.

## Status
- [x] Source fixes committed directly to `main`.
- [x] Existing VM tests cover the reported cases; no new test file.
- [ ] Focused object/VM tests and full suite.
- Full suite must be retried with sufficient temp/cache disk space; CI results ignored.
