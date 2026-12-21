# Increment 1678 — BOS resolver late-record rollback parity

## Scope
Cover the resolver callback path where a system-name record resolves successfully but a later record invalidates the same BOS sequence. Verify aggregate `All()` preserves the same rollback guarantees as `Next()`.

## Checklist
- [x] Reuse the existing resolver-success-before-late-record-error regression case.
- [x] Verify `All()` reports the later semantic error at the BOS start.
- [x] Verify exactly one resolver call and untouched payload/cursor/CRLF state.
- [x] Keep coverage in `lexer/lexer_test.go`; no new test file.
- [ ] Run gofmt and focused BOS late-record tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test change committed directly to `main` in `254c201`. Hosted validation pending; local Go execution unavailable in this session.
