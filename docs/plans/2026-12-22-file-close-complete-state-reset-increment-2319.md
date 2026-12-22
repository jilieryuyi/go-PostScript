# Increment 2319 — File.Close complete EOF and pushback state reset

## Goal
Close the remaining assertion gap in the shared partial-Flush plus endpoint-Close failure regression.

## Scope
- Extend the existing `TestFileCloseJoinsSharedPartialFlushAndEndpointCloseErrors` in `object/object_test.go`.
- Seed all terminal input bookkeeping fields before Close, including pending-data EOF, observed EOF ownership, flush EOF, and pending-byte coalescing.
- Assert Close clears every field even when both endpoint operations fail.
- Do not add test files or redundant test functions; production changes only if a regression exposes a defect.

## Acceptance
- [ ] Assert all EOF ownership and coalescing fields reset.
- [ ] Keep both error causes, partial publication, endpoint call counts, no-drain, and idempotence checks.
- [ ] Update plan/status/archive.
- [ ] Local Go validation pending; ignore CI results.