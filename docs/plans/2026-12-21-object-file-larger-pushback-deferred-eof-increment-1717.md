# Increment 1717 — larger pushback reads with deferred EOF

## Goal
Verify that a pushed-back final byte is returned alone when the underlying reader has already reported EOF, even when the caller supplies a larger buffer.

## Scope
- Extend the existing "data and EOF marks stream exhausted" subtest in object/object_test.go.
- Read the pushed-back final byte into a two-byte buffer.
- Assert only the pushed-back byte is returned and EOF remains deferred for the next read.
- Keep the case with the existing EOF tests.

## Acceptance
- [x] Exercise larger-buffer read with a pushed-back byte and deferred EOF.
- [x] Assert exactly one byte is returned.
- [x] Assert the next read still returns EOF.
- [x] Reuse existing object/object_test.go; no new test file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression assertion added and committed; validation pending.
