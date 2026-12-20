# Increment 1472 — PostScript name delimiter boundaries through public ParseSource

Status: COMPLETE

## Goal
Verify that PostScript executable and literal names terminate correctly at every relevant delimiter when parsed through the public `ParseSource` API, including adjacent composite/string/hex-string/dictionary syntax and comment boundaries.

## Audit
- Existing Lexer tests exercise delimiter and name scanning independently.
- Existing Parser public-source tests cover numeric-lookalike and hash-bearing names, but no single integration matrix was found that places names directly adjacent to the full set of structural delimiters.
- The public API must preserve AST order, name classification, original token spelling, and exact byte/line/column spans.
- Keep the regression in `parser/parser_test.go`; do not add a test file.

## Implementation
- [x] Added a compact nested ParseSource source stream with names adjacent to array, procedure, string, hex-string, dictionary, slash, comment, and closing delimiters.
- [x] Asserted the complete AST shape and executable/literal attributes.
- [x] Asserted exact token spelling/value and source spans using monotonic source-order matching (including repeated spellings if present).
- [x] Added the source as a seed to the existing `FuzzParseSourcePublicAPIParity` corpus if the seed is not redundant.
- [x] Keep all tests grouped in `parser/parser_test.go`; no new test file.

## Validation
- [x] Run gofmt and `go test ./...`.
- [x] Confirm Lexer and Parser statement coverage gates remain at 100.0%.
- [x] Confirm Race Detector, all configured Fuzz targets, and `go vet ./...`.
- [x] Inspect hosted CI #3702 for final tested source SHA `7fefc82942e89e97de14b149e8618e826cd5490c`.
- [x] Mark COMPLETE after every CI workflow step succeeded.

## Constraints
- Development branch: `main`.
- No speculative production change; this increment is a public-API conformance regression unless testing demonstrates a real implementation defect.
- CI failures must be diagnosed and corrected before closure; cancelled runs are not validation.
- Preserve the one-file-per-module test organization.


## Implementation update
- Added `TestParseSourceNamesTerminateAtAdjacentStructuralDelimiters` in `parser/parser_test.go`.
- Covered executable names adjacent to `[`, `{`, `(`, `<`, `<<`, `/`, and `%` boundaries; literal names adjacent to comments and closing composite delimiters; nested array/procedure/dictionary and string/hex-string operands.
- Asserted AST shape, token kinds/values, source spellings, executable attributes, and exact source-order byte/line/column spans.
- Added the same representative stream to `FuzzParseSourcePublicAPIParity`.
- No production code change and no new test file. Hosted CI validation pending.


## CI closure
- CI #3701 failed only at gofmt because there was one extra blank line before the new test function; the full test suite, both 100.0% coverage gates, Race, all three Fuzz targets, and Vet passed.
- Corrected in commit `7fefc82942e89e97de14b149e8618e826cd5490c`.
- CI #3702 (`50652010270`) passed all steps on the exact tested SHA. Increment 1472 is COMPLETE.
