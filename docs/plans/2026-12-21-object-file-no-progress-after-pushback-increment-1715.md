# Increment 1715 — no-progress read after pushback consumption

## Goal
Verify that a subsequent zero-byte, nil-error read invalidates UnreadByte eligibility after a previous read returned a pushed-back byte.

## Scope
- Add a subtest to the existing TestFileReadDefersErrorsUntilReturnedBytesAreConsumed in object/object_test.go.
- Consume a pushed-back byte into a larger buffer while the underlying reader makes no progress.
- Perform a subsequent no-progress read and assert UnreadByte is rejected.
- Reuse existing sequenceFileReader; no new test helper or file.

## Acceptance
- [x] Cover no-progress underlying read while consuming pushback.
- [x] Assert the pushed-back byte is still returned successfully.
- [x] Assert a subsequent zero-byte read invalidates unread eligibility.
- [x] Reuse existing object/object_test.go helpers.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression coverage added and committed; validation pending.
