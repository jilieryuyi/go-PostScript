# Increment 1490 — Literal-string escape parity and source-span conformance

## Goal
Strengthen the public Lexer contract for PostScript literal strings: exercise the same escape-decoding matrix through both batch and incremental APIs, and verify raw spelling, decoded bytes, token spans, line/column accounting, and post-string token recovery.

## Normative basis
Adobe, *PostScript Language Reference*, Third Edition, §3.2.3 (文字字符串): balanced parentheses, backslash escapes, octal escapes of up to three digits, escaped line endings, and normalization of unescaped line endings. This increment is a focused regression audit, not a claim that all string edge cases or all PLRM lexical productions are complete.

## Planned work
- [x] Reviewed existing literal-string cases; retained their decoding semantics and avoided duplicating those assertions.
- [x] Extended the existing table-driven escape-boundary test to compare Lexer.Next() and Lexer.All() for token kind, decoded value, raw Text, and source spans across eight boundary cases.
- [x] Added LF, CR, CRLF continuation and ordinary CRLF cases with explicit line/column expectations, followed by Name and EOF assertions.
- [ ] Keep all tests in lexer/lexer_test.go; do not create another test file.
- [ ] Run gofmt, focused tests, full tests, both 100% coverage gates, Race, all configured Fuzz targets, and Vet via hosted CI.
- [ ] Record the exact source SHA and terminal CI conclusion before marking complete.

## Acceptance criteria
The expanded matrix passes for both public scanning APIs; decoded bytes and original source spelling remain distinct and correct; token and following-token coordinates match byte offsets and CR/LF/CRLF rules; the full CI workflow for the final source SHA concludes success.

## Status
Planned before implementation. Increment 1489 is complete on corrected source SHA ae504a0f0fdfe13d36628a44ea6f73c83176391e; CI #3735 (run 50661012574) passed every workflow step, including gofmt, tests, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.

## Implementation checkpoint
- Added eight table-driven cases in the existing `lexer/lexer_test.go` test function.
- Both APIs are compared against explicit expected Tokens, including decoded values, original source Text, byte offsets, lines, columns, following Name and stable EOF.
- No production code change and no new test file.
- Source commit: `3775e4d8f28e576589cf827139a5d4c957d065b3`.
- Hosted CI #3736 (run `50661510345`) is in progress; formatting and all runtime gates remain unverified until completion.
