# Increment 1628 — Read errors and UnreadByte eligibility

## Goal
Ensure File.UnreadByte only replays a byte from the most recent successful non-empty read, and cannot cross an intervening empty/error read.

## Changes
- Clear canUnread when a deferred error is returned.
- Clear canUnread when a non-empty Read returns zero bytes, whether EOF, another error, or (0, nil).
- Keep zero-length Read a no-op so it preserves the prior successful read's eligibility.

## Tests
- Deferred non-EOF error invalidates unread eligibility.
- Empty non-EOF read invalidates unread eligibility.
- Zero-length read preserves unread eligibility.
- Tests are grouped in object/object_test.go.

## Checklist
- [x] Implementation and regression tests.
- [x] Development plan, status, and log updated.
- [ ] Focused tests, formatting, race, full CI and coverage acceptance.
