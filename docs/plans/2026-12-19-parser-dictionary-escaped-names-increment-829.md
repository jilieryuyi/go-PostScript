# Increment 829 — escaped names as dictionary keys and nested values

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Parser dictionary/name integration
- Motivation: Increment 828 validated escaped names in arrays and lexical error propagation. This increment exercises decoded names specifically in dictionary key/value positions and nested composites, ensuring escaped delimiters are data rather than structural syntax.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Parse dictionary keys and values whose source names encode whitespace, slash, angle brackets, and hash.
  - Include a nested array and procedure containing escaped literal/executable names.
  - Assert dictionary pair order, AST nesting, token source spelling, decoded value, and executable classification.
- Acceptance criteria:
  - [ ] Add grouped dictionary/nested composite escaped-name regression.
  - [ ] Verify encoded delimiter bytes do not terminate names or corrupt dictionary/composite structure.
  - [ ] Verify decoded key/value order and executable flags.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Inspect CI evidence; distinguish empty-step/log infrastructure failures from code test failures; CI failures do not block progress.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
