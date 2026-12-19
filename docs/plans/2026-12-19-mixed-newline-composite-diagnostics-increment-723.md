# Increment 723 — mixed-newline composite diagnostic positions

Date: 2026-12-19
Branch: main
Status: Implemented and archived; execution validation pending

## Audit findings
Existing tests cover CRLF token spans and unterminated composite positions, but the diagnostic tests do not combine nested failures with mixed CRLF/LF source input. This increment adds source-driven integration cases rather than synthetic token positions.

## Work
- [x] Add nested illegal-token diagnostics for Array, Procedure, and Dictionary contexts.
- [x] Mix CRLF and LF line endings and assert exact byte offset, line, and column.
- [x] Verify lexer token position and Parser SyntaxError position agree.
- [x] Add unterminated Array, Procedure, and Dictionary cases with mixed newline sequences; assert EOF-start diagnostics.
- [x] Keep tests in parser/parser_test.go; no production code or new test file.
- [x] Update incremental plans, status, and log.
- [ ] gofmt, focused test, package/full tests, race, and vet not executed; no pass claimed.

## Constraints
Continue on main. Source-position assertions use lexer-produced tokens and independently specified expected positions.
