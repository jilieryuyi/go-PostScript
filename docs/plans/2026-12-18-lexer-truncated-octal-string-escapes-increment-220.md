# Lexer truncated octal string escapes — Increment 220

## Goal

Close the string-scanner EOF boundary gap for octal escapes that end exactly at input EOF, after one, two, or three octal digits.

## Audit

- Existing octal tests exhaustively cover all three-digit values and verify one-, two-, and three-digit consumption when a following string byte is present.
- Existing unterminated-string recovery tests cover a terminal backslash, but do not isolate EOF immediately after an octal escape's first, second, or third digit.
- The scanner should decode the octal byte, then report the enclosing string as unterminated at the opening parenthesis; the next call should return stable EOF.

## Checklist

- [x] Inspect current Lexer scanner, numeric and encoded-string test coverage, and existing recovery matrix.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestLexTruncatedOctalStringEscapesReachStableEOF` to existing `lexer/lexer_test.go`, covering EOF after one, two, and three octal digits.
- [x] Assert opening-delimiter diagnostic position, full input consumption, EOF byte position, and stable repeated EOF.
- [x] Update Lexer coverage notes, development plan, status, and log.
- [x] Inspect CI: Go CI Run 50324616601 / Job 155236118643 and Runner Diagnostic Run 50324616755 / Job 155236118152 failed; both Jobs API responses had null logs URLs and null steps.
- [x] Record local validation as unverified: no Go command output was available for gofmt, focused tests, full tests, or coverage.

## Acceptance

All truncated octal forms return an unterminated-string `LexError` anchored at the opening parenthesis, consume the entire available input, and leave the lexer at stable EOF. Existing valid octal decoding behavior remains unchanged.
