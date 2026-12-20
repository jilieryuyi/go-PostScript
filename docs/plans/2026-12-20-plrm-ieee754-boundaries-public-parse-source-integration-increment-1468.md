# Increment 1468 — IEEE-754 numeric boundaries through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Verify that decimal real values parsed through the public ParseSource API preserve the exact IEEE-754 binary64 result, including finite extremes, subnormals, signed zero, and round-to-nearest underflow boundaries.

## Existing coverage audit
- Lexer has an extensive TestLexDecimalRealIEEE754Boundaries table covering largest finite, smallest normal/subnormal, negative subnormal, signed underflow zero, and values immediately below/at/above half the smallest subnormal.
- Parser's TestParseAcceptsFiniteRealBoundaries currently tests already-materialized float64 payloads via New(tokens).Parse(), not decimal source text through ParseSource.
- Existing public ParseSource numeric tests cover ordinary decimal/exponent forms and overflow, but do not verify IEEE-754 bit patterns at the decimal conversion boundary.

## Scope
- Add a focused public ParseSource table test in parser/parser_test.go adjacent to existing numeric integration tests.
- Reuse a compact representative set of Lexer boundary spellings: largest finite, smallest normal, smallest subnormal, negative smallest subnormal, positive/negative underflow-to-zero, and values below/at/above the half-minimum-subnormal rounding boundary.
- Assert one Real atom, exact original token spelling, non-executable classification, and math.Float64bits equality to expected binary64 values.
- Assert source span and source slice for each spelling; use CRLF/comment-prefixed cases to ensure public integration preserves offsets and line/column for at least boundary representatives.
- No production code changes unless a reproducible ParseSource mismatch is found.

## Acceptance
- [x] Confirm Lexer already covers numeric conversion boundaries and Parser public-source gap.
- [x] Add table-driven ParseSource IEEE-754 boundary tests including subnormal and signed-zero behavior.
- [x] Assert exact Float64bits, token kind/value/text, executable attribute, and source spans.
- [x] Include CRLF/comment-prefixed source-position coverage.
- [x] Keep tests grouped in parser/parser_test.go; no new test file.
- [x] gofmt and go test ./... pass.
- [x] Hosted CI passes formatting, full tests, Lexer/Parser 100.0% coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Fix any CI failure before marking COMPLETE.
- [x] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md incrementally.

## Test organization
Add one test function beside TestParseSourcePLRMNumericGrammarPreservesValuesAndSpans in parser/parser_test.go. Do not create a new test file.

## Risks / constraints
- Compare Float64bits, not approximate float equality, so signed zero and subnormal rounding are checked exactly.
- Use bounded representative long decimal strings from existing Lexer cases; avoid duplicating the entire lengthy halfway decimal matrix unnecessarily.
- Do not label numeric conversion semantics as full PostScript conformance beyond the tested IEEE-754 implementation behavior.


## Implementation update
- [x] Added TestParseSourceDecimalRealIEEE754Boundaries adjacent to the existing public numeric integration tests.
- [x] Added nine source-level cases: largest finite, smallest normal, positive/negative smallest subnormal, positive/negative signed underflow zero, below/exactly-at/above half-minimum-subnormal rounding.
- [x] Asserted exact float64 bit patterns, Real atom classification, original source spelling, non-executable flag, CRLF-prefixed byte/line/column span, and source slice.
- [x] Kept the test in parser/parser_test.go; no new test file and no production code changes.
- Source commit: `9ef34fa03902c1a72b0d260d74d07480a9fd5403`.
- [x] Hosted CI validation pending.


## CI formatting correction
- [x] Initial CI run #3692 flagged gofmt formatting in the newly added test's anonymous struct field alignment.
- [x] Aligned the fields in source commit `a6be96149fd4ae7139b022aaa1a3a938aa0eb648`; no test behavior or production code changed.
- [x] Re-run and complete hosted CI on the corrected source revision.


## Final validation — COMPLETE
- [x] Tested source commit: `a6be96149fd4ae7139b022aaa1a3a938aa0eb648`.
- [x] GitHub Actions CI #3693 (`50649053930`) concluded `success`.
- [x] All workflow steps succeeded: gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage gates, Race Detector, all three Fuzz targets, `go vet ./...`, diagnostics upload, runner cleanup, and job completion.
- [x] Initial CI #3692 found only gofmt field alignment; corrected before final validation. The corrected CI #3693 is fully green.
- [x] Test-only change; no production code modifications or additional test files.
