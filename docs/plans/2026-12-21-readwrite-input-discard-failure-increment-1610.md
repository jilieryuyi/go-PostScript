# Increment 1610 — ReadWrite input discard failure preserves pushback

- [x] Cover ReadWrite Flush where the output writer flush succeeds but the input reader's Discard fails.
- [x] Cover both a concrete Discard error and a short Discard with nil error.
- [x] Verify output Flush ran exactly once, input Discard was attempted, and wrapper pushback remains readable after the failed Flush.
- [x] Reuse failingDiscardReader and flushTestWriter in object/object_test.go; do not add a test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Production behavior is already transactional for wrapper input state; this increment adds regression coverage only.
