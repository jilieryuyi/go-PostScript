# Increment 1681 — BOS header failure All() cursor parity

## Scope
Ensure aggregate Lexer.All() reports the same malformed BOS header and framing errors, and preserves the same cursor/input boundary as a single Lexer.Next() call.

## Checklist
- [x] Normal header truncation.
- [x] Extended header truncation.
- [x] Declared payload length exceeds available input.
- [x] Extended declared size smaller than the extended header.
- [x] Exercise all four BOS encoding variants.
- [x] Compare LexError message and position, cursor offset and source position, and remaining unread bytes.
- [x] Assert All() returns no partial tokens.
- [x] Keep cases in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused header failure tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 6e465b0. Hosted validation pending.
