# Increment 1235 — Decode name escapes in invalid radix-looking words

Date: 2026-12-20
Branch: `main`

## CI evidence
Go CI #3335 logs show `TestLexEveryRadixDigitBoundary` failing for all bases. For an invalid radix candidate such as `2#322`, the lexer correctly falls back to a Name token but currently returns the raw spelling as its value. PostScript name syntax still applies `#xx` hexadecimal escapes, so the expected decoded name is `222`. For invalid candidates whose suffix is not a valid hexadecimal escape (for example `16#gg` and `37#z`), fallback must remain a literal raw name rather than raising a malformed-escape error.

## Tasks
- [x] On invalid decimal-radix candidates, attempt normal PostScript name escape decoding.
- [x] If the hash sequence is not a valid name escape, preserve the raw spelling as a name as current compatibility behavior requires.
- [x] Keep source token text unchanged and decoded token value correct.
- [x] Reuse existing all-radix-boundary regression coverage in `lexer/lexer_test.go`; no new test file.
- [ ] Verify Lexer 100.0% coverage, parser/full tests, race, fuzz, and vet.

## Status
Implementation committed as `bd7d7de1af956496bdb8e516b55a7d467ae24a82`. Runtime validation pending.
