# Increment 1453 — Numeric forms in nested public-source integration

Date: 2026-12-20
Branch: `main`
Prerequisite: Increment 1452 source CI #3650 passed all configured gates.

## Goal
Strengthen the end-to-end Lexer → Parser public-source evidence by combining decimal integers, integer-to-real promotion, decimal reals, exponent-only and decimal-exponent reals, and radix integers inside nested composites separated by PostScript comments/CRLF.

## Audit findings
- Lexer grammar tests already cover exponent notation, numeric range boundaries, radix digits, and malformed numeric-like names.
- Parser tests already cover exponent-to-AST conversion, malformed names/overflow diagnostics, radix digits across bases, and numeric token classes in separate composites.
- The remaining useful integration case is a single nested mixed-source program asserting all numeric representations together with decoded AST values and exact source positions.
- Keep the test and fuzz seed in the existing `parser/parser_test.go`; no new test file and no production change unless a reproducible defect appears.

## Planned work
- [x] Inspect existing Lexer numeric grammar/range tests and Parser exponent/radix/composite tests to avoid duplicating isolated coverage.
- [x] Archive this incremental plan before source changes.
- [ ] Add one public `ParseSource` integration test covering signed decimal integer, decimal-integer overflow promotion, decimal real, exponent-only real, signed exponent real, leading-dot exponent real, radix integers in multiple bases, nested array/procedure/dictionary nodes, and CRLF comment separation.
- [ ] Assert AST node shape, token kinds, decoded values, literal-name metadata, exact token text/source byte slices, and line/column/offset positions.
- [ ] Add the valid source as a seed to existing `FuzzParseSourcePublicAPIParity`.
- [ ] Run hosted CI on the final source SHA; repair formatting, test, coverage, fuzz, Race, or Vet failures and rerun.
- [ ] Update syntax matrix and cumulative plan/status/log; close only after every hosted CI gate passes.

## Constraints
- Work directly on `main`; no feature branch.
- Keep Parser tests/fuzz seeds grouped in `parser/parser_test.go`.
- Preserve 100% Lexer/Parser Go statement coverage.
- No speculative production changes.
- Do not conflate Go statement coverage with complete PLRM conformance.

## Acceptance
- One nested public-source input exercises all listed numeric classes in a mixed comment/CRLF stream.
- AST types/values and exact source positions are verified.
- All configured hosted CI gates pass on the final source SHA.

## Implementation progress
- [x] Added `TestParseNestedNumericFormsPreserveValuesAndSourcePositions` to existing `parser/parser_test.go`.
- [x] The public `ParseSource` input combines signed decimal integer, decimal-integer overflow promotion, decimal real, exponent-only real, signed exponent real, leading-dot exponent real, and radix integers in bases 8/16/36.
- [x] Exercised nested array, procedure, and dictionary operands with CRLF-separated source lines and a leading comment.
- [x] Asserted AST structure, token kinds/decoded values, literal-name attributes, exact token source slices, and byte-offset/line/column positions.
- [x] Added the source to existing `FuzzParseSourcePublicAPIParity` seeds; no new test file or production change.
- Source commit: `5b404b33bbad18c1ced218bf919057e522f1b190`.
- [ ] Hosted CI validation pending.

## CI formatting correction
- [x] CI #3651 reported gofmt failure on source commit `5b404b33bbad18c1ced218bf919057e522f1b190`; the test step was skipped.
- [x] Inspection of the appended test showed an extra blank line before its declaration and an extra trailing blank line at EOF; corrected both in source commit `6e93bd12f76b97c6d1195b7a54175b2a8dd8ed28`.
- [ ] Validate the formatting-fix commit through every hosted CI gate.

## Replacement CI progress
- [x] Replacement run #3652 (`50639603669`) started for formatting-fix source SHA `6e93bd12f76b97c6d1195b7a54175b2a8dd8ed28`.
- [x] Hosted gofmt check passed.
- [ ] Full tests and remaining coverage/Race/Fuzz/Vet gates are still running; no final pass claimed.

- [x] CI #3652 gofmt passed.
- [x] CI #3652 `go test ./...` passed.
- [x] CI #3652 Lexer and Parser statement coverage reports and both 100.0% coverage gates passed.
- [ ] Race, all three Fuzz targets, Vet, diagnostics upload, and job completion remain in progress/pending.

- [x] CI #3652 Race detector passed.
- [x] CI #3652 Lexer grammar Fuzz passed.
- [x] CI #3652 Parser source grammar Fuzz passed.
- [ ] Parser arbitrary-token-stream Fuzz, Vet, diagnostics upload, and job completion remain in progress/pending.

## Final validation closure
- [x] CI #3652 (run `50639603669`) passed on final source SHA `6e93bd12f76b97c6d1195b7a54175b2a8dd8ed28`.
- [x] gofmt and `go test ./...` passed.
- [x] Lexer and Parser statement coverage reports and both 100.0% coverage gates passed.
- [x] Race detector passed.
- [x] Lexer grammar Fuzz, Parser source grammar Fuzz, and Parser arbitrary-token-stream Fuzz passed.
- [x] Vet passed; diagnostics uploaded and job completed.
- [x] Increment 1453 is closed.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50639603669
