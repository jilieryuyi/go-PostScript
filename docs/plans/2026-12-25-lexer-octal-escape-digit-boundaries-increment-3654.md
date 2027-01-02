# Increment 3654 — Lexer literal-string octal escape digit boundaries

## Goal
Strengthen PostScript literal-string escape conformance at the boundary between octal escapes and following non-octal bytes.

## Scope
- Verify that octal escapes consume at most three digits.
- Verify digits 8 and 9 terminate an octal escape and remain literal string data.
- Verify three-digit values at and beyond the 8-bit boundary are converted to a byte as implemented.

## Implementation
- Extended the existing `TestLexStringOctalEscapeConsumesAtMostThreeDigits` table in `lexer/lexer_test.go`.
- Added cases for `\\128`, `\\378`, `\\008`, `\\7779`, and `\\400`.
- No production code changes and no additional test files.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
