# Increment 2326 — WriteDiscardingUnread commit-boundary semantics

## Goal
Lock down the shared ReadWrite File contract for `WriteDiscardingUnread`: queued pushback must survive writes that commit no bytes or return an invalid count, and must be discarded once at least one output byte is committed.

## Scope
- Reuse `sharedWriteCountStream` and the existing `object/object_test.go` test group.
- Cover zero-byte writes with and without a writer error, partial writes with and without a writer error, full writes, and invalid counts combined with a writer error.
- Verify exact error identity / `io.ErrShortWrite` behavior, pushback retention or removal, output byte ordering, and stable EOF.
- No production change unless the regression exposes a deterministic contract violation.

## Acceptance
- [x] Test cases are grouped in the existing Object test file; no new test source file.
- [x] Zero committed bytes preserve the queued pushback byte.
- [x] Positive committed bytes discard the queued pushback byte, including partial writes that return an error or `io.ErrShortWrite`.
- [x] Invalid writer counts preserve pushback and retain the writer error through `errors.Is`.
- [ ] Run the focused test and `go test ./object -count=1`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; ignore hosted CI results.

## Status
Regression implementation committed to `main`. Static review complete. Local Go execution is pending; do not report runtime tests as passing.

## Implementation
- Test commits: 3411dc35516f07f6545f00514646764ad4d2d3df (initial regression) and 5fee8c3c9f528046f2e1c08acf073d0fa7770f43 (invalid-count expectation correction).
