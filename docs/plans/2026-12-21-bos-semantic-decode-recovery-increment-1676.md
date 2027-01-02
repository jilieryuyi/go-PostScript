# Increment 1676 — BOS semantic decode recovery parity

## Scope
Ensure semantic BOS payload decode failures preserve recovery behavior consistently through incremental `Next()` and aggregate `All()` APIs.

## Checklist
- [x] Reuse the existing four-encoding semantic decode-error recovery matrix.
- [x] Verify resumed `All()` returns the trailing name and stable EOF with exact source positions.
- [x] Keep regression cases in `lexer/lexer_test.go`; no new test file.
- [ ] Run gofmt and focused BOS decode recovery tests.
- [ ] Run full tests, race, fuzz, vet, and configured Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test changes committed directly to `main` in `2b11df7`. Hosted validation pending; local Go execution unavailable in this session.
