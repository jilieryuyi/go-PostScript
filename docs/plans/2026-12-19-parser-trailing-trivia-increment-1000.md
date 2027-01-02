# Increment 1000 — Parser trailing-trivia fixture correction

Date: 2026-12-19
Branch: `main`

## Finding
The historical Go CI #3046 log showed `TestParseEOFPositionFollowsTrailingTrivia/mixed_whitespace_comment_CRLF_and_spaces` failing because the token stream contained a literal-name token with text `\\t` instead of treating a tab as whitespace. Inspection of the fixture found the Go string source encoded two bytes, backslash and `t`, rather than a tab byte.

The Lexer behavior was correct. The test fixture was wrong: the scenario intended to cover horizontal whitespace between the integer and comment.

## Change

Changed only the source literal in `parser/parser_test.go` from the escaped backslash sequence to the Go tab escape `\t`. The intended CRLF, trailing spaces, and EOF position assertion remain unchanged. No production code changed and no test file was added.

## Checklist

- [x] Inspect the exact historical failure output.
- [x] Identify the fixture encoding error.
- [x] Correct the fixture in the existing Parser test file.
- [x] Commit directly on `main`.
- [ ] Run focused Parser test and fresh full CI.

## Verification

Test-only commit: `c22ead69c520bc94e502b5fc860454013beafdbd`.
No test pass is claimed; hosted runners were still queued/pending.
