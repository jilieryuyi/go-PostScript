# Increment 826 — lexical delimiters inside strings and adjacent token boundaries

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Parser/Lexer integration boundaries
- Motivation: Validate that delimiter-looking bytes inside literal strings remain string payload, while true delimiters still shape nested ASTs; verify literal and immediately evaluated names retain their distinct token kinds and executable attributes when adjacent to composites.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Parse nested-parenthesis strings containing array/procedure/dictionary delimiters, percent signs, and escaped parentheses/backslashes.
  - Parse adjacent arrays, procedures, dictionaries, literal names, immediately evaluated names, and strings without intervening whitespace where token boundaries permit.
  - Verify AST node order, token kinds, decoded values, source spellings, and executable flags.
- Acceptance criteria:
  - [ ] Add grouped string-delimiter isolation test.
  - [ ] Add adjacent composite/name/string boundary test.
  - [ ] Assert decoded string values and exact token kind/executable classifications.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Inspect CI evidence; distinguish empty-step/log infrastructure failures from code test failures; CI failures do not block progress.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
