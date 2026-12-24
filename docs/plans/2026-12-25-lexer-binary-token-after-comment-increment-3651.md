# Increment 3651 — Lexer binary token after comment terminators

## Goal
Strengthen PostScript lexical behavior coverage at the boundary between text comments and binary object sequences.

## Scope
- Exercise binary Integer token decoding immediately after each supported PostScript comment terminator: LF, CR, CRLF, and Form Feed.
- Assert the decoded value and token kind.
- Assert exact source byte offsets and line/column positions for token start and end.
- Keep the test in the existing lexer module test file.

## Implementation
- Added `TestLexBinaryIntegerAfterCommentTerminators` to `lexer/lexer_test.go`.
- Uses the existing binary Integer encoding and table-driven line-ending cases.
- No production code changes and no additional test files.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
