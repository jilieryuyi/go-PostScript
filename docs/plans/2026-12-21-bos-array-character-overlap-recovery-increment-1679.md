# Increment 1679 — BOS array/character-data overlap recovery parity

## Scope
Extend the existing malformed array-reference layouts that enter character-data storage. Verify aggregate `All()` has the same error and payload rollback behavior as `Next()`.

## Checklist
- [x] Cover array references starting inside character data.
- [x] Cover array references crossing the object-record boundary into character data.
- [x] Exercise both malformed layouts across all four BOS byte-order/native-real variants.
- [x] Assert `All()` returns no partial tokens and preserves the payload-boundary cursor and bytes.
- [x] Keep cases in `lexer/lexer_test.go`; no new test file.
- [ ] Run gofmt and focused array-reference tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test changes committed directly to `main` in `19a5df8` and `08fff11`. Hosted validation pending; local Go execution unavailable in this session.
