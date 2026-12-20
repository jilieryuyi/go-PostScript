# Increment 1418 — Escaped CR followed by independent CR

Date: 2026-12-20
Branch: `main`

## Goal
Extend literal-string line-ending regression coverage for the boundary where an escaped standalone CR continuation is immediately followed by a second, unescaped CR. The first CR must be removed from the decoded string; the second CR must remain a normalized newline and increment the source line independently.

## Plan
- [x] 1418.1 Recheck latest main HEAD and CI #3596 state.
- [x] 1418.2 Inspect existing escaped-CR, CRLF, and independent-line-ending matrices.
- [x] 1418.3 Add the adjacent-CR case to the existing detailed Lexer line-ending position table.
- [ ] 1418.4 Record expected decoded value, token end, and following-token start; run formatting/tests if execution is available.
- [ ] 1418.5 Update plan/status/log and reconcile CI without claiming unobserved success.

## Expected regression
Source: `(a\\\r\\rb) 7`.
Decoded string: `a\nb` (the escaped first CR is a continuation; the second CR is an ordinary line ending).
String end: byte offset 7, line 3, column 3.
Following integer start: byte offset 8, line 3, column 4.

## Constraints
- Keep Lexer tests in `lexer/lexer_test.go`; no new test file.
- Work only on `main`.
- CI queue delay does not block useful development.
- Never report formatting, tests, coverage, Race, Fuzz, Vet, or CI as passed without execution evidence.
