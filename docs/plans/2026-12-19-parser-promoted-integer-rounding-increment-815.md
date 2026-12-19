# Increment 815 — promoted decimal integer rounding boundaries

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: lexer + parser numeric integration
- Motivation: decimal integer spellings outside int64 are promoted to float64. Existing coverage checks promotion but does not pin down IEEE-754 nearest-even rounding at the int64 boundary or prove equivalent decimal-real spellings produce identical bits.
- Scope:
  - Extend existing `lexer/lexer_test.go` with a focused promotion/rounding matrix.
  - Extend existing `parser/parser_test.go` with source-to-AST bit-preservation and numeric-kind assertions.
  - Do not add test files.
- Acceptance criteria:
  - [x] Preserve int64 at exact signed boundaries and promote only values outside them.
  - [x] Pin down float64 rounding immediately outside the positive and negative int64 limits, including halfway/next representable cases.
  - [ ] Verify promoted decimal integers and equivalent scientific-notation reals yield identical float64 bit patterns.
  - [x] Verify Lexer and Parser preserve the promoted Real kind and exact bits.
  - [x] Updated plan, status, and parser coverage documentation.
  - [ ] gofmt and runtime tests not executed in this GitHub-only session; no pass claimed.
  - [ ] Check CI; CI failures do not block development.

- CI: Go CI #2659 and Runner Diagnostic #2273 failed. Both jobs returned empty step lists; log downloads returned `BlobNotFound`, so no actionable root cause is available. CI failure does not block development.
