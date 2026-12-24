# Increment 3655 — Literal-string octal escape prefix/suffix cross-product

## Goal
Exercise greedy octal escape consumption across all valid one-, two-, and three-digit octal prefixes and every decimal digit suffix.

## Scope
- Enumerate all 8 one-digit, 64 two-digit, and 512 three-digit octal prefixes.
- Follow each prefix with every decimal digit from 0 through 9.
- Independently calculate whether the suffix is consumed (only while fewer than three octal digits have been consumed and the suffix is 0–7).
- Verify decoded bytes, exact source spelling, and String/EOF token shape.

## Implementation
- Added `TestLexStringOctalEscapePrefixSuffixCrossProduct` to existing `lexer/lexer_test.go`.
- Covers 5,840 prefix/suffix combinations without creating subtests or extra test files.
- No production code changes.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
