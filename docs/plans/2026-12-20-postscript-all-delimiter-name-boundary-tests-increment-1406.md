# Increment 1406 — Complete PostScript delimiter/name boundary tests

Date: 2026-12-20
Branch: `main`

## Goal
Add one compact, table-driven regression test proving that every PostScript ASCII delimiter terminates a preceding Literal Name, without creating another Lexer test file or duplicating existing semantic tests.

## Planned work
- [ ] 1406.1 Recheck CI run 50602921882 before touching source. If it has started or completed, inspect all steps and results first.
- [ ] 1406.2 Add a single table-driven test to `lexer/lexer_test.go` for the ten delimiters: `(`, `)`, `<`, `>`, `[`, `]`, `{`, `}`, `/`, `%`.
- [ ] 1406.3 For each case, feed a source beginning with `/left` followed by the delimiter and assert the first token is exactly LiteralName(`left`), with raw Text `/left` and the expected byte span. Stop after the first token so delimiters that begin comments, strings, or composite tokens need not be parsed as independent complete programs.
- [ ] 1406.4 Ensure the table is deterministic, uses byte offsets, and does not duplicate existing CR/LF, comment, or composite-token tests.
- [ ] 1406.5 Run/inspect Go CI for the source commit; fix any failures and do not claim tests pass until execution evidence exists.
- [ ] 1406.6 Update this plan's completion markers and append the development plan/status/log.

## Constraints
- Work directly on `main`.
- Keep all Lexer tests in `lexer/lexer_test.go`.
- Avoid unrelated source changes.
- Current CI run 50602921882 targets `2ea47bafccec79b4423eef27e87cdbf0b51ecd74` and remains queued. A source push will cancel that stale run under the workflow's `cancel-in-progress` concurrency policy; inspect the run immediately before source modification and record the replacement validation run accurately.
