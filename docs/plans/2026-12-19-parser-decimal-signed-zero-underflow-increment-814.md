# Increment 814 — decimal real signed-zero and underflow semantics

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: parser
- Prior coverage: Lexer numeric tests cover decimal IEEE-754 finite/subnormal/underflow values and grammar boundaries. Existing tests compare floating-point values with ==, which cannot distinguish positive zero from negative zero; Parser integration has no focused source-to-AST signed-zero corpus.
- Scope: add a compact source-to-AST regression matrix for decimal real sign preservation at zero and underflow boundaries.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [x] Positive and negative decimal zero retain their IEEE-754 sign bit through Lexer and Parser.
  - [x] Negative decimal values that underflow to zero retain negative-zero sign.
  - [x] Smallest positive and negative subnormal values retain their sign and exact bit pattern.
  - [x] Ordinary signed decimal real values remain unchanged.
  - [x] Updated development plan/status and parser coverage records.
  - [ ] gofmt, focused parser tests, full tests, race, vet, and coverage not executed in this GitHub-only session; no pass claimed.
  - [ ] CI check pending; CI failures do not block development.

- CI: Go CI #2657 and Runner Diagnostic #2271 failed. Both jobs returned empty step lists; log downloads returned `BlobNotFound`, so no actionable root cause is available. CI failure does not block development.
