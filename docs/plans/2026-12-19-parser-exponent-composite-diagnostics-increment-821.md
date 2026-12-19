# Increment 821 — composite delimiter diagnostics after exponent operands

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: Parser composite termination and mismatch diagnostics
- Motivation: Increment 820 checks numeric/name token classification within composites. Numeric exponent tokens must not interfere with structural delimiter handling or error locations when a composite is incomplete or closed with the wrong delimiter.
- Scope:
  - Extend existing `parser/parser_test.go`; do not create another test file.
  - Exercise unterminated array/procedure/dictionary sources whose final operand is a valid exponent Real.
  - Exercise mismatched closing delimiters after exponent Real operands.
  - Assert SyntaxError type, diagnostic text, and exact byte/line/column position.
- Acceptance criteria:
  - [x] Add table-driven malformed composite coverage to existing Parser tests.
  - [x] Verify EOF positions after exponent operands for all three composite forms.
  - [x] Verify mismatched delimiter positions after exponent operands.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [x] Checked push workflow runs for test commit `11b3c10`; no runs were returned. No CI failure is inferred.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
