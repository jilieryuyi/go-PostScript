# Increment 831 — escaped-name source positions and error propagation

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Lexer/Parser source spans
- Scope:
  - Keep all Parser coverage in `parser/parser_test.go`.
  - Verify escaped literal and immediately-evaluated names retain exact source byte spans across comments, LF, CR, and CRLF.
  - Verify names nested in procedures retain their original source slices and byte-based positions.
  - Verify malformed escaped names after mixed line endings propagate the exact lexer error position through ParseSource.
- Acceptance criteria:
  - [ ] Assert token start/end offsets, line/column, source spelling, and decoded values.
  - [ ] Assert Parser AST token spans agree with the original source and preserve nesting.
  - [ ] Assert malformed name escapes return `*lexer.LexError` at the exact source location.
  - [ ] Update plan, status, and parser coverage records.
  - [ ] Run gofmt, focused tests, full tests, race, vet, and coverage when a runnable checkout/runner is available; never claim unexecuted checks.
  - [ ] Check CI evidence; CI failures do not block implementation.
- Test organization: extend existing `parser/parser_test.go`; no additional test file.
