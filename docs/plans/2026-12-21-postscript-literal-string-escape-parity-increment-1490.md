# Increment 1490 — Literal-string escape parity and source-span conformance

## Goal
Strengthen the public Lexer contract for PostScript literal strings: exercise the same escape-decoding matrix through both batch and incremental APIs, and verify raw spelling, decoded bytes, token spans, line/column accounting, and post-string token recovery.

## Normative basis
Adobe, *PostScript Language Reference*, Third Edition, §3.2.3 (文字字符串): balanced parentheses, backslash escapes, octal escapes of up to three digits, escaped line endings, and normalization of unescaped line endings. This increment is a focused regression audit, not a claim that all string edge cases or all PLRM lexical productions are complete.

## Planned work
- [x] Reviewed existing literal-string cases; retained their decoding semantics and avoided duplicating those assertions.
- [x] Extended the existing table-driven escape-boundary test to compare Lexer.Next() and Lexer.All() for token kind, decoded value, raw Text, and source spans across eight boundary cases.
- [x] Added LF, CR, CRLF continuation and ordinary CRLF cases with explicit line/column expectations, followed by Name and EOF assertions.
- [x] Kept all tests in lexer/lexer_test.go; no additional test file.
- [x] Ran gofmt, full tests, both 100% coverage gates, Race, all configured Fuzz targets, and Vet via hosted CI.
- [x] Recorded the exact source SHA and terminal CI conclusion.

## Acceptance criteria
The expanded matrix passes for both public scanning APIs; decoded bytes and original source spelling remain distinct and correct; token and following-token coordinates match byte offsets and CR/LF/CRLF rules; the full CI workflow for the final source SHA concludes success.

## Implementation and CI record
- Added eight table-driven cases in the existing `lexer/lexer_test.go` test function.
- Both APIs are compared against explicit expected Tokens, including decoded values, original source Text, byte offsets, lines, columns, following Name and stable EOF.
- No production code change and no new test file.
- Initial source commit `3775e4d8f28e576589cf827139a5d4c957d065b3` exposed a gofmt regression: a broad field-alignment replacement also changed spacing in the existing `TestLexBinaryRejectsReservedRepresentations` table. Restored that unrelated field alignment; no runtime logic changed.
- Corrected source SHA: `6352323e8f68df42e1119e54949c7f8521f8bec6`.
- CI #3736/#3738 were formatting failures; CI #3737 was cancelled while superseded. The corrected CI #3739 (run `50661978192`) completed successfully with every workflow step successful: gofmt, full tests, Lexer/Parser 100% statement coverage gates, Race, Lexer grammar Fuzz, Parser source grammar Fuzz, arbitrary-token-stream Fuzz, Vet, diagnostics upload, and cleanup.
- Increment 1490 is complete.
