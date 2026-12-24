# Increment 3652 — Parser mixed composite nesting depth

## Goal
Verify the parser's nesting limit consistently across mixed PostScript ASCII composite kinds.

## Scope
- Parse an Array containing a Procedure containing a Dictionary whose value is a nested Array.
- Reject the source when the configured maximum depth is one below the required nesting.
- Accept the same source at the exact required depth.
- Assert the error points at the innermost opening delimiter.
- Assert the resulting AST preserves node kinds, executable Procedure semantics, dictionary operands, and the nested integer value.

## Implementation
- Added `TestParseMixedCompositeNestingDepthBoundary` to existing `parser/parser_test.go`.
- No production code changes and no additional test files.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
