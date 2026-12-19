# Increment 817 — decimal exponent token boundaries and source spans

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer numeric tokenization and source positions
- Motivation: Increment 816 validates exponent conversion and error classification, but does not pin down token boundaries and source spans when exponent-form reals are adjacent to comments, tabs, and mixed line endings.
- Scope:
  - Extend the existing `lexer/lexer_test.go`; do not create another test file.
  - Exercise multiple exponent-form Real tokens in one stream, separated by CRLF-terminated comments, tabs, and LF.
  - Assert original spelling, exact float64 values, token start/end byte offsets, line/column positions, and stable EOF.
- Acceptance criteria:
  - [ ] Add one table-driven regression to the existing Lexer test module.
  - [ ] Verify each Real token's Text, Kind, Value, Start, and End.
  - [ ] Verify comment/newline/tab separators are excluded from token text and positions remain byte-accurate.
  - [ ] Run gofmt, focused Lexer tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Inspect CI diagnostics; empty job steps or unavailable logs are infrastructure-unknown, not test failures, and do not block the next increment.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep all Lexer tests in `lexer/lexer_test.go`.
