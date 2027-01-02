# Lexer hexadecimal-string position and EOF matrix — increment 136 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L136-01 | Audit existing hex-string decoding, whitespace, and error-position tests | Completed | Existing valid decoding and odd-nibble cases are retained; broaden exact malformed-byte positions across whitespace boundaries |
| L136-02 | Expand TestLexHexErrorPositionAfterCRLF into a table-driven byte-position matrix | Completed | Invalid hex byte position is exact after NUL, TAB, LF, FF, CR, CRLF, and SPACE |
| L136-03 | Assert unterminated hex-string error remains anchored at opening delimiter | Completed | EOF after ordinary content and after CRLF returns the expected error message and opening Position |
| L136-04 | Keep tests grouped in lexer/lexer_test.go | Completed | Extend existing test function only; no new test file and no production change |
| L136-05 | Archive plan, status, log, and coverage note | Completed | Increment 136 recorded in development and Lexer/Parser coverage documents |
| L136-06 | Run gofmt, focused Lexer tests, full suite, and coverage gate | Pending | Record actual command output; CI failure does not block development |

## Verification boundary

No Go command has been executed for this increment at planning time. Recent GitHub Actions jobs failed without usable steps or downloadable logs, and local checkout was blocked by GitHub DNS. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

## Verification update

Go CI Run 50299405057 (#1665), Job 155149316852, completed with failure and returned no steps; log retrieval returned NOT_FOUND. Runner Diagnostic Run 50299405011 (#1279), Job 155149316376, also completed with failure and no steps; log retrieval returned NOT_FOUND. The test commit under CI was 86c113760c646f59297d6ff3ca43fe87554c0bd9. Local checkout remains blocked by GitHub DNS. gofmt, focused Lexer tests, go test ./..., and independent coverage profiles have not been executed. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
