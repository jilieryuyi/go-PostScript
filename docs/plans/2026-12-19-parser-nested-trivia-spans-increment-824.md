# Increment 824 — nested composite trivia and source-position preservation

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation and CI pending
- Module: Parser nested composite source positions
- Motivation: Increments 822–823 cover mixed nesting structure and depth boundaries. Confirm that comments and mixed line endings inside nested composites do not shift the token spans retained in the AST.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Parse a mixed nested array/procedure/dictionary/array source containing comments, CRLF, LF, tabs, and spaces.
  - Verify composite opener token spans and selected nested atom spans against source byte offsets and line/column positions.
  - Verify the AST nesting and dictionary key/value ordering remain unchanged by trivia.
- Acceptance criteria:
  - [x] Add one focused nested-trivia/source-span regression to existing Parser tests.
  - [x] Verify AST nesting and key/value order.
  - [x] Verify exact Start/End positions for nested composite openers and leaf atoms across CRLF/LF comments and tabs.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [x] Push workflows Go CI #2668 and Runner Diagnostic #2282 were queued for test commit `2f9157c`; results pending. CI does not block progress.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
