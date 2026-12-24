# Increment 3545 — ASCII85 whitespace at every tuple-digit boundary

## Goal
Strengthen PLRM ASCII85 whitespace evidence with a deterministic positional matrix. Existing tests accept every PostScript whitespace byte and fuzz whitespace insertion, but do not explicitly enumerate before/after placement at each of the five positions in a complete tuple.

## Scope
- For each of the six PostScript whitespace bytes (NUL, TAB, LF, FF, CR, SPACE), place it immediately before and immediately after each digit in a complete five-digit tuple.
- Use the known ASCII85 tuple `87cUR`, whose decoded payload is `Hello`.
- Verify decoded bytes, token source spelling, token start/end/cursor, and following integer continuity.
- Keep the test in `lexer/lexer_test.go`; no production changes and no new test file.

## Acceptance
- [x] 60 deterministic cases: 6 whitespace bytes × 5 digit positions × 2 sides.
- [x] Exact decoded payload and token/source boundary assertions included.
- [x] Following integer token checked after every ASCII85 token.
- [ ] User-reported local full-suite validation.
- [ ] Do not infer complete ASCII85 conformance or overall LanguageLevel 3 coverage from this increment.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 85%.

Initial test commit: `526bb2f63bb580bfc61f753354831c5ff803896c`.\nRune-literal correction commit: `b8543bc08de95414acda38878f68d21b5d94a7b4`.
