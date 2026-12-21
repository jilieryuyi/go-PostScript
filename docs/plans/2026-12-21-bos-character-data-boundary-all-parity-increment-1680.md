# Increment 1680 — BOS character-data boundary All() parity

## Scope
Verify that aggregate Lexer.All() preserves the same BOS validation failures and rollback guarantees as Next() across malformed character-data/object-record boundaries.

## Checklist
- [x] Cover character-data/object-record overlap.
- [x] Cover maximum offset, offset-plus-length overflow-shaped range, and insufficient payload length.
- [x] Cover unreachable invalid object records and top-level count crossing into character data.
- [x] Exercise all six malformed layouts across BOS encodings 128–131.
- [x] Assert positioned LexError, nil partial output, rollback to offset 4, and unchanged unread payload bytes.
- [x] Keep tests in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused BOS boundary tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 39e3862. Development-plan update follows in the documentation commit. Hosted validation is pending.
