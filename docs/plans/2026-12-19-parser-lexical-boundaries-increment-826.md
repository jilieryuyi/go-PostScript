# Increment 826 — lexical delimiters inside strings and adjacent token boundaries

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: Parser/Lexer integration boundaries
- Motivation: Validate that delimiter-looking bytes inside literal strings remain string payload, while true delimiters still shape nested ASTs; verify literal and immediately evaluated names retain their distinct token kinds and executable attributes when adjacent to composites.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Parse nested-parenthesis strings containing array/procedure/dictionary delimiters, percent signs, and escaped parentheses/backslashes.
  - Parse adjacent arrays, procedures, dictionaries, literal names, immediately evaluated names, and strings without intervening whitespace where token boundaries permit.
  - Verify AST node order, token kinds, decoded values, source spellings, and executable flags.
- Acceptance criteria:
  - [x] Add grouped string-delimiter isolation test.
  - [x] Add adjacent composite/name/string boundary test.
  - [x] Assert decoded string values and token kind/executable classifications.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [x] Checked push workflow runs for test commit `da7e023`; no runs were returned. Runtime validation pending; CI does not block progress.
  - [x] Incrementally updated `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
