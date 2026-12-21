# Increment 1718 — repeated pushback with deferred EOF

## Goal
Verify that a byte returned from wrapper-level pushback can be pushed back again before the deferred EOF is observed, without losing EOF state.

## Scope
- Extend the existing TestFileReadDefersErrorsUntilReturnedBytesAreConsumed in object/object_test.go.
- Read a final byte with data+EOF, unread it, and replay it.
- Repeat UnreadByte after the successful replay and read into a larger buffer.
- Assert EOF remains observable after the replayed byte is consumed.
- Keep the regression beside existing file read/pushback cases.

## Acceptance
- [x] Add repeated UnreadByte/read regression coverage.
- [x] Verify successful replay restores UnreadByte eligibility.
- [x] Verify larger-buffer replay returns only the pushed-back byte.
- [x] Verify deferred EOF is preserved.
- [x] Reuse object/object_test.go; no new test file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression assertion added to the existing consolidated object test file; validation pending.
