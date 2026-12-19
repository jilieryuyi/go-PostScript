# Increment 827 — executable and literal name attributes in nested contexts

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Parser name-object classification
- Motivation: Increment 826 checked literal and immediately evaluated names at top level. Extend the checks to procedure bodies and dictionary key/value positions, including executable names adjacent to slash-prefixed names.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Parse executable names, literal names, and immediately evaluated names inside a procedure with no whitespace between adjacent spellings where lexical delimiters define boundaries.
  - Parse a dictionary with executable and literal name values and literal/immediately evaluated name keys.
  - Assert token kind, original spelling, decoded name value, AST ordering, and executable flags.
- Acceptance criteria:
  - [ ] Add one grouped nested name-classification regression to existing Parser tests.
  - [ ] Verify executable Name atoms are executable while LiteralName and ImmediatelyEvaluatedName atoms are not.
  - [ ] Verify dictionary key/value order and token spellings are retained.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Inspect CI evidence; distinguish empty-step/log infrastructure failures from code test failures; CI failures do not block progress.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
