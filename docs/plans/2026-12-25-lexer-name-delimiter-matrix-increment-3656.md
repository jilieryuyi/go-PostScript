# Increment 3656 — Name scanner delimiter boundary matrix

## Goal
Make the lexical boundary contract explicit for executable, literal, and immediately evaluated names.

## Scope
- Exercise all 16 PostScript delimiter/whitespace bytes: NUL, TAB, LF, FF, CR, SPACE, and the ten delimiters.
- Exercise each boundary after all three name forms.
- Assert token kind/value, exact source spelling and span, scanner offset, and that the boundary byte remains unconsumed.
- Total: 48 deterministic cases.

## Implementation
- Added `TestLexNameScannerStopsAtEveryPostScriptDelimiter` to existing `lexer/lexer_test.go`.
- No production changes and no new test files.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
