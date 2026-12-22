# Increment 2314 — Preserve shared pushback across interrupted Flush

## Scope
Cover the interaction between shared-endpoint output publication, deferred data EOF, pushback, and an input-drain `io.ErrNoProgress` interruption.

## Audit
- A shared writer Flush sets `coalescePending` when a pushed-back byte is associated with a previously observed EOF.
- It then invalidates the old EOF state so newly published bytes can be read.
- Input draining may fail with `io.ErrNoProgress`; this failure must not discard the pending byte or its unread eligibility.
- Existing shared Flush tests covered no-progress retry and deferred-EOF pushback separately, but not their combined transition.

## Changes
- [x] Add a regression to the existing shared Flush test group in `object/object_test.go`.
- [x] Verify pushback and coalesced-EOF metadata survive the first interrupted Flush.
- [x] Verify retry completes Flush, clears pushback according to flush semantics, and leaves stable EOF with the file open.
- [x] No new test file and no production change.
- [ ] Run focused tests, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Regression committed; local Go test execution remains pending.
