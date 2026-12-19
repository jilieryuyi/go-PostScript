# Increment 831 — escaped-name source positions and error propagation

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: Lexer/Parser source spans
- Scope:
  - Keep all Parser coverage in `parser/parser_test.go`.
  - Verify escaped literal and immediately-evaluated names retain exact source byte spans across comments, LF, CR, and CRLF.
  - Verify names nested in procedures retain their original source slices and byte-based positions.
  - Verify malformed escaped names after mixed line endings propagate the exact lexer error position through ParseSource.
- Acceptance criteria:
  - [x] Assert token start/end offsets, line/column, source spelling, and decoded values.
  - [x] Assert Parser AST token spans agree with the original source and preserve nesting.
  - [x] Assert malformed name escapes return `*lexer.LexError` at the exact source location.
  - [ ] Update plan, status, and parser coverage records.
  - [ ] Run gofmt, focused tests, full tests, race, vet, and coverage when a runnable checkout/runner is available; never claim unexecuted checks.
  - [x] Checked push workflow runs for test commit `2e463f7`; no runs were returned. CI does not block implementation.
- Test organization: extend existing `parser/parser_test.go`; no additional test file.
