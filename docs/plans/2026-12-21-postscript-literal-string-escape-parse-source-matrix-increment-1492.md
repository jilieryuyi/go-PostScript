# Increment 1492 — Literal-string escape ParseSource integration matrix

## Goal
Extend public ParseSource integration coverage from line-ending continuation behavior to the remaining literal-string escape forms, proving that Lexer-decoded bytes and original source spelling survive AST construction in composite objects.

## Normative basis
Adobe, *PostScript Language Reference*, Third Edition, §3.2.3 (文字串). The test scope is limited to documented backslash escapes, octal escapes, escaped delimiters/backslash, and nested parentheses; it does not claim complete language conformance.

## Planned work
- [x] Archive this plan before implementation.
- [ ] Inspect existing parser string atom and composite tests; exclude already asserted cases.
- [ ] Add a compact table-driven ParseSource integration matrix to existing `parser/parser_test.go`.
- [ ] Cover any missing documented escapes: common one-character escapes, escaped parentheses/backslash, one/two/three-digit octal escapes and nested literal parentheses.
- [ ] Include strings in more than one composite context and verify surrounding AST ordering.
- [ ] Assert decoded Value, exact raw Text/source slice, String token kind, non-executable attribute, and byte/line/column spans.
- [ ] Keep all Parser tests consolidated in `parser/parser_test.go`; do not create a new test file.
- [ ] Run focused Parser tests and full hosted CI: gofmt, all tests, Lexer/Parser 100% statement-coverage gates, Race, all configured Fuzz targets, and Vet.
- [ ] Record final source SHA and terminal CI result before marking complete.

## Acceptance criteria
The public ParseSource API retains literal-string decoding and source metadata for the selected escape forms; composite children remain correctly ordered; focused tests and every hosted CI step pass on the final source SHA.

## Dependencies and constraints
- Increment 1491 is validated on source SHA `3058848f70efb0956174c170c0dea017f0c8fed3`; Go CI run #3741 (`50662441218`) completed successfully with all 20 workflow steps passing, including both 100% coverage gates, Race, three Fuzz targets, and Vet.
- No production change unless the new integration matrix demonstrates a real Parser defect.
- No new test file; tests for the same module stay grouped.
