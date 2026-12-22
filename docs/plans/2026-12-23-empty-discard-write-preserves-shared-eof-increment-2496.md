# Increment 2496 — Empty discard-unread writes preserve shared EOF

## Scope
Extend the existing shared ReadWrite EOF lifecycle regression to cover nil and empty non-nil `WriteDiscardingUnread` calls after EOF has been observed.

## Changes
- Extend `TestReadWriteFileClearsSharedEOFAfterSuccessfulWrite` in `object/object_test.go`.
- Verify empty discard-unread writes preserve `eof`, `canUnread`, and the absence of pushback.
- Verify `BytesAvailable` remains exhausted and Read continues to return EOF.
- Verify the last successfully read byte remains eligible for `UnreadByte()`, can be read back, and EOF is observed again before a subsequent successful write starts a new epoch.
- No production changes, new test functions, fixtures, or test files.

## Acceptance
- [x] Reuse the existing shared EOF lifecycle test and fixture.
- [x] Cover nil and empty non-nil discard-unread writes after observed EOF.
- [x] Assert EOF and unread eligibility remain unchanged.
- [x] Assert pushback round-trip restores the final byte without losing EOF.
- [ ] Run the focused regression, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results.

## Status
Regression assertions committed directly to `main`. Go execution remains pending because the connected GitHub repository interface does not provide a local Go command runner.
