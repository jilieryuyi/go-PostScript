# Increment 1758 — Public API behavior after Close

## Goal
Make the terminal lifecycle contract explicit across the exported File API.

## Audit
- Access preserves the configured access mode.
- CanRead and CanWrite report false after Close.
- IsClosed reports true.
- Read, BytesAvailable, UnreadByte, Write, and Flush return closed-file errors without accessing released endpoints.
- Close remains idempotent.

## Regression coverage
A consolidated test exercises all of the above, verifies the underlying stream is unchanged, and checks the underlying closer runs exactly once. Tests remain in object/object_test.go.

## Status
- [x] Audit complete.
- [x] Regression test committed to main.
- [x] Plan, status, and log updated.
- [ ] Local and hosted validation pending.
