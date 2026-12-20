# Increment 1486 — Decimal integer overflow classification and scanner recovery

Date: 2026-12-21  
Branch: `main`  
Scope: Public Lexer behavior when a syntactically valid decimal integer exceeds both int64 and finite float64 range.

## Evidence and gap

- `parseNumber` first attempts `strconv.ParseInt`; on int64 overflow it promotes the decimal integer through `strconv.ParseFloat`.
- `numericSyntax` independently recognizes the complete signed decimal integer spelling.
- When a 400-digit decimal integer cannot be represented as float64, `parseNumber` returns false while `numericSyntax` remains true; `scanWord` should return a positioned `LexError` rather than an executable Name.
- Existing `TestParseNumberIntegerRangeAndOverflow` already checks that `parseNumber` rejects a 400-digit decimal integer, but `TestLexNumericValuesOutsideImplementationRange` does not exercise that case through the public Lexer. Its public range-error cases currently cover radix overflow and decimal-real overflow. This leaves the public classification/recovery boundary unasserted.

## Goals

1. Exercise positive and negative syntactically valid decimal integers beyond finite float64 range through `Lexer.Next()`.
2. Verify the exact range diagnostic and token-start position.
3. Exercise a long decimal integer after a valid prefix and CRLF, with a valid suffix after the overflowing token.
4. Verify `All()` returns no partial token slice, its cursor stops at the overflowing integer end, and subsequent `Next()` recovers the suffix.
5. Compare incremental `Next()` prefix/error/cursor behavior with `All()`.
6. Keep all new tests in `lexer/lexer_test.go`; do not create a new test file.
7. Do not modify production code unless the public API demonstrates a real defect.

## Test design

- Build a 401-digit positive integer as `"1" + strings.Repeat("0", 400)` and its negative counterpart.
- Direct cases: positive and negative overflow at byte offset 0.
- Recovery case: `"7\r\n-" + hugeDigits + " suffix"`; expect the integer overflow at offset 3, line 2, column 1; cursor at the exact end of the numeric token; suffix `Name("suffix")` then EOF.
- Verify `All()` returns nil tokens on overflow, `*LexError` with message `numeric value exceeds implementation range`, and the same error position as incremental `Next()`.
- Assert valid prefix tokens and the exact suffix token text/value/kind/source span.

## Checklist

- [x] Add public Lexer tests to existing `lexer/lexer_test.go`.
- [x] Run focused Lexer tests and full `go test ./...`.
- [x] Run gofmt, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, and Vet through hosted CI.
- [x] Inspect the exact CI run and logs; repair any formatting/test/coverage failures before marking complete.
- [x] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with the final source SHA and CI result.

## Guardrails

- Work directly on `main`.
- No new test files; retain module test grouping.
- No production changes absent a reproduced defect.
- A queued, cancelled, or partially executed workflow is not a passing CI result.
- Because workflow concurrency cancels older runs on a new push, avoid additional source pushes until the current source SHA reaches a terminal workflow result.


## Completion
- Added `TestLexDecimalIntegerFloat64OverflowPreservesFollowingTokens` to the existing `lexer/lexer_test.go`.
- Covered 401-digit positive and negative decimal integer overflow at input start, plus negative overflow after a valid integer prefix and CRLF.
- Verified `Next()` returns a positioned `*LexError` with the numeric-range diagnostic instead of misclassifying the token as an executable Name.
- Verified `All()` returns nil partial tokens, stops at the overflowing integer's end, and resumes with the suffix through `Next()`.
- Verified incremental scanning preserves the valid prefix and produces the same error/cursor and suffix token spans.
- CI #3728 (run `50659032615`) passed all 20 workflow steps on exact source SHA `9b4696deaef956adae475a37867be273cc4139a3`: gofmt, `go test ./...`, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- No production code changes and no new test files.
