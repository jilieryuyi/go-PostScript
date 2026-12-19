# Increment 827 — executable and literal name attributes in nested contexts

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: Parser name-object classification
- Motivation: Increment 826 checked literal and immediately evaluated names at top level. Extend the checks to procedure bodies and dictionary key/value positions, including executable names adjacent to slash-prefixed names.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Parse executable names, literal names, and immediately evaluated names inside a procedure with no whitespace between adjacent spellings where lexical delimiters define boundaries.
  - Parse a dictionary with executable and literal name values and literal/immediately evaluated name keys.
  - Assert token kind, original spelling, decoded name value, AST ordering, and executable flags.
- Acceptance criteria:
  - [x] Add one grouped nested name-classification regression to existing Parser tests.
  - [x] Verify executable Name atoms are executable while LiteralName and ImmediatelyEvaluatedName atoms are not.
  - [x] Verify dictionary key/value order and token spellings are retained.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [x] Checked push workflow runs for test commit `3b89452`; no runs were returned. Runtime validation pending; CI does not block progress.
  - [x] Incrementally updated `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
