# Increment 3543 — ASCII85 adjacent-digit pair domain

## Goal
Validate interactions and base-85 carry propagation that are not exercised by single-nonzero-digit position sweeps.

## Scope
- Add `TestLexASCII85AdjacentDigitPairDomainExhaustive` to the existing `lexer/lexer_test.go`.
- For each of the four adjacent positions in a complete five-digit tuple, exercise all 85 × 85 legal digit pairs (28,900 cases total).
- Compute the complete tuple value independently using uint64 base-85 arithmetic.
- For values within uint32, assert exact four-byte big-endian decoding; for larger values, assert a lexical overflow error.
- Verify token source spelling, source span/cursor, overflow cursor boundary and following ASCII integer continuity.
- No production change and no new test file unless a concrete normative defect is established.

## Acceptance
- [x] 28,900 adjacent-position/value combinations added to consolidated Lexer tests.
- [x] Independent uint64 oracle checks complete tuple arithmetic and uint32 range.
- [x] Valid and overflow cases assert their relevant token/cursor semantics.
- [ ] User-reported local full-suite validation.
- [ ] Reconcile ASCII85 requirement evidence after validation.
- [ ] Overall LanguageLevel 3 conformance remains open pending broader lexical/parser, corpus and normative audits.

## Constraints
Work directly on `main`; keep tests grouped in `lexer/lexer_test.go`; do not run or rely on GitHub CI.
