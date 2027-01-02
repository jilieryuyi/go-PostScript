# Increment 818 — decimal exponent source-to-AST integration

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: Parser numeric atom construction
- Motivation: Lexer increments 814–817 cover decimal real bit semantics, exponent classification, and source spans. The Parser must prove that the public source entry point preserves those exact values, spellings, kinds, and positions in AST atoms.
- Scope:
  - Extend the existing `parser/parser_test.go`; do not create another test file.
  - Use `ParseSource` to exercise the complete Lexer → Parser path.
  - Cover positive/negative exponent forms, leading-dot mantissa, minimum positive subnormal, negative underflow-to-zero, maximum finite float64, and mixed CRLF/LF trivia.
  - Assert top-level AST atom count, Real token kinds, original spellings, exact float64 bit patterns, and byte-accurate Start/End positions.
- Acceptance criteria:
  - [x] Add one table-driven source-to-AST regression in existing Parser tests.
  - [x] Verify every expected AST atom is an AtomNode with a Real token.
  - [x] Verify exact IEEE-754 bits, original token spelling, and source spans.
  - [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [x] Checked push workflow runs for test commit `d6c1cba`; no runs were returned. No CI failure is inferred.
  - [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/PARSER_COVERAGE.md`.
- Test organization: keep Parser tests in `parser/parser_test.go`.
