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

## CI formatting correction
- [x] Initial CI #3655 on source SHA `74bb9f8d982fd3da68368b409ec774e6a7c56431` reported a gofmt failure; the test step was skipped. Coverage collection/gates completed successfully but are not a substitute for test execution.
- [x] Normalized the anonymous struct type spacing in the new test in source commit `010c1969ba0294bdfc90611eef43a9a6e868b5e3`.
- [ ] Validate the corrected source through all hosted CI gates; do not close until full tests, Race, Fuzz and Vet pass.

- [x] Replacement CI #3656 also rejected the anonymous struct spacing; inspection confirmed gofmt requires `[]struct{ text, value string }` (no space before the type brace, one after it).
- [x] Corrected to the gofmt canonical form in source commit `da1ab1e74fbbbeed750b73b659ae02637fc1dfa1`.
- [ ] Validate the canonical formatting and all remaining CI gates in the next run.

## Corrected CI progress
- [x] CI #3657 (`50640673721`) gofmt passed on source SHA `da1ab1e74fbbbeed750b73b659ae02637fc1dfa1`.
- [x] CI #3657 full `go test ./...` passed.
- [ ] Lexer/Parser coverage reports and gates, Race, all Fuzz targets, Vet, diagnostics upload and job completion remain in progress/pending.

- [x] CI #3657 Lexer and Parser statement coverage reports completed; both 100.0% coverage gates passed.
- [ ] Race detector and remaining Fuzz/Vet/cleanup stages are still running/pending.

- [x] CI #3657 Race detector passed.
- [x] CI #3657 Lexer grammar Fuzz passed.
- [ ] Parser source grammar Fuzz, Parser arbitrary-token-stream Fuzz, Vet and final cleanup remain in progress/pending.

## Final validation closure
- [x] CI #3657 (run `50640673721`) passed on source SHA `da1ab1e74fbbbeed750b73b659ae02637fc1dfa1`.
- [x] gofmt and full `go test ./...` passed.
- [x] Lexer and Parser statement coverage reports completed and both 100.0% coverage gates passed.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz, Parser source grammar Fuzz, and Parser arbitrary-token-stream Fuzz passed.
- [x] Vet passed; diagnostics uploaded and job completed.
- [x] Increment 1455 is closed.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50640673721
