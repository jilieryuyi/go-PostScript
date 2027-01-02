# Increment 2602 — Later invalid Discard revokes fresh unread history

## Goal
Verify a later shared Flush invalid-Discard failure invalidates a newly established UnreadByte history, while preserving the wrapper pushback byte and leaving unread host bytes available.

## Checklist
- [x] Extend the existing shared Flush test fixture with a targeted later-Discard-call invalid-count trigger.
- [x] Add a focused regression in object/object_test.go: recover from an initial invalid Discard, establish and exercise fresh UnreadByte history, then trigger another invalid Discard.
- [x] Assert the second invalid Discard preserves the queued pushback byte, revokes the fresh unread history, and does not consume the still-readable host byte.
- [x] Verify the pushback byte is delivered once, stale UnreadByte is rejected, and the following host byte remains readable.
- [x] Keep coverage in the existing object test file; no production changes or new test files.
- [ ] Run focused Object tests and `go test ./... -count=1 -v -timeout 10s` locally; GitHub interface has no local Go shell. CI results ignored.

## Status
Regression and fixture support committed; runtime Go verification pending.
