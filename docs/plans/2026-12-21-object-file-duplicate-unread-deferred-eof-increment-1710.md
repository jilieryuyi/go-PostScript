# Increment 1710 — duplicate UnreadByte with deferred EOF

## Goal
Ensure a rejected second UnreadByte cannot corrupt the one-byte pushback or discard a deferred EOF marker.

## Scope
- Extend the existing data-and-EOF subtest in TestFileReadDefersErrorsUntilReturnedBytesAreConsumed in object/object_test.go.
- After the final data byte is read with io.EOF deferred, push the byte back.
- Attempt a second UnreadByte and require rejection.
- Verify BytesAvailable still reports the one pushed-back byte.
- Verify the pushed-back byte is delivered and the next read still returns io.EOF.

## Acceptance
- [x] Cover duplicate UnreadByte while deferred EOF is pending.
- [x] Assert failed duplicate pushback preserves BytesAvailable count.
- [x] Assert pushed-back byte and deferred EOF remain observable in order.
- [x] Extend existing object file tests; no new test file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extended and committed; validation pending.
