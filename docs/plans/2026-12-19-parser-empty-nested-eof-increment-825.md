# Increment 825 — empty nested composites and EOF diagnostics

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Parser empty composite structures and nested EOF diagnostics
- Motivation: Extend recursive Parser coverage beyond nesting depth and token spans. Empty composites are valid structural objects; truncated mixed nesting must identify the innermost unfinished construct and preserve the source-end position.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Verify empty array, empty procedure, empty dictionary, and combinations nested inside each other.
  - Verify EOF in nested array, procedure, and dictionary contexts reports the innermost expected closing delimiter.
  - Include a multiline CRLF/LF case and assert exact EOF byte offset, line, and column.
- Acceptance criteria:
  - [ ] Add grouped empty-composite AST coverage to existing Parser tests.
  - [ ] Add table-driven nested EOF diagnostic cases for arrays, procedures, and dictionaries.
  - [ ] Assert exact diagnostic messages and EOF positions.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Inspect CI evidence; distinguish empty-step/log infrastructure failures from code test failures; CI failures do not block progress.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
