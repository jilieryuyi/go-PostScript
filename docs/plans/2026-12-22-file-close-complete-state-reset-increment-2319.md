# Increment 2319 — File.Close complete EOF and pushback state reset

## Goal
Close the remaining assertion gap in the shared partial-Flush plus endpoint-Close failure regression.

## Scope
- Extend the existing `TestFileCloseJoinsSharedPartialFlushAndEndpointCloseErrors` in `object/object_test.go`.
- Seed all terminal input bookkeeping fields before Close, including pending-data EOF, observed EOF ownership, flush EOF, and pending-byte coalescing.
- Assert Close clears every field even when both endpoint operations fail.
- Do not add test files or redundant test functions; production changes only if a regression exposes a defect.

## Results
- [x] Extended the existing shared partial-Flush plus endpoint-Close error test.
- [x] Seeded and asserted reset of pendingDataEOF, observedDataEOF, dataEOFOrigin, flushEOF, coalescePending, pendingByte, hasPending, canUnread, lastReadByte, and literalizeNextToken.
- [x] Asserted endpoint references are released and retained the dual error, partial publication, no-drain, call-count, and idempotence checks.
- [x] No production change or new test file was needed.
- [ ] Local Go validation pending; ignore CI results.