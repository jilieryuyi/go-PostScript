# Increment 814 — decimal real signed-zero and underflow semantics

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: parser
- Prior coverage: Lexer numeric tests cover decimal IEEE-754 finite/subnormal/underflow values and grammar boundaries. Existing tests compare floating-point values with ==, which cannot distinguish positive zero from negative zero; Parser integration has no focused source-to-AST signed-zero corpus.
- Scope: add a compact source-to-AST regression matrix for decimal real sign preservation at zero and underflow boundaries.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Positive and negative decimal zero retain their IEEE-754 sign bit through Lexer and Parser.
  - [ ] Negative decimal values that underflow to zero retain negative-zero sign.
  - [ ] Smallest positive and negative subnormal values retain their sign and exact bit pattern.
  - [ ] Ordinary signed decimal real values remain unchanged.
  - [ ] Update development plan/status and parser coverage records.
  - [ ] Runtime validation is reported honestly; do not claim tests passed unless executed.
  - [ ] Check CI; CI failures do not block development.
