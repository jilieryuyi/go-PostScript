# Increment 1713 — larger-buffer read with pushback and deferred error

## Goal
Ensure a pushed-back byte is returned alone when a deferred reader error is pending, even if the caller supplies a larger destination buffer.

## Scope
- Extend the existing "pushback precedes deferred error" subtest in object/object_test.go.
- Read the pushed-back byte into a two-byte buffer.
- Assert exactly one byte is returned and the deferred error is surfaced by the next read.

## Acceptance
- [x] Cover pushed-back read with a buffer larger than one byte.
- [x] Assert no additional underlying data is fabricated or consumed before deferred error.
- [x] Keep test in object/object_test.go.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression extended and committed; validation pending.
