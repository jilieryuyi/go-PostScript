# Increment 1455 — Mixed encoded strings in nested public-source integration

Date: 2026-12-20
Branch: `main`
Prerequisite: Increment 1454 ASCII85 integration passed hosted CI #3654.

## Goal
Add a compact integration regression that exercises hexadecimal strings and ASCII85 strings together in nested PostScript composites, proving that each encoding retains its decoded byte value while preserving the exact original token spelling and source positions. Also verify that a malformed encoded string later in the source prevents `ParseSource` from returning a partial Program and preserves the original Lexer error.

## Audit
- [x] Existing Lexer tests cover hexadecimal decoding/whitespace/odd nibble behavior, ASCII85 tuple boundaries, and encoded-string lexical errors.
- [x] Existing Parser tests separately cover hexadecimal strings and ASCII85 strings in nested public-source ASTs.
- [x] Existing `FuzzParseSourcePublicAPIParity` checks public API parity and no partial AST on lexical errors.
- [x] Archived this plan before implementation.

## Planned work
- [ ] Add one combined `ParseSource` test with hex and ASCII85 strings in nested array/procedure/dictionary composites, plus an escaped literal string for comparison.
- [ ] Assert decoded byte strings, token kinds, literal execution flags, exact source slices, and byte/line/column spans for each encoded token.
- [ ] Add a malformed hex-after-valid-content case to verify exact `*lexer.LexError` propagation and nil Program.
- [ ] Add valid mixed-encoding and malformed mixed-encoding seeds to existing `FuzzParseSourcePublicAPIParity`.
- [ ] Keep all tests in `parser/parser_test.go`; do not create a new test file.
- [ ] Run hosted CI and repair any gofmt, test, coverage, Race, Fuzz, or Vet failures.
- [ ] Update syntax support and cumulative development records; close only after all CI gates pass.

## Constraints
- Work directly on `main`.
- No production changes unless the integration test exposes a reproducible defect.
- Preserve Lexer and Parser 100% Go statement coverage.
- Keep test cases for the same module together.
- This focused regression is not a claim of complete PLRM conformance.

## Acceptance
- Hex and ASCII85 encodings coexist in one nested public-source parse without token-boundary or decoded-value corruption.
- Each encoded token retains exact source identity and accurate byte/line/column positions.
- Malformed encoded strings preserve lexical error identity and never publish a partial AST.
- All configured hosted CI gates pass.
