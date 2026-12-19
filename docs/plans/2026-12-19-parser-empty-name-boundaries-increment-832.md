# Increment 832 — empty-name boundaries and nested malformed-name propagation

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: Lexer/Parser name boundaries
- Scope:
  - Extend existing `parser/parser_test.go`; keep tests grouped in the Parser module file.
  - Verify empty literal and immediately-evaluated names immediately adjacent to PostScript delimiters and comments.
  - Verify comment/newline skipping after a name does not extend the name token's source span or alter the next composite token.
  - Verify malformed escaped names inside nested arrays, procedures, and dictionaries preserve the original lexer error location and type.
  - Verify names immediately preceding binary-token introducers end at the correct byte boundary where the lexer recognizes such introducers.
- Acceptance criteria:
  - [ ] Assert empty-name token kinds, spelling, decoded value, source spans, and neighboring token order.
  - [ ] Assert nested AST shape and source spans for names separated by comments and delimiters.
  - [ ] Assert malformed name errors from nested contexts preserve exact `*lexer.LexError` location.
  - [ ] Update plan, status, and parser coverage records incrementally.
  - [ ] Run gofmt, focused tests, full tests, race, vet, and coverage only when a runnable checkout/runner is available; do not claim unexecuted checks.
  - [ ] Check CI evidence; CI failures do not block development.
- Test organization: append grouped tests to existing `parser/parser_test.go`; no new test file.
