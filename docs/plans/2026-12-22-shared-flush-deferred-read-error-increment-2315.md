# Increment 2315 — Shared Flush deferred non-EOF read-error recovery

## Scope
Verify that a deferred non-EOF reader error remains observable in the correct order when a shared writer Flush publishes additional readable bytes.

## Audit
- Shared writer Flush publishes staged bytes before input draining.
- Input Flush must return a pending non-EOF read error without probing past it.
- A pending pushback byte remains queued, while its one-byte Unread eligibility is revoked during the blocked Flush.
- The caller must receive the pushback byte, then the original deferred error; only a subsequent Flush may drain newly published bytes.

## Changes
- [x] Add the combined regression to the existing shared endpoint state-transition test group in `object/object_test.go`.
- [x] Assert published bytes are not consumed while the deferred error is pending.
- [x] Assert pushback is returned before the original error.
- [x] Assert retry after error delivery drains published data and records stable EOF.
- [x] No new test file and no production change.
- [ ] Run focused shared endpoint tests, `go test ./object -count=1`, and `go test ./... -count=1 -v -timeout 10s`.
- [x] Ignore CI results per project instruction.

## Validation
- Regression committed; local Go test execution remains pending.
