# Increment 1466 — PLRM numeric grammar through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Add focused end-to-end Parser coverage proving that the public ParseSource API preserves PLRM numeric classification, values, original spelling, and source spans from the Lexer.

## Existing coverage audit
- Lexer already has a dedicated PLRM numeric conformance corpus (decimal integers, signed values, real/exponent forms, radix forms) and numeric-lookalike fallback-name tests.
- Parser's broad lexical integration currently samples only a small subset (one negative integer, one radix integer, and two real forms); it does not assert every numeric AST value, spelling, and source span.
- The existing public ParseSource Fuzz corpus has a numeric integration seed, but it is not a deterministic conformance assertion.
- This increment is test-only unless a concrete public pipeline mismatch is exposed.

## Scope
- Add table-driven cases to the existing parser/parser_test.go for representative PLRM decimal integer, signed integer, radix integer, decimal real, exponent real, and numeric-lookalike executable names.
- For each source, assert ParseSource succeeds with one atom, expected lexer token kind and decoded value, exact original token spelling, source slice, and byte/line/column span; assert executable classification for fallback names and non-executable classification for numeric literals.
- Include a bounded set of cases drawn from the Lexer PLRM corpus, avoiding duplication of the exhaustive Lexer tests.
- Extend the existing FuzzParseSourcePublicAPIParity seed corpus with a compact mixed numeric source.
- Keep tests grouped in parser/parser_test.go; do not add a test file.

## Acceptance
- [x] Confirm no equivalent public ParseSource numeric classification/value/span table already exists.
- [x] Public ParseSource table covers integer, radix, real/exponent, and numeric-lookalike name categories.
- [x] Assert AST values, token kinds, original spelling/source slice, exact positions, and execution attributes.
- [x] Extend existing FuzzParseSourcePublicAPIParity seeds.
- [x] gofmt and go test ./... pass.
- [x] Hosted CI passes formatting, full tests, Lexer/Parser 100.0% coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Fix CI failures before marking COMPLETE.
- [x] Update root plan, status, and development log incrementally.

## Test organization
Use parser/parser_test.go and FuzzParseSourcePublicAPIParity. No new test file.

## Risks / constraints
- Avoid duplicating the full Lexer grammar matrix; Parser coverage verifies the public Lexer→Parser integration boundary.
- Use exact source spelling and source-byte positions; do not infer spans from rune counts.
- No production changes without a reproducible failing public API case.


## Implementation update
- [x] Confirmed the existing public ParseSource integration did not systematically assert numeric token values, original spelling, execution flags, and exact spans across the PLRM numeric categories.
- [x] Added a table-driven public ParseSource test covering decimal/signed/radix integers, decimal/exponent reals, and invalid numeric-lookalike executable names.
- [x] Asserted AST atom shape, token kind/value, executable classification, exact spelling/source slice, and byte/line/column start/end positions.
- [x] Added a compact mixed numeric seed to FuzzParseSourcePublicAPIParity.
- [x] Tests remain grouped in parser/parser_test.go; no production changes or new test files.
- Source commit: `070a6ea7ba5e392e7cf1cc18510bd444e1d81135`.
- [x] Hosted CI validation pending.


## Final validation — COMPLETE
- [x] Corrected the formatting-only issue (extra blank line) after the first candidate run was cancelled/replaced.
- [x] Final tested main SHA: `8f9e909359a9bfa8600da0fcf8b01de394824691`.
- [x] GitHub Actions CI #3689 (`50647851137`) concluded `success`.
- [x] CI passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage gates, Race Detector, Lexer grammar Fuzz, Parser source grammar Fuzz, Parser arbitrary-token-stream Fuzz, `go vet ./...`, diagnostics upload, and cleanup.
- [x] No production code changes; all tests remain grouped in `parser/parser_test.go`.
