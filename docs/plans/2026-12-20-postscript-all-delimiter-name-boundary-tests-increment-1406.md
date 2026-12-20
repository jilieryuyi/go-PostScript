# Increment 1406 — Complete PostScript delimiter/name boundary tests

Date: 2026-12-20
Branch: `main`

## Goal
Add one compact, table-driven regression test proving that every PostScript ASCII delimiter terminates a preceding Literal Name, without creating another Lexer test file or duplicating existing semantic tests.

## Planned work
- [x] 1406.1 Recheck CI run 50602921882 before touching source; it remained queued and was superseded/cancelled by the new source validation run.
- [x] 1406.2 Add a single table-driven test to `lexer/lexer_test.go` for the ten delimiters: `(`, `)`, `<`, `>`, `[`, `]`, `{`, `}`, `/`, `%`.
- [x] 1406.3 For each case, feed a source beginning with `/left` followed by the delimiter and assert the first token is exactly LiteralName(`left`), with raw Text `/left` and the expected byte span. Stop after the first token so delimiters that begin comments, strings, or composite tokens need not be parsed as independent complete programs.
- [x] 1406.4 Ensure the table is deterministic, uses byte offsets, and does not duplicate existing CR/LF, comment, or composite-token tests.
- [ ] 1406.5 Run/inspect Go CI for the source commit; fix any failures and do not claim tests pass until execution evidence exists. Run `50603286286` targeting source SHA `3c690212e7ba6dd7f7025a93b768b9a963b3fc16` remained queued without executing steps and was cancelled by the next source push. Replacement run `50603482976` includes this increment's tests together with Increment 1407 tests; latest observed status pending/queued.
- [x] 1406.6 Update this plan's completion markers and append the development plan/status/log.

## Constraints
- Work directly on `main`.
- Keep all Lexer tests in `lexer/lexer_test.go`.
- Avoid unrelated source changes.
- CI run 50602921882 targeting `2ea47bafccec79b4423eef27e87cdbf0b51ecd74` was cancelled by the new source push under `cancel-in-progress`. Replacement run 50603286286 targets `3c690212e7ba6dd7f7025a93b768b9a963b3fc16`; latest observed status is pending. No test result is yet available.
