# Increment 2600 — Assert stale UnreadByte rejection after invalid Discard progress

## Goal
Strengthen the shared Flush invalid-Discard regression so it verifies the observable API behavior of revoked unread eligibility, not only the internal canUnread flag.

## Checklist
- [x] Extend the existing table-driven invalid Discard count test.
- [x] After delivering retained pushback, assert UnreadByte rejects stale host-read history for negative and oversized counts, including joined-error cases.
- [x] Keep the zero-progress-with-host-error case distinct: it made no host progress and retains valid unread eligibility.
- [x] Preserve retry assertions and existing test-file organization.
- [x] No production changes, new fixtures, or new test files.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; GitHub interface has no local Go shell. CI results ignored.

## Status
Regression assertions added; runtime Go verification pending.
