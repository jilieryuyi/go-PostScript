# Increment 1677 — BOS late-record rollback parity

## Scope
Exercise late semantic decode failures where an earlier record is valid and a later record is malformed. Compare `Next()` and `All()` cursor rollback behavior.

## Checklist
- [x] Extend the existing four-encoding late-record regression matrix.
- [x] Assert `All()` reports the BOS error at the token start.
- [x] Assert `All()` leaves the cursor at the payload boundary and preserves all payload bytes and CRLF state.
- [x] Keep coverage in `lexer/lexer_test.go`; no new test file.
- [ ] Run gofmt and focused late-record tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test changes committed directly to `main` in `8f2df65` and placement correction in `a7c69a5`. Hosted validation pending; local Go execution unavailable in this session.
