# Lexer trivia-only EOF positions — increment 51 — 2026-12-18

> Branch: main
> Scope: verify All() emits exactly one EOF token for empty/trivia-only input and preserves final source position.
> Test organization: extend lexer/lexer_test.go only.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L51-01 | Audit existing whitespace/comment tests | Completed | Mixed trivia and comment termination covered; no focused trivia-only EOF table |
| L51-02 | Cover empty input | Completed | Single EOF at offset 0, line 1, column 1 |
| L51-03 | Cover whitespace-only input | Completed | Single EOF at final CR/LF-aware position |
| L51-04 | Cover comment-only input | Completed | Comment to EOF, CRLF, and Form Feed produce correct EOF positions |
| L51-05 | Keep Lexer tests consolidated | Completed | Extend lexer/lexer_test.go only |
| L51-06 | Run Lexer tests and collect coverage | Pending | Requires working Go test runner |
| L51-07 | Archive plan and rolling records | Completed | Increment 51 recorded |

## Verification boundary

Regression tests and plan are committed to main. Go tests and coverprofile have not run. No coverage percentage is claimed.

## Next increment

Continue prioritizing uncovered lexical grammar and parser branches. CI runner allocation failures do not block development.
