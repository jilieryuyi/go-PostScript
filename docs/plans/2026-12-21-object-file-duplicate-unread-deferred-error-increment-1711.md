# Increment 1711 — duplicate UnreadByte with deferred non-EOF error

## Goal
Verify a rejected duplicate pushback does not lose a deferred non-EOF reader error.

## Scope
- Extend the existing "pushback precedes deferred error" subtest in TestFileReadDefersErrorsUntilReturnedBytesAreConsumed.
- Read one byte together with a one-shot reader error, then push the byte back.
- Reject a second UnreadByte and assert BytesAvailable still reports one byte.
- Verify the pushed-back byte is returned first and the original deferred error is returned by the next read.
- Keep coverage in object/object_test.go.

## Acceptance
- [x] Cover duplicate UnreadByte while a non-EOF error is deferred.
- [x] Assert pushback availability is unchanged after rejection.
- [x] Assert byte then original deferred error ordering.
- [x] Reuse existing object file test; no new test file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extended and committed; validation pending.
